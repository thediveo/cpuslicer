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

package systemdoh

import (
	"errors"
	"fmt"

	godbus "github.com/godbus/dbus/v5"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const unitExistsError = "org.freedesktop.systemd1.UnitExists"

var _ = Describe("testing dbus errors", Ordered, func() {

	It("returns false for a nil error", func() {
		Expect(IsUnitExists(nil)).To(BeFalse())
	})

	When("the error is a D-Bus error", func() {

		It("returns true when the error name is UnitExists", func() {
			err := godbus.Error{
				Name: unitExistsError,
			}
			Expect(IsUnitExists(err)).To(BeTrue())
		})

		It("returns false when the error name is different", func() {
			err := godbus.Error{
				Name: "org.freedesktop.systemd1.FooBar",
			}
			Expect(IsUnitExists(err)).To(BeFalse())
		})

	})

	When("the error is wrapped", func() {

		It("returns true when a wrapped D-Bus error is UnitExists", func() {
			err := fmt.Errorf("operation failed: %w", godbus.Error{
				Name: unitExistsError,
			})
			Expect(IsUnitExists(err)).To(BeTrue())
		})

		It("returns false when a wrapped D-Bus error has a different name", func() {
			err := fmt.Errorf("operation failed: %w", godbus.Error{
				Name: "org.freedesktop.systemd1.NoSuchUnit",
			})
			Expect(IsUnitExists(err)).To(BeFalse())
		})

	})

	When("the error is not a D-Bus error", func() {

		It("returns false for a regular Go error", func() {
			err := errors.New("some error")
			Expect(IsUnitExists(err)).To(BeFalse())
		})

		It("returns false for a wrapped regular Go error", func() {
			err := fmt.Errorf("operation failed: %w", errors.New("some error"))
			Expect(IsUnitExists(err)).To(BeFalse())
		})

	})

})
