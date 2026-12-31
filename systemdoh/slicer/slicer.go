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

package slicer

import (
	"context"

	"github.com/thediveo/cpuslicer/systemdoh"
)

// Slicer provides slicing off (“isolating”) logical CPUs for running tests on
// these CPUs without other user space processes getting scheduled on them.
type Slicer struct {
	conn *systemdoh.Conn
}

// New returns a Slicer object after successfully connecting to systemd via the
// system dbus, otherwise it returns an error.
//
// Please note that connections to the private systemd API endpoint are not
// supported because they lack support for unit references.
func New(ctx context.Context) (*Slicer, error) {
	conn, err := systemdoh.NewSystemBusConnection(ctx)
	if err != nil {
		return nil, err
	}
	return &Slicer{
		conn: conn,
	}, nil
}

// Close closes the associated systemd connection.
func (s *Slicer) Close() {
	if s.conn != nil {
		s.conn.Close()
	}
}
