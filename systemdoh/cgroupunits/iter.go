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
	"context"
	"iter"

	"github.com/thediveo/cpuslicer/systemdoh"
)

// All returns an iterator over all names of cgroup-related systemd units of
// types slice, service, and scope. It silently ignores errors, not yielding any
// unit names.
func All(ctx context.Context, sdconn *systemdoh.Conn) iter.Seq[string] {
	return OfType(ctx, sdconn, SliceType|ServiceType|ScopeType)
}

// OfType returns an iterator over all names of cgroup-related systemd units of
// the specified type(s).
func OfType(ctx context.Context, sdconn *systemdoh.Conn, types Type) iter.Seq[string] {
	patterns := make([]string, 0, 3)
	if types&SliceType != 0 {
		patterns = append(patterns, "*.slice")
	}
	if types&ServiceType != 0 {
		patterns = append(patterns, "*.service")
	}
	if types&ScopeType != 0 {
		patterns = append(patterns, "*.scope")
	}
	return func(yield func(string) bool) {
		units, _ := sdconn.ListUnitsByPatternsContext(ctx, nil, patterns)
		for _, unit := range units {
			if !yield(unit.Name) {
				return
			}
		}
	}
}
