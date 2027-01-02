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
	"cmp"
	"context"
	"fmt"
	"os"
	"os/signal"

	"github.com/spf13/cobra"
	"github.com/thediveo/clippy"
	_ "github.com/thediveo/clippy/debug"
	"github.com/thediveo/go-asciitree/v2"
	"golang.org/x/sys/unix"

	"github.com/thediveo/cpuslicer/systemdoh"
)

var style = asciitree.NewTreeStyler(asciitree.TreeStyle{
	Fork:     "├", // Don't print this on an FX-80/100 ;)
	Nodeconn: "─",
	Nofork:   "│",
	Lastnode: "└",
	Property: "📁",
})

func newRootCmd() (rootCmd *cobra.Command) {
	rootCmd = &cobra.Command{
		Use:     "cgroupunits",
		Short:   "cgroupunits shows the tree of cgroup-related scope, slice, and service systemd units",
		Version: "0.0.1",
		Args:    cobra.NoArgs,
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
			return clippy.BeforeCommand(cmd)
		},
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx, stop := signal.NotifyContext(context.Background(),
				os.Interrupt, unix.SIGTERM)
			defer stop()
			address, _ := cmd.PersistentFlags().GetString("address")
			address = cmp.Or(address, string(systemdoh.PrivateAddress))
			sdconn, err := systemdoh.NewDirectConnectionAt(ctx, address)
			if err != nil {
				return err
			}
			defer sdconn.Close()

			rootslice := discoverHierarchy(ctx, sdconn)
			if rootslice == nil {
				return nil
			}

			_, err = fmt.Fprint(cmd.OutOrStderr(),
				asciitree.Render(
					rootslice,
					newCgroubUnitVisitor(),
					style,
				))

			return err
		},
	}

	rootCmd.PersistentFlags().StringP(
		"address", "a", "unix:path=/run/systemd/private",
		"systemd manager API endpoint address")

	clippy.AddFlags(rootCmd)
	return
}
