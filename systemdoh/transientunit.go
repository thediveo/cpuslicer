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

func (c *Conn) StartTransientUnitContext(ctx context.Context, name string, mode string, properties []sddbus.Property) (<-chan string, error) {
	ch := make(chan string, 1)
	_, err := c.Conn.StartTransientUnitContext(ctx, name, mode, properties, ch)
	if err != nil {
		return nil, err
	}
	return ch, err
}

func (c *Conn) StopUnitContext(ctx context.Context, name string, mode string) (<-chan string, error) {
	ch := make(chan string, 1)
	_, err := c.Conn.StopUnitContext(ctx, name, mode, ch)
	if err != nil {
		return nil, err
	}
	return ch, err
}
