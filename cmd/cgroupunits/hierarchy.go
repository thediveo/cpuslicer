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
	"context"

	"github.com/thediveo/cpuslicer/systemdoh"
	"github.com/thediveo/cpuslicer/systemdoh/cgroupunits"
)

type Unit struct {
	Name     string
	Children []*Unit
}

func discoverHierarchy(ctx context.Context, sdconn *systemdoh.Conn) *Unit {
	h := cgroupunits.GetHierarchy(ctx, sdconn)
	if len(h) == 0 {
		return nil
	}
	return unitWithChildren(h, "-.slice")
}

func unitWithChildren(h cgroupunits.Hierarchy, unitname string) *Unit {
	u := &Unit{Name: unitname}
	for _, childname := range h[unitname].Children {
		u.Children = append(u.Children, unitWithChildren(h, childname))
	}
	return u
}
