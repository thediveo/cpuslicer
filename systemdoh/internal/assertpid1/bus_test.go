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
	"runtime"
	"syscall"
	"time"

	sddbus "github.com/coreos/go-systemd/v22/dbus"
	"github.com/godbus/dbus/v5"
	"github.com/thediveo/testily/concur"
	"github.com/thediveo/testily/tuples"

	"github.com/thediveo/cpuslicer/systemdoh"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	. "github.com/onsi/gomega/gleak"
	. "github.com/thediveo/fdooze"
	. "github.com/thediveo/success"
)

var _ = Describe("connecting via bus", Ordered, Serial, func() {

	BeforeEach(func() {
		goodgos := Goroutines()
		goodfds := Filedescriptors()
		DeferCleanup(func() {
			Eventually(Goroutines).Within(2 * time.Second).ProbeEvery(100 * time.Millisecond).
				ShouldNot(HaveLeaked(goodgos))
			Expect(Filedescriptors()).NotTo(HaveLeakedFds(goodfds))
		})
	})

	It("successfully does root things from a transient non-root", func(ctx context.Context) {
		if os.Getuid() != 0 {
			Skip("needs root")
		}

		const nobodyUID = 65534
		const testsliceName = "machine-assertpid1testC.slice"

		By("dropping root temporarily for all OS-level tasks in test spec")
		Expect(syscall.Setresuid(nobodyUID, nobodyUID, 0)).Error().NotTo(HaveOccurred())
		DeferCleanup(func() {
			By("switching test spoc back to root")
			Expect(syscall.Setresuid(0, 0, 0)).Error().NotTo(HaveOccurred())
		})

		By("ensuring that root-requiring ops fail on a new connection created as non-root")
		Expect(os.Getuid()).To(Equal(nobodyUID))
		nrsdconn := Successful(systemdoh.NewSystemBusConnection(ctx))
		DeferCleanup(nrsdconn.Close)

		Expect(nrsdconn.StartTransientUnitContext(ctx,
			testsliceName,
			"replace",
			[]sddbus.Property{
				{Name: "AddRef", Value: dbus.MakeVariant(true)},
				sddbus.PropDescription("github.com/thediveo/cpuslicer/systemdoh/internal/assertpid1/bus_test.go"),
			})).Error().To(HaveOccurred())

		By("creating a new connection on a uid 0 locked OS-level task")
		Expect(os.Getuid()).To(Equal(nobodyUID))
		sdconn := Successful(
			concur.GoSyncReturn(func() tuples.Pair[*systemdoh.Conn, error] {
				defer GinkgoRecover()
				runtime.LockOSThread()
				_, _, errno := syscall.RawSyscall(syscall.SYS_SETRESUID,
					^uintptr(0), uintptr(0), ^uintptr(0))
				Expect(errno).To(BeZero())
				return tuples.Pack2(systemdoh.NewSystemBusConnection(ctx))
			}).Unpack())
		DeferCleanup(sdconn.Close)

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

	It("successfully connects as root to systemd via system bus, then lists slices, creates and finally removes a transient slice", func(ctx context.Context) {
		if os.Getuid() != 0 {
			Skip("needs root")
		}

		const testsliceName = "machine-assertpid1testA.slice"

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

		const testsliceName = "machine-assertpid1testB.slice"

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
