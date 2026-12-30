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
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"net"

	"github.com/godbus/dbus/v5"
)

const (
	testDBusGUID       = "0123456789abcdef0123456789abcdef"
	testDBusUniqueName = ":1.42"
)

// helloPeerResult contains the result of establishing the fake D-Bus peer
// connection used by the Hello authentication tests.
type helloPeerResult struct {
	err error
}

// newHelloTestPeer performs the D-Bus authentication exchange and creates
// a server-side connection using the supplied Hello handler.
func newHelloTestPeer(server net.Conn, helloErr error) error {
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

	if _, err := io.WriteString(server, "REJECTED EXTERNAL\r\n"); err != nil {
		return err
	}

	// EXTERNAL authentication.
	auth, err = reader.ReadString('\n')
	if err != nil {
		return err
	}
	if auth != "AUTH EXTERNAL\r\n" {
		return fmt.Errorf("expected AUTH EXTERNAL, got %q", auth)
	}

	if _, err := fmt.Fprintf(server, "OK %s\r\n", testDBusGUID); err != nil {
		return err
	}

	// Authentication is complete.
	begin, err := reader.ReadString('\n')
	if err != nil {
		return err
	}
	if begin != "BEGIN\r\n" {
		return fmt.Errorf("expected BEGIN, got %q", begin)
	}

	// Read the first binary D-Bus message.
	orderByte, err := reader.ReadByte()
	if err != nil {
		return err
	}

	var order binary.ByteOrder
	switch orderByte {
	case 'l':
		order = binary.LittleEndian
	case 'B':
		order = binary.BigEndian
	default:
		return fmt.Errorf("invalid D-Bus byte order: %q", orderByte)
	}

	request, err := dbus.DecodeMessage(
		io.MultiReader(bytes.NewReader([]byte{orderByte}), reader),
	)
	if err != nil {
		return fmt.Errorf("decoding Hello request: %w", err)
	}

	if request.Type != dbus.TypeMethodCall {
		return fmt.Errorf("expected method call, got %s", request.Type)
	}

	if helloErr != nil {
		// Return a D-Bus error.
		reply := &dbus.Message{
			Type: dbus.TypeError,
			Headers: map[dbus.HeaderField]dbus.Variant{
				dbus.FieldErrorName:   dbus.MakeVariant("org.freedesktop.DBus.Error.Failed"),
				dbus.FieldReplySerial: dbus.MakeVariant(request.Serial()),
			},
		}

		return reply.EncodeTo(server, order)
	}

	// Return the unique connection name.
	reply := &dbus.Message{
		Type: dbus.TypeMethodReply,
		Headers: map[dbus.HeaderField]dbus.Variant{
			dbus.FieldReplySerial: dbus.MakeVariant(request.Serial()),
			dbus.FieldSignature:   dbus.MakeVariant(dbus.SignatureOf(testDBusUniqueName)),
		},
		Body: []any{testDBusUniqueName},
	}

	return reply.EncodeTo(server, order)
}
