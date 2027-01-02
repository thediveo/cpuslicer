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

package assertpid1

import (
	"context"
	"os"
	"time"

	sddbus "github.com/coreos/go-systemd/v22/dbus"
	"github.com/godbus/dbus/v5"

	"github.com/thediveo/cpuslicer/systemdoh"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	. "github.com/onsi/gomega/gleak"
	. "github.com/thediveo/fdooze"
	. "github.com/thediveo/success"
)

var _ = FDescribe("connecting via bus", Ordered, func() {

	BeforeEach(func() {
		goodgos := Goroutines()
		goodfds := Filedescriptors()
		DeferCleanup(func() {
			Eventually(Goroutines).Within(2 * time.Second).ProbeEvery(100 * time.Millisecond).
				ShouldNot(HaveLeaked(goodgos))
			Expect(Filedescriptors()).NotTo(HaveLeakedFds(goodfds))
		})
	})

	It("successfully connects as root to systemd via system bus, then lists slices, creates and finally removes a transient slice", func(ctx context.Context) {
		if os.Getuid() != 0 {
			Skip("needs root")
		}

		const testsliceName = "machine-assertpid1test.slice"

		By("creating a new connection")
		sdconn := Successful(systemdoh.NewSystemBusConnection(ctx))
		DeferCleanup(sdconn.Close)

		By("Listing units")
		units := Successful(sdconn.ListUnitsByPatternsContext(ctx, nil, []string{"*.slice"}))
		Expect(units).NotTo(BeEmpty())

		By("creating a transient test slice unit")
		completionCh := Successful(sdconn.StartTransientUnitContext(ctx,
			testsliceName,
			"replace",
			[]sddbus.Property{
				{Name: "AddRef", Value: dbus.MakeVariant(true)},
				sddbus.PropDescription("github.com/thediveo/cpuslicer/systemdoh/internal/assertpid1/bus_test.go"),
			}))
		Eventually(ctx, completionCh).Should(Receive(Equal("done")))

		By("removing the transient test slice unit")
		completionCh = Successful(sdconn.StopUnitContext(ctx, testsliceName, "fail"))
		Eventually(ctx, completionCh).Should(Receive(Equal("done")))
	})

	It("fails to create a transient slice when not root after successfully connecting as non-root", func(ctx context.Context) {
		if os.Getuid() == 0 {
			Skip("must not be root")
		}

		const testsliceName = "machine-assertpid1test.slice"

		By("creating a new connection")
		sdconn := Successful(systemdoh.NewSystemBusConnection(ctx))
		DeferCleanup(sdconn.Close)

		By("Listing units")
		units := Successful(sdconn.ListUnitsByPatternsContext(ctx, nil, []string{"*.slice"}))
		Expect(units).NotTo(BeEmpty())

		By("creating a transient test slice unit")
		Expect(sdconn.StartTransientUnitContext(ctx,
			testsliceName,
			"replace",
			[]sddbus.Property{
				{Name: "AddRef", Value: dbus.MakeVariant(true)},
				sddbus.PropDescription("github.com/thediveo/cpuslicer/systemdoh/internal/assertpid1/bus_test.go"),
			})).Error().To(HaveOccurred())
	})

})
