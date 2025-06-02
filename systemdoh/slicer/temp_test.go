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

package slicer

import (
	"context"
	"os"

	"github.com/thediveo/cpuslicer/systemdoh"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	. "github.com/thediveo/success"
)

var _ = Describe("slicing", Ordered, func() {

	BeforeAll(func() {
		if os.Getuid() != 0 {
			Skip("needs root")
		}
	})

	It("creates a new top-level slice and a child testing slice", func(ctx context.Context) {
		sdconn := Successful(systemdoh.NewDirectConnection(ctx))
		DeferCleanup(sdconn.Close)

		Expect(EnsureTempGroupSlice(ctx, sdconn)).To(Succeed())
		unitname, stopUnit := Successful2R(CreateTempSlice(ctx, sdconn, "foo"))
		DeferCleanup(func(ctx context.Context) {
			By("stopping unit " + unitname)
			stopUnit(ctx)
		})
		Expect(unitname).NotTo(BeEmpty())
	})

})
