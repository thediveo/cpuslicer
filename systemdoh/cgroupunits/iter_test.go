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
	"os"
	"slices"
	"time"

	"github.com/thediveo/cpuslicer/systemdoh"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	. "github.com/onsi/gomega/gleak"
	. "github.com/thediveo/fdooze"
	. "github.com/thediveo/success"
)

var _ = Describe("cgroup-powered unit iterators", Ordered, func() {

	BeforeAll(func() {
		if os.Getuid() != 0 {
			Skip("needs root")
		}
	})

	BeforeEach(func() {
		goodgos := Goroutines()
		goodfds := Filedescriptors()
		DeferCleanup(func() {
			Eventually(Goroutines).Within(2 * time.Second).ProbeEvery(100 * time.Millisecond).
				ShouldNot(HaveLeaked(goodgos))
			Expect(Filedescriptors()).NotTo(HaveLeakedFds(goodfds))
		})
	})

	It("lists all cgroup-related units", func(ctx context.Context) {
		sdconn := Successful(systemdoh.NewDirectConnection(ctx))
		DeferCleanup(sdconn.Close)

		Expect(slices.Collect(All(ctx, sdconn))).To(ContainElements(
			"-.slice",
			"system.slice",
			"init.scope",
			"systemd-oomd.service",
		))
	})

	It("properly stops listing cgroup-related units", func(ctx context.Context) {
		sdconn := Successful(systemdoh.NewDirectConnection(ctx))
		DeferCleanup(sdconn.Close)

		count := 0
		for range All(ctx, sdconn) {
			count++
			break
		}
		Expect(count).To(Equal(1))
	})

})
