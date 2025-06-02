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
	"context"
	"os"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	. "github.com/thediveo/success"
)

var _ = Describe("creating direct systemd connections, the correct way", Ordered, func() {

	BeforeAll(func() {
		if os.Getuid() != 0 {
			Skip("needs root")
		}
	})

	It("establishes a connection that cannot be cancelled afterwards", func(ctx context.Context) {
		connectonlyctx, cancel := context.WithCancel(ctx)
		defer cancel()

		conn := Successful(NewDirectConnection(connectonlyctx))
		Expect(conn).NotTo(BeNil())
		DeferCleanup(conn.Close)

		cancel()
		units := Successful(conn.ListUnitsContext(ctx))
		Expect(units).NotTo(BeEmpty())
	})

	It("should reject a cancelled context", func(ctx context.Context) {
		connectonlyctx, cancel := context.WithCancel(ctx)
		cancel()

		Expect(NewDirectConnection(connectonlyctx)).Error().To(HaveOccurred())
	})

	It("should reject an expired context", func(ctx context.Context) {
		connectonlyctx, cancel := context.WithDeadline(ctx, time.Now().Add(-time.Second))
		defer cancel()

		Expect(NewDirectConnection(connectonlyctx)).Error().To(HaveOccurred())
	})

})
