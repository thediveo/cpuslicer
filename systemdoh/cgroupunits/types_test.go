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
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("cgroup-powered unit types", func() {

	DescribeTable("checking units for type",
		func(checker func(string) bool, unit string, isslice bool) {
			Expect(checker(unit)).To(Equal(isslice))
		},
		Entry(nil, IsSlice, "", false),
		Entry(nil, IsSlice, "foo.bar.scope", false),
		Entry(nil, IsSlice, "foo.bar.slice", true),

		Entry(nil, IsService, "", false),
		Entry(nil, IsService, "foo.bar.scope", false),
		Entry(nil, IsService, "foo.bar.service", true),

		Entry(nil, IsScope, "", false),
		Entry(nil, IsScope, "foo.bar.slice", false),
		Entry(nil, IsScope, "foo.bar.scope", true),
	)

	DescribeTable("unqualified interface names of units",
		func(unit string, expectedType string) {
			Expect(Interface(unit)).To(Equal(expectedType))
		},
		Entry(nil, "", ""),
		Entry(nil, ".", ""),
		Entry(nil, "foo", ""),
		Entry(nil, "foo.", ""),
		Entry(nil, "foo.bar", ""),
		Entry(nil, "foo.scope", "Scope"),
		Entry(nil, "foo.service", "Service"),
		Entry(nil, "foo.slice", "Slice"),
	)

	DescribeTable("getting the type of units",
		func(unit string, expectedType Type) {
			Expect(TypeOfSuffix(unit)).To(Equal(expectedType))
		},
		Entry(nil, "foo", InvalidType),
		Entry(nil, "foo.scope", ScopeType),
		Entry(nil, "foo.slice", SliceType),
		Entry(nil, "foo.service", ServiceType),
	)

})
