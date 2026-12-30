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
	"fmt"
	"os"
	"time"

	sddbus "github.com/coreos/go-systemd/v22/dbus"
	"github.com/coreos/go-systemd/v22/unit"
	"github.com/godbus/dbus/v5"

	"github.com/thediveo/cpuslicer/systemdoh"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	. "github.com/onsi/gomega/gleak"
	. "github.com/thediveo/fdooze"
	. "github.com/thediveo/success"
)

var _ = Describe("systemd unit client references", Ordered, func() {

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

	It("discovers client references", func(ctx context.Context) {
		By("separately connecting as owner and observer")
		owner := Successful(systemdoh.NewSystemBusConnection(ctx))
		DeferCleanup(owner.Close)

		observer := Successful(systemdoh.NewDirectConnection(ctx))
		DeferCleanup(observer.Close)

		By("creating a transient (empty) slice with a reference")
		testslicename := "machine-" + unit.UnitNameEscape(fmt.Sprintf("assurance-test-refs%d", os.Getpid())) + ".slice"
		result := make(chan string, 1)
		Expect(owner.StartTransientUnitContext(ctx,
			testslicename,
			"fail",
			[]sddbus.Property{
				sddbus.PropDescription("assurance test slice"),
				{Name: "AddRef", Value: dbus.MakeVariant(true)},
			},
			result)).Error().NotTo(HaveOccurred())
		Eventually(ctx, result).Should(Receive(Equal("done")))
		DeferCleanup(func(ctx context.Context) {
			By("removing the assurance test slice")
			result := make(chan string, 1)
			Expect(owner.StopUnitContext(ctx, testslicename, "fail", result)).Error().NotTo(HaveOccurred())
			Eventually(ctx, result).Should(Receive(Equal("done")))
		})

		By("verifying that one of the client IDs matches the one reference")
		refs := AssignableTo[[]string](
			Successful(observer.GetUnitPropertyContext(ctx, testslicename, "Refs")).
				Value.Value())
		Expect(refs).To(HaveLen(1))
		Expect(owner.ClientIDs).To(ContainElement(refs[0]))
	})

})
