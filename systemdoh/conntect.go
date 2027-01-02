// Copyright 2026 Harald Albrecht.
//
// Licensed under the Apache License, Version 2.0 (the "License"); you may not
// use this file except in compliance with the License. You may obtain a copy
// of the License at
//
//    http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS, WITHOUT
// WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied. See the
// License for the specific language governing permissions and limitations
// under the License.

package systemdoh

import (
	"context"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"

	sddbus "github.com/coreos/go-systemd/v22/dbus"
	"github.com/godbus/dbus/v5"
)

// Conn wraps a systemd dbus connection, additionally providing access to the
// dbus client names, if any.
type Conn struct {
	*sddbus.Conn
	ClientIDs []string
}

const PrivateAddress = "unix:path=/run/systemd/private"

// NewDirectConnection establishes a private, direct connection with systemd.
// This can be used for communicating with systemd without a dbus daemon.
// Callers should call Close() when done with the connection.
//
// In contrast to [sddbus.NewSystemdConnectionContext] this function does not
// suffer from breaking Go's context contract and thus does not tie the complete
// connection *lifetime* to a context purely intended for the connecting
// *phase*. Now, where have we seen similar broken anti-patterns before? Right,
// podman.
func NewDirectConnection(ctx context.Context) (*Conn, error) {
	return newConnection(ctx, func(ctx context.Context) (*Conn, error) {
		return newSystemdConnectionContext(ctx, PrivateAddress)
	})
}

func NewDirectConnectionAt(ctx context.Context, address string) (*Conn, error) {
	return newConnection(ctx, func(ctx context.Context) (*Conn, error) {
		return newSystemdConnectionContext(ctx, address)
	})
}

// NewSystemBusConnection establishes a private, direct connection with systemd.
// This can be used for communicating with systemd without a dbus daemon.
// Callers should call Close() when done with the connection.
//
// In contrast to [sddbus.NewSystemConnectionContext] this function does not
// suffer from breaking Go's context contract and thus does not tie the complete
// connection *lifetime* to a context purely intended for the connecting
// *phase*. Now, where have we seen similar broken anti-patterns before? Right,
// podman.
func NewSystemBusConnection(ctx context.Context) (*Conn, error) {
	return newConnection(ctx, newSystemConnectionContext)
}

// newConnection creates a new dbus systemd connection while ensuring that the
// passed context only applies to the connection establishment phase but not
// thereafter.
//
// In contrast to [sddbus.NewSystemConnectionContext] this function does not
// suffer from breaking Go's context contract and thus does not tie the complete
// connection *lifetime* to a context purely intended for the connecting
// *phase*. Now, where have we seen similar broken anti-patterns before? Right,
// podman.
func newConnection(ctx context.Context, newConn func(ctx context.Context) (*Conn, error)) (*Conn, error) {
	// In order to work around the completely botched coreos systemd dbus
	// connection API, we need a (semi) detached context that carries the values
	// of the caller's context, but not (automatically) its deadline or
	// cancellation. This way, we will have control over when we carry over
	// deadlines and cancellations: only during the connection phase, but never
	// anymore after connection establishment.
	detachedConnCtx, cancel := context.WithCancel(context.WithoutCancel(ctx))
	// Next, arrange for a func to be called when the original context is
	// cancelled or deadlined; this func is then called in a *separate* go
	// routine and carries the cancellation over into the semi-detached context
	// while the connection establishment is ongoing. We don't care if the func
	// runs late, racing with the return of the connection: in that case we'll
	// tear down the connection when we find the context passed by the caller
	// cancelled or deadlined.
	stopPropagation := context.AfterFunc(ctx, func() { cancel() })
	// Establish the D-Bus connection and then "immediately" detach the
	// cancellation or deadlining of the connection-specific context from the
	// context passed in by the caller.
	conn, err := newConn(detachedConnCtx)
	stopPropagation() // ...we don't care if after func happens to run right now or not.
	// The connection could not be established so bail out now.
	if err != nil {
		cancel()
		return nil, err
	}
	// If the caller's context was cancelled and it raced with the establishment
	// (of the connection) where the connection was already established, we tear
	// it down nevertheless.
	if err := ctx.Err(); err != nil {
		cancel()
		conn.Close()
		return nil, err
	}
	return conn, nil
}

var reUserbus = regexp.MustCompile(`^unix:path=/run/user/([0-9]+)/bus$`)

// newSystemdConnectionContext establishes authenticated connections directly to
// systemd's private dbus endpoint using the EXTERNAL authentication mechanism.
// It returns a connection suitable for systemd API calls, subscriptions, and
// signal handling.
func newSystemdConnectionContext(ctx context.Context, address string) (*Conn, error) {
	// Note: NewConnection may invoke the supplied dial function multiple
	// times: once for API calls and separately for subscriptions/signals.

	uid := os.Getuid()
	matches := reUserbus.FindStringSubmatch(address)
	if len(matches) == 2 {
		println("address", address)
		userid, err := strconv.ParseUint(matches[1], 10, 32)
		if err == nil {
			uid = int(userid)
		}
	}
	println("uid", uid)

	conn, err := sddbus.NewConnection(func() (*dbus.Conn, error) {
		return newDbusAuthConnection(ctx, uid, func(opts ...dbus.ConnOption) (*dbus.Conn, error) {
			return dbus.Dial(address, opts...)
		})
	})
	if err != nil {
		return nil, err
	}

	return &Conn{
		Conn: conn,
	}, nil
}

// newSystemConnectionContext establishes authenticated connections to the
// system dbus using the EXTERNAL authentication mechanism and performs the
// Hello handshake. It also records the unique dbus client names assigned to the
// connections, allowing them to be identified by the bus.
func newSystemConnectionContext(ctx context.Context) (*Conn, error) {
	// note: NewConnection calls thed supplied dial function potentially
	// multiple times, such as for the doing systemd API calls, and a separate
	// connection for handling subscriptions and signals.
	var ids []string
	conn, err := sddbus.NewConnection(func() (*dbus.Conn, error) {
		// newDbusAuthHelloConnection
		conn, err := newDbusAuthHelloConnection(ctx, os.Getuid(), dbus.SystemBusPrivate)
		if err != nil {
			return nil, err
		}
		names := conn.Names()
		if idx := slices.IndexFunc(names, func(name string) bool {
			return strings.HasPrefix(name, ":")
		}); idx >= 0 {
			ids = append(ids, names[idx])
		}
		return conn, nil
	})
	if err != nil {
		return nil, err
	}
	return &Conn{
		Conn:      conn,
		ClientIDs: ids,
	}, nil
}

// newDbusAuthConnection dials a bus and authenticates with the "EXTERNAL"
// method and the process's uid, then additionlly does a Hello (which populates
// the names of the connection). For talking to systemd's private API endpoint,
// you must use newDbusAuthConnection (sans the Hello) instead.
func newDbusAuthHelloConnection(ctx context.Context, uid int, createBus func(opts ...dbus.ConnOption) (*dbus.Conn, error)) (*dbus.Conn, error) {
	conn, err := newDbusAuthConnection(ctx, uid, createBus)
	if err != nil {
		return nil, err
	}
	if err = conn.Hello(); err != nil {
		_ = conn.Close()
		return nil, err
	}
	return conn, nil
}

// newDbusAuthConnection dials a bus and authenticates with the "EXTERNAL"
// method and the process's uid.
func newDbusAuthConnection(ctx context.Context, uid int, createBus func(opts ...dbus.ConnOption) (*dbus.Conn, error)) (*dbus.Conn, error) {
	conn, err := createBus(dbus.WithContext(ctx))
	if err != nil {
		return nil, err
	}
	println("connect", "uid", uid)
	methods := []dbus.Auth{dbus.AuthExternal(strconv.Itoa(uid))}
	err = conn.Auth(methods)
	if err != nil {
		_ = conn.Close()
		return nil, err
	}
	return conn, nil
}
