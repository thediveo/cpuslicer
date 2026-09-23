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
	"errors"

	godbus "github.com/godbus/dbus/v5"
)

// IsUnitExists returns true if the passed error is
// “org.freedesktop.systemd1.UnitExists”.
func IsUnitExists(err error) bool {
	return isDbusErrorWithName(err, "org.freedesktop.systemd1.UnitExists")
}

// isDbusErrorWithName returns true if the passed error is a dbus error with the
// specified name.
func isDbusErrorWithName(err error, name string) bool {
	var dberr godbus.Error
	return errors.As(err, &dberr) && dberr.Name == name
}
