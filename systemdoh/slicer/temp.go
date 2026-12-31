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
	"fmt"
	"log/slog"
	"os"

	sddbus "github.com/coreos/go-systemd/v22/dbus"
	"github.com/thediveo/nonstd/xslog"

	"github.com/thediveo/cpuslicer/systemdoh"
	"github.com/thediveo/cpuslicer/systemdoh/cgroupunits"
)

const (
	TempGroupSliceName = "vetinari"
	TempSlicePrefix    = "auditors"
)

// EnsureTempGroupSlice creates, if not already existing, the transient
// top-level grouping slice below which we will group per test slices.
//
// Note: when initially creating this slice it has neither processes nor threads
// and thus is considered “inactive (dead)” by systemd. There thus won't be the
// corresponding cgroup at this time, so be patient.
func EnsureTempGroupSlice(ctx context.Context, sdconn *systemdoh.Conn) error {
	slicename := TempGroupSliceName + ".slice"
	jobch := make(chan string, 1)
	_, err := sdconn.StartTransientUnitContext(ctx,
		slicename,
		"fail",
		[]sddbus.Property{
			sddbus.PropDescription("github.com/thediveo/cpuslicer test slice"),
		},
		jobch,
	)
	if err != nil {
		if !systemdoh.IsUnitExists(err) {
			return err
		}
		return nil
	}
	select {
	case result := <-jobch:
		if result != "done" {
			return fmt.Errorf("failed to start transient unit %s: %s",
				slicename, result)
		}
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func CreateTempSlice(ctx context.Context, sdconn *systemdoh.Conn, name string) (unitname string, cleanup func(context.Context), err error) {
	slicename := cgroupunits.EscapedJoin(
		TempGroupSliceName,
		fmt.Sprintf("%s-%s-%d.slice", TempSlicePrefix, name, os.Getpid()))
	jobch := make(chan string, 1)
	_, err = sdconn.StartTransientUnitContext(ctx,
		slicename,
		"fail",
		[]sddbus.Property{
			sddbus.PropDescription("github.com/thediveo/cpuslicer test slice"),
		},
		jobch,
	)
	if err != nil {
		return "", nil, err
	}
	select {
	case result := <-jobch:
		if result != "done" {
			return "", nil, fmt.Errorf("failed to start transient unit %s: %s",
				slicename, result)
		}
		return slicename, func(ctx context.Context) {
			jobch := make(chan string, 1)
			_, err := sdconn.StopUnitContext(ctx, slicename, "fail", jobch)
			if err != nil {
				slog.Error("cannot stop",
					slog.String("unit", slicename),
					xslog.Error(err))
				return
			}
			select {
			case <-jobch:
			case <-ctx.Done():
			}
		}, nil
	case <-ctx.Done():
		return "", nil, ctx.Err()
	}
}
