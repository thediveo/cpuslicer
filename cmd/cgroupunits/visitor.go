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

package main

import (
	"os"
	"path/filepath"

	sdunit "github.com/coreos/go-systemd/v22/unit"
	"github.com/thediveo/go-asciitree/v2"
	"github.com/thediveo/go-mntinfo"
	"github.com/thediveo/nonstd/xslices"

	"github.com/thediveo/cpuslicer/systemdoh/cgroupunits"
)

type CgroupUnitVistor struct {
	cgroup2rootpath string
}

var _ asciitree.Visitor = (*CgroupUnitVistor)(nil)

func newCgroubUnitVisitor() *CgroupUnitVistor {
	mi := mntinfo.MountsOfType(-os.Getpid(), "cgroup2")
	cg2root := "/???"
	if len(mi) > 0 {
		cg2root = mi[0].MountPoint
	}
	return &CgroupUnitVistor{cgroup2rootpath: cg2root}
}

func (v *CgroupUnitVistor) Roots(roots any) []any {
	rootslice, _ := roots.(*Unit)
	if rootslice == nil {
		return nil
	}
	return []any{rootslice}
}

func (v *CgroupUnitVistor) Label(node any) (label string) {
	unit := node.(*Unit)
	return unit.Name
}

func (v *CgroupUnitVistor) Get(node any) (label string, properties []string, children []any) {
	unit := node.(*Unit)
	label = unit.Name
	properties = []string{
		filepath.Join(v.cgroup2rootpath,
			cgroupunits.CgroupPath(sdunit.UnitNamePathUnescape(label))),
	}
	children = xslices.Any(unit.Children)
	return
}
