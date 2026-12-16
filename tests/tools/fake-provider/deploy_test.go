//go:build linux

// Copyright 2026 Canonical Ltd.
// Licensed under the AGPLv3, see LICENCE file for details.

package fakeprovider_test

import (
	"errors"
	"net/http"
	"time"

	"github.com/juju/clock"
	"github.com/juju/names/v6"
	"github.com/juju/tc"
	"github.com/juju/worker/v5"

	"github.com/juju/juju/api"
	"github.com/juju/juju/core/machine"
	"github.com/juju/juju/core/model"
	"github.com/juju/juju/core/status"
	"github.com/juju/juju/core/unit"
	"github.com/juju/juju/domain/application/charm"
	applicationerrors "github.com/juju/juju/domain/application/errors"
	machineerrors "github.com/juju/juju/domain/machine/errors"
	"github.com/juju/juju/environs"
	"github.com/juju/juju/internal/cloudconfig/instancecfg"
	loggertesting "github.com/juju/juju/internal/logger/testing"
	"github.com/juju/juju/internal/services"
	"github.com/juju/juju/internal/worker/asynccharmdownloader"
)

type hostedModel struct {
	services   services.DomainServices
	download   worker.Worker
	downloaded <-chan struct{}
}

// Advance only units that Juju has created and assigned to a machine.
// Downloads run in the background so closing the harness can cancel them.
func (s *controllerSuite) advanceUnits(c *tc.C, id model.UUID, h *hostedModel) {
	ctx := c.Context()
	if h.download != nil {
		select {
		case <-h.downloaded:
			c.Assert(h.download.Wait(), tc.ErrorIsNil)
			h.download = nil
		default:
			return
		}
	}
	app := h.services.Application()
	units, err := app.GetAllUnitNames(ctx)
	c.Assert(err, tc.ErrorIsNil)
	for _, name := range units {
		agent, _, err := h.services.Status().GetUnitDisplayAndAgentStatus(ctx, name)
		c.Assert(err, tc.ErrorIsNil)
		if agent.Status != status.Allocating {
			continue
		}
		locator, err := app.GetCharmLocatorByApplicationName(ctx, name.Application())
		c.Assert(err, tc.ErrorIsNil)
		c.Assert(locator.Name, tc.Equals, "ubuntu-lite", tc.Commentf("unsupported simulated workload"))
		c.Assert(locator.Source, tc.Equals, charm.CharmHubSource)
		available, err := app.IsCharmAvailable(ctx, locator)
		c.Assert(err, tc.ErrorIsNil)
		if !available {
			appID, err := app.GetApplicationUUIDByName(ctx, name.Application())
			c.Assert(err, tc.ErrorIsNil)
			logger := loggertesting.WrapCheckLog(c)
			downloader := asynccharmdownloader.NewDownloader(http.DefaultClient, logger)
			w := asynccharmdownloader.NewAsyncDownloadWorker(appID, app, downloader, clock.WallClock, logger)
			h.download, h.downloaded = w, worker.Dead(w)
			return
		}
		s.startUnit(c, id, h, name, locator)
	}
}

func (s *controllerSuite) startUnit(c *tc.C, id model.UUID, h *hostedModel, name unit.Name, locator charm.CharmLocator) {
	ctx := c.Context()
	app, states := h.services.Application(), h.services.Status()
	host, err := app.GetUnitMachineName(ctx, name)
	if errors.Is(err, applicationerrors.UnitMachineNotAssigned) {
		return
	}
	c.Assert(err, tc.ErrorIsNil)
	s.startMachine(c, id, h, host)
	now := time.Now().UTC()
	err = app.UpdateUnitCharm(ctx, name, locator)
	c.Assert(err, tc.ErrorIsNil)
	_, err = states.SetUnitPresence(ctx, name)
	c.Assert(err, tc.ErrorIsNil)
	err = states.SetUnitWorkloadStatus(ctx, name, status.StatusInfo{Status: status.Active, Message: "simulated workload", Since: &now})
	c.Assert(err, tc.ErrorIsNil)
	err = states.SetUnitAgentStatus(ctx, name, status.StatusInfo{Status: status.Idle, Since: &now})
	c.Assert(err, tc.ErrorIsNil)
}

func (s *controllerSuite) startMachine(c *tc.C, id model.UUID, h *hostedModel, host machine.Name) {
	ctx := c.Context()
	machines, states := h.services.Machine(), h.services.Status()
	machineID, err := machines.GetMachineUUID(ctx, host)
	c.Assert(err, tc.ErrorIsNil)
	_, err = machines.GetInstanceID(ctx, machineID)
	if !errors.Is(err, machineerrors.NotProvisioned) {
		c.Assert(err, tc.ErrorIsNil)
		return
	}
	info, err := machines.GetMachineProvisioningInfo(ctx, host)
	c.Assert(err, tc.ErrorIsNil)
	cfg := &instancecfg.InstanceConfig{
		MachineId:    host.String(),
		MachineNonce: machineID.String(),
		APIInfo:      &api.Info{Tag: names.NewMachineTag(host.String())},
	}
	inst, err := s.environment(c, id).StartInstance(ctx, environs.StartInstanceParams{
		ControllerUUID: s.ControllerUUID,
		Constraints:    info.Constraints,
		InstanceConfig: cfg,
	})
	c.Assert(err, tc.ErrorIsNil)
	instanceID := inst.Instance.Id()
	err = machines.SetMachineCloudInstance(ctx, machineID, instanceID, string(instanceID), cfg.MachineNonce, inst.Hardware)
	c.Assert(err, tc.ErrorIsNil)
	now := time.Now().UTC()
	err = states.SetInstanceStatus(ctx, host, status.StatusInfo{Status: status.Running, Since: &now})
	c.Assert(err, tc.ErrorIsNil)
	_, err = states.SetMachinePresence(ctx, host)
	c.Assert(err, tc.ErrorIsNil)
	err = states.SetMachineStatus(ctx, host, status.StatusInfo{Status: status.Started, Since: &now})
	c.Assert(err, tc.ErrorIsNil)
}

func (h *hostedModel) stopDownload() {
	if h.download != nil {
		worker.Stop(h.download)
		h.download = nil
	}
}
