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
	"net"

	"github.com/thediveo/testily/nothing"
)

// trackedConn reports if its wrapped connection has been closed.
type trackedConn struct {
	net.Conn
	closed chan nothing.Nothing
}

func newTrackedConn(conn net.Conn) *trackedConn {
	return &trackedConn{
		Conn:   conn,
		closed: make(chan nothing.Nothing),
	}
}

func (c *trackedConn) Close() error {
	select {
	case <-c.closed:
	default:
		close(c.closed)
	}
	return c.Conn.Close()
}

func (c *trackedConn) Closed() chan nothing.Nothing { return c.closed }
