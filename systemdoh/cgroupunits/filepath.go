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
	"path/filepath"
	"strings"

	"github.com/coreos/go-systemd/v22/unit"
	"github.com/thediveo/nonstd/xslices"
)

// CgroupPath returns the cgroup path (relative to the cgroup2 unified
// hierarchy's mountpoint) for the given slice, scope, or service unit name. As
// opposed to a simple [unit.UnitNamePathUnescape] this creates the correct
// cgroup hierarchy path where the non-leaf elements get their “.slice”
// suffixes.
func CgroupPath(unitname string) string {
	if unitname == ".slice" {
		return ""
	}
	nodes, leaf := filepath.Split(unit.UnitNamePathUnescape(unitname))
	hierarchy := xslices.Map(strings.Split(nodes, "/"), func(name string) string {
		if name == "" {
			return ""
		}
		switch filepath.Ext(name) {
		case "slice", "scope", "service":
			return name
		}
		return name + ".slice"
	})
	return filepath.Join(strings.Join(hierarchy, "/"), leaf)
}
