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

	sddbus "github.com/coreos/go-systemd/v22/dbus"
)

// NewDirectConnection establishes a private, direct connection with systemd.
// This can be used for communicating with systemd without a dbus daemon.
// Callers should call Close() when done with the connection.
//
// In contrast to [sddbus.NewSystemdConnectionContext] this function does not
// suffer from breaking Go's context contract and thus does not tie the complete
// connection *lifetime* to a context purely intended for the connecting
// *phase*. Now, where have we seen similar broken anti-patterns before? Right,
// podman.
func NewDirectConnection(ctx context.Context) (*sddbus.Conn, error) {
	return newConnection(ctx, sddbus.NewSystemdConnectionContext)
}

func NewSystemBusConnection(ctx context.Context) (*sddbus.Conn, error) {
	return newConnection(ctx, sddbus.NewSystemConnectionContext)
}

func newConnection(ctx context.Context, f func(ctx context.Context) (*sddbus.Conn, error)) (*sddbus.Conn, error) {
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
	conn, err := f(detachedConnCtx)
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
