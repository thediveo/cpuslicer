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
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/thediveo/testily/concur"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	. "github.com/onsi/gomega/gleak"
	. "github.com/thediveo/fdooze"
	. "github.com/thediveo/success"
)

var _ = Describe("creating direct systemd connections, the correct way", Ordered, func() {

	BeforeAll(func() {
		if os.Getuid() != 0 {
			Skip("needs root")
		}
	})

	BeforeEach(func() {
		goodgos := Goroutines()
		goodfds := Filedescriptors()
		DeferCleanup(func() {
			Eventually(Goroutines).Within(2 * time.Second).ProbeEvery(100 * time.Millisecond).
				ShouldNot(HaveLeaked(goodgos))
			Expect(Filedescriptors()).NotTo(HaveLeakedFds(goodfds))
		})
	})

	When("creating systemd connections with a context", func() {

		It("establishes a connection that cannot be cancelled afterwards", func(ctx context.Context) {
			connectonlyctx, cancel := context.WithCancel(ctx)
			defer cancel()

			conn := Successful(NewDirectConnection(connectonlyctx))
			Expect(conn).NotTo(BeNil())
			DeferCleanup(conn.Close)

			cancel()
			units := Successful(conn.ListUnitsContext(ctx))
			Expect(units).NotTo(BeEmpty())
		})

		It("should reject a cancelled context", func(ctx context.Context) {
			connectonlyctx, cancel := context.WithCancel(ctx)
			cancel()

			Expect(NewDirectConnection(connectonlyctx)).Error().To(HaveOccurred())
		})

		It("should reject an expired context", func(ctx context.Context) {
			connectonlyctx, cancel := context.WithDeadline(ctx, time.Now().Add(-time.Second))
			defer cancel()

			Expect(NewDirectConnection(connectonlyctx)).Error().To(HaveOccurred())
		})

	})

	Context("creating connections directly to systemd private API", func() {

		It("it has no identities on the private systemd API endpoint", func(ctx context.Context) {
			conn := Successful(newSystemdConnectionContext(ctx, PrivateAddress))
			DeferCleanup(conn.Close)
			Expect(conn.ClientIDs).To(BeEmpty())
		})

		It("returns the dial error", func(ctx context.Context) {
			expectedErr := errors.New("dial failed")

			Expect(newDbusAuthConnection(ctx,
				func(opts ...dbus.ConnOption) (*dbus.Conn, error) {
					return nil, expectedErr
				},
			)).Error().To(MatchError(expectedErr))
		})

		It("closes the connection when authentication fails", func(ctx context.Context) {
			client, server := net.Pipe()
			tracked := newTrackedConn(client)
			conn := Successful(dbus.NewConn(tracked))
			DeferCleanup(conn.Close)
			DeferCleanup(server.Close)

			serverResult := concur.PassWhenGone(func() error {
				reader := bufio.NewReader(server)

				// Initial NUL byte.
				initial, err := reader.ReadByte()
				if err != nil {
					return err
				}
				if initial != 0 {
					return fmt.Errorf("expected NUL byte, got %d", initial)
				}

				// Initial AUTH command.
				auth, err := reader.ReadString('\n')
				if err != nil {
					return err
				}
				if auth != "AUTH\r\n" {
					return fmt.Errorf("expected AUTH, got %q", auth)
				}

				// Advertise EXTERNAL as an available mechanism.
				if _, err := io.WriteString(server, "REJECTED EXTERNAL\r\n"); err != nil {
					return err
				}

				// godbus sends AUTH EXTERNAL without an initial response.
				auth, err = reader.ReadString('\n')
				if err != nil {
					return err
				}
				if auth != "AUTH EXTERNAL\r\n" {
					return fmt.Errorf("expected AUTH EXTERNAL, got %q", auth)
				}

				// Reject authentication.
				_, err = io.WriteString(server, "REJECTED EXTERNAL\r\n")
				return err
			})

			Expect(newDbusAuthConnection(ctx,
				func(opts ...dbus.ConnOption) (*dbus.Conn, error) {
					return conn, nil
				},
			)).Error().To(HaveOccurred())
			Eventually(tracked.Closed()).Should(BeClosed())
			Eventually(serverResult).Should(Receive(BeNil()))
		})

	})

	Context("creating identifiable connections via system bus", func() {

		It("connects successfully to the systemd API", func(ctx context.Context) {
			conn := Successful(NewSystemBusConnection(ctx))
			DeferCleanup(conn.Close)
		})

		It("it has two identities on the system bus", func(ctx context.Context) {
			conn := Successful(newSystemConnectionContext(ctx))
			DeferCleanup(conn.Close)
			Expect(conn.ClientIDs).To(HaveLen(2))
			Expect(conn.ClientIDs).To(HaveEach(MatchRegexp(`^:[0-9]+\.[0-9]+$`)))
		})

		It("returns the dial error", func(ctx context.Context) {
			expectedErr := errors.New("dial failed")

			Expect(newDbusAuthHelloConnection(ctx,
				func(opts ...dbus.ConnOption) (*dbus.Conn, error) {
					return nil, expectedErr
				},
			)).Error().To(MatchError(expectedErr))
		})

		It("closes the connection when authentication fails", func(ctx context.Context) {
			client, server := net.Pipe()
			tracked := newTrackedConn(client)
			conn := Successful(dbus.NewConn(tracked))
			DeferCleanup(conn.Close)
			DeferCleanup(server.Close)

			serverResult := concur.PassWhenGone(func() error {
				reader := bufio.NewReader(server)

				// Initial NUL byte.
				initial, err := reader.ReadByte()
				if err != nil {
					return err
				}
				if initial != 0 {
					return fmt.Errorf("expected NUL byte, got %d", initial)
				}

				// Initial AUTH command.
				auth, err := reader.ReadString('\n')
				if err != nil {
					return err
				}
				if auth != "AUTH\r\n" {
					return fmt.Errorf("expected AUTH, got %q", auth)
				}

				// Advertise EXTERNAL as an available mechanism.
				if _, err := io.WriteString(server, "REJECTED EXTERNAL\r\n"); err != nil {
					return err
				}

				// godbus sends AUTH EXTERNAL without an initial response.
				auth, err = reader.ReadString('\n')
				if err != nil {
					return err
				}
				if auth != "AUTH EXTERNAL\r\n" {
					return fmt.Errorf("expected AUTH EXTERNAL, got %q", auth)
				}

				// Reject authentication.
				_, err = io.WriteString(server, "REJECTED EXTERNAL\r\n")
				return err
			})

			Expect(newDbusAuthHelloConnection(ctx,
				func(opts ...dbus.ConnOption) (*dbus.Conn, error) {
					return conn, nil
				},
			)).Error().To(HaveOccurred())
			Eventually(tracked.Closed()).Should(BeClosed())
			Eventually(serverResult).Should(Receive(BeNil()))
		})

		It("closes the connection when Hello fails", func(ctx context.Context) {
			client, server := net.Pipe()
			DeferCleanup(client.Close)
			DeferCleanup(server.Close)

			peerResult := concur.PassWhenGone(func() helloPeerResult {
				err := newHelloTestPeer(
					server,
					errors.New("Hello rejected"),
				)
				return helloPeerResult{err: err}
			})

			var clientConn *dbus.Conn
			conn, err := newDbusAuthHelloConnection(
				ctx,
				func(opts ...dbus.ConnOption) (*dbus.Conn, error) {
					var err error
					clientConn, err = dbus.NewConn(client, opts...)
					return clientConn, err
				},
			)

			Expect(err).Error().To(HaveOccurred())
			Expect(conn).To(BeNil())

			Expect(clientConn).NotTo(BeNil())
			Eventually(clientConn.Connected).Should(BeFalse())

			var peer helloPeerResult
			Eventually(peerResult).Should(Receive(&peer))
			Expect(peer.err).NotTo(HaveOccurred())
		})
	})

})
