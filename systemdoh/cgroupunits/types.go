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

package cgroupunits

import (
	"strings"

	sddbus "github.com/coreos/go-systemd/v22/dbus"
)

var _ = (*sddbus.Conn)(nil)

// IsSlice returns true if the unit name indicates a slice unit.
func IsSlice(unit string) bool { return strings.HasSuffix(unit, ".slice") }

// IsService returns true if the unit name indicates a (leaf) service unit.
func IsService(unit string) bool { return strings.HasSuffix(unit, ".service") }

// IsScope returns true if the unit name indicates a (leaf) scope unit.
func IsScope(unit string) bool { return strings.HasSuffix(unit, ".scope") }

// unitInterfaceMap maps from unit name extensions (such as “scope”) to their
// corresponding dbus object interface names (such as “Scope”).
var unitInterfaceMap = map[string]string{
	"scope":   "Scope",
	"service": "Service",
	"slice":   "Slice",
}

// Interface returns the D-Bus interface name associated with the given systemd
// unit name, or an empty string if no interface is defined.
//
// We use the term “Interface” here as it corresponds to what these values are
// on the dbus level and in order to avoid stuttering with the unit type-type
// [Type] for specifying filter sets.
//
// Unfortunately, the “coreos/go-systemd” lacks clarity (not only) in its
// identifier choice: for instance, what it calls “unitType” actually is the
// unqualified dbus interface name without its “org.freedesktop.systemd1.”
// prefix necessary for full interface qualification. More than often, a “type”
// doesn't necessarily is the same as an “interface”.
func Interface(unit string) string {
	dot := strings.LastIndex(unit, ".")
	if dot < 0 {
		return ""
	}
	return unitInterfaceMap[unit[dot+1:]]
}

// Type of a cgroup-related systemd unit. This has no correspondence in the
// systemd API, but is introduced by this module to be used, for instance, as
// unit type filter sets.
type Type int

const (
	InvalidType Type = 0
	SliceType   Type = 1 << iota
	ServiceType
	ScopeType
)

// TypeOfSuffix returns the Type of a unit, based on its name suffix.
func TypeOfSuffix(unit string) Type {
	switch Interface(unit) {
	case "Slice":
		return SliceType
	case "Service":
		return ServiceType
	case "Scope":
		return ScopeType
	}
	return 0
}
