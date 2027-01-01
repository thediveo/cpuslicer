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

	"github.com/thediveo/cpuslicer/systemdoh"
)

// Position describes the named unit's position within the cgroup-related unit
// hierarchy. This is the actual hierarchy, not the one encoded in unit names,
// as not all parts of the hierarchy use the same or even hierarchy encoding
// rules at all. This is just another systemd mess.
type Position struct {
	Name     string   // name of unit (slice, scope, service).
	Parent   string   // name of parent unit per systemd API, "" for root.
	Children []string // names of children units per systemd API.
}

// Type returns this unit's UnitType, or zero if neither a slice, scope, nor
// service unit.
func (u Position) Type() Type { return TypeOfSuffix(u.Name) }

// Hierarchy maps slice, scope and service unit names to their hierarchical
// position in terms of unit name, parent unit, and child units. The keys of
// this map are solely slice unit names, but never service and scope unit names;
// these can only appear in the values.
type Hierarchy map[string]Position

// GetHierarchy returns the hierarchy of slice units as well as their scope and
// service units leafs.
func GetHierarchy(ctx context.Context, sdconn *systemdoh.Conn) Hierarchy {
	return getHierarchy(ctx, sdconn, true)
}

// GetSlicesHierarchy returns the hierarchy of slice units.
func GetSlicesHierarchy(ctx context.Context, sdconn *systemdoh.Conn) Hierarchy {
	return getHierarchy(ctx, sdconn, false)
}

// getHierarchy returns the hierarchy of cgroup-related units by first getting a
// flat listing of all scopes, slices, and service units, and then
// reconstructing their hierarchy from the related unit properties.
func getHierarchy(ctx context.Context, sdconn *systemdoh.Conn, leaves bool) Hierarchy {
	types := SliceType
	if leaves {
		types |= ScopeType | ServiceType
	}
	h := Hierarchy{}
	for unit := range OfType(ctx, sdconn, types) {
		if IsSlice(unit) {
			// All slice units have a Slice property in their Slice interface,
			// telling us the parent slice of this slice unit.
			sliceProp, err := sdconn.GetUnitTypePropertyContext(ctx, unit, "Slice", "Slice")
			if err != nil {
				continue
			}
			parentslice, _ := sliceProp.Value.Value().(string)
			if parentslice == "" {
				// If we could not read the property => skip this unit as we have no
				// idea where to place it in the hierarchy. If this is the root
				// slice unit, it has no parent slice and we simply skip it too,
				// knowing that there *are* child slices (not least "init.scope")
				// that will mention the root slice unit and thus will ensure that
				// the root slice unit key gets created correctly.
				continue
			}
			// since the units are returned "unordered" (whatever "ordered"
			// would actually mean we should better not contemplate any further)
			// we might end up seeing a parent scope unit after one of its child
			// scope units, so we need to conditionally initialize in order to
			// not clobber an already existing parent scope unit key with its
			// children unit value.
			if _, ok := h[unit]; !ok {
				h[unit] = Position{Name: unit}
			}
			node := h[parentslice]
			node.Name = parentslice
			node.Children = append(node.Children, unit)
			h[parentslice] = node
			continue
		}

		// We're dealing with a leaf cgroup-related unit, that is, a service or
		// scope. These are never added as map keys, only as values of their
		// parent slice unit.
		sliceProp, err := sdconn.GetUnitTypePropertyContext(ctx, unit, Interface(unit), "Slice")
		if err != nil {
			continue
		}
		parentslice, _ := sliceProp.Value.Value().(string)
		if parentslice == "" {
			// If we could not read the property => skip this unit as we have no
			// idea where to place it in the hierarchy.
			continue
		}
		node := h[parentslice]
		node.Name = parentslice
		node.Children = append(node.Children, unit)
		h[parentslice] = node
	}

	// Fix up the parent unit names now that we've got the picture of
	// node->children relationships.
	var downTheRabbitHole func(unit, parent string)
	downTheRabbitHole = func(unit, parent string) {
		node, ok := h[unit]
		if !ok {
			return
		}
		node.Parent = parent
		h[unit] = node
		for _, child := range node.Children {
			downTheRabbitHole(child, node.Name)
		}
	}
	downTheRabbitHole("-.slice", "")

	return h
}
