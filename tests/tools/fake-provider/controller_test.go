//go:build linux

// Copyright 2026 Canonical Ltd.
// Licensed under the AGPLv3, see LICENCE file for details.

package fakeprovider_test

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"runtime"
	"testing"

	"github.com/juju/tc"
	"golang.org/x/sys/unix"

	"github.com/juju/juju/core/life"
	"github.com/juju/juju/core/machine"
	"github.com/juju/juju/core/model"
	"github.com/juju/juju/core/permission"
	"github.com/juju/juju/core/providertracker"
	"github.com/juju/juju/core/semversion"
	"github.com/juju/juju/core/unit"
	"github.com/juju/juju/core/version"
	applicationerrors "github.com/juju/juju/domain/application/errors"
	machineerrors "github.com/juju/juju/domain/machine/errors"
	modelerrors "github.com/juju/juju/domain/model/errors"
	"github.com/juju/juju/domain/removal"
	removalerrors "github.com/juju/juju/domain/removal/errors"
	"github.com/juju/juju/environs"
	envtesting "github.com/juju/juju/environs/testing"
	"github.com/juju/juju/internal/provider/dummy"
	coretesting "github.com/juju/juju/internal/testing"
	"github.com/juju/juju/internal/tools"
	jujutesting "github.com/juju/juju/juju/testing"
)

var controllerName = flag.String("fake-controller", "", "serve a local integration-test controller")

type controllerSuite struct {
	jujutesting.ApiServerSuite
}

// TestController serves one shell suite. Closing stdin releases the fixture.
func TestController(t *testing.T) {
	if *controllerName == "" {
		t.Skip("started by the fake bootstrap helper")
	}
	t.Setenv("TMPDIR", "/dev/shm")
	s := &controllerSuite{}
	s.LoopbackOnly = true
	s.WithLeaseManager = true
	tc.Run(t, s)
}

func (s *controllerSuite) SetUpTest(c *tc.C) {
	s.ProviderFactory = dummyFactory{func(ctx context.Context, id string) (environs.OpenParams, error) {
		cfg, err := s.ModelDomainServices(c, model.UUID(id)).Config().ModelConfig(ctx)
		if err != nil {
			return environs.OpenParams{}, err
		}
		return environs.OpenParams{
			Config: cfg, Cloud: coretesting.FakeCloudSpec(), ControllerUUID: s.ControllerUUID,
		}, nil
	}}
	s.ApiServerSuite.SetUpTest(c)
	err := s.ControllerDomainServices(c).Access().AddExternalUser(c.Context(), permission.EveryoneUserName, "", s.AdminUserUUID)
	c.Assert(err, tc.ErrorIsNil)
}

func (s *controllerSuite) TestServe(c *tc.C) {
	ctx := envtesting.BootstrapTestContext(c)
	provider, err := s.ProviderFactory.ProviderForModel(ctx, s.ControllerModelUUID())
	c.Assert(err, tc.ErrorIsNil)
	err = provider.PrepareForBootstrap(ctx, *controllerName)
	c.Assert(err, tc.ErrorIsNil)
	binary := semversion.Binary{Number: version.Current, Release: "ubuntu", Arch: runtime.GOARCH}
	_, err = provider.Bootstrap(ctx, environs.BootstrapParams{
		ControllerConfig: s.ControllerConfig,
		AvailableTools:   tools.List{{Version: binary}},
	})
	c.Assert(err, tc.ErrorIsNil)
	defer func() { c.Check(provider.DestroyController(ctx, s.ControllerUUID), tc.ErrorIsNil) }()
	ids, err := provider.(environs.Environ).ControllerInstances(ctx, s.ControllerUUID)
	c.Assert(err, tc.ErrorIsNil)
	c.Assert(ids, tc.HasLen, 1)
	c.Check(string(ids[0]), tc.Equals, dummy.BootstrapInstanceId)

	clientDir := registerClient(c, &s.ApiServerSuite, *controllerName)
	// Descriptor 3 is the private reply pipe to the harness. Go test owns stdout.
	reply := os.NewFile(3, "harness")
	defer reply.Close()
	_, err = fmt.Fprintln(reply, clientDir)
	c.Assert(err, tc.ErrorIsNil)

	// The lifetime pipe closes when the harness exits. Reconcile all dying
	// models, including ones created and destroyed directly by the CLI.
	control := s.ControllerDomainServices(c).Model()
	hosted := make(map[model.UUID]*hostedModel)
	defer func() {
		for _, h := range hosted {
			h.stopDownload()
		}
	}()
	pipe := []unix.PollFd{{Fd: int32(os.Stdin.Fd()), Events: unix.POLLIN}}
	for {
		n, err := unix.Poll(pipe, 100)
		if err == unix.EINTR {
			continue
		}
		c.Assert(err, tc.ErrorIsNil)
		models, err := control.GetAllModels(ctx)
		c.Assert(err, tc.ErrorIsNil)
		for _, m := range models {
			if m.UUID == s.DomainServicesSuite.ControllerModelUUID || m.UUID == s.DefaultModelUUID {
				continue
			}
			if n > 0 {
				c.Errorf("hosted model %s still exists at shutdown", m.Name)
				continue
			}
			h := hosted[m.UUID]
			if h == nil {
				store := s.ObjectStore(c, m.UUID.String())
				h = &hostedModel{services: s.DomainServicesGetter(c, store, s.NoopLeaseManager(c))(m.UUID)}
				hosted[m.UUID] = h
			}
			switch m.Life {
			case life.Alive:
				s.advanceUnits(c, m.UUID, h)
			case life.Dying:
				h.stopDownload()
				s.removeEntities(c, m.UUID, h)
			case life.Dead:
				s.finishModelRemoval(c, m.UUID, h)
				delete(hosted, m.UUID)
			}
		}
		if n > 0 {
			return
		}
	}
}

// Acknowledge the teardown steps normally performed by the unit and machine
// agents. Removal jobs still enforce the domain's dependency ordering.
func (s *controllerSuite) removeEntities(c *tc.C, id model.UUID, h *hostedModel) {
	ctx := c.Context()
	service := h.services.Removal()
	jobs, err := service.GetAllJobs(ctx)
	c.Assert(err, tc.ErrorIsNil)
	for _, job := range jobs {
		switch job.RemovalType {
		case removal.UnitJob:
			err := service.MarkUnitAsDead(ctx, unit.UUID(job.EntityUUID))
			if !errors.Is(err, applicationerrors.UnitNotFound) {
				c.Assert(err, tc.ErrorIsNil)
			}
		case removal.MachineJob:
			machineID := machine.UUID(job.EntityUUID)
			err := service.MarkMachineAsDead(ctx, machineID)
			if errors.Is(err, removalerrors.MachineHasUnits) {
				continue
			}
			if !errors.Is(err, machineerrors.MachineNotFound) {
				c.Assert(err, tc.ErrorIsNil)
				s.stopInstance(c, id, h, machineID)
			}
		}
		err = service.ExecuteJob(ctx, job)
		c.Assert(err, tc.ErrorIsNil)
	}
}

func (s *controllerSuite) stopInstance(c *tc.C, id model.UUID, h *hostedModel, machineID machine.UUID) {
	ctx := c.Context()
	inst, err := h.services.Machine().GetInstanceID(ctx, machineID)
	if !errors.Is(err, machineerrors.NotProvisioned) {
		c.Assert(err, tc.ErrorIsNil)
		err = s.environment(c, id).StopInstances(ctx, inst)
		c.Assert(err, tc.ErrorIsNil)
	}
	err = h.services.Removal().MarkInstanceAsDead(ctx, machineID)
	c.Assert(err, tc.ErrorIsNil)
}

func (s *controllerSuite) finishModelRemoval(c *tc.C, id model.UUID, h *hostedModel) {
	ctx := c.Context()
	env := s.environment(c, id)
	instances, err := env.AllInstances(ctx)
	c.Assert(err, tc.ErrorIsNil)
	c.Assert(instances, tc.HasLen, 0)
	err = h.services.Removal().DeleteModel(ctx, id)
	c.Assert(err, tc.ErrorIsNil)
	_, err = h.services.Model().GetModelLife(ctx, id)
	c.Assert(err, tc.ErrorIs, modelerrors.NotFound)
	_, err = env.AllInstances(ctx)
	c.Assert(err, tc.ErrorMatches, "model is not prepared")
}

func (s *controllerSuite) environment(c *tc.C, id model.UUID) environs.Environ {
	provider, err := s.ProviderFactory.ProviderForModel(c.Context(), id.String())
	c.Assert(err, tc.ErrorIsNil)
	return provider.(environs.Environ)
}

type dummyFactory struct {
	configForModel func(context.Context, string) (environs.OpenParams, error)
}

func (f dummyFactory) ProviderForModel(ctx context.Context, id string) (providertracker.Provider, error) {
	args, err := f.configForModel(ctx, id)
	if err != nil {
		return nil, err
	}
	return environs.New(ctx, args, environs.NoopCredentialInvalidator())
}

func (dummyFactory) EphemeralProviderFromConfig(ctx context.Context, cfg providertracker.EphemeralProviderConfig) (providertracker.Provider, error) {
	if cfg.CloudSpec.Type != "dummy" {
		return nil, fmt.Errorf("fake controller does not support cloud type %q", cfg.CloudSpec.Type)
	}
	return environs.New(ctx, environs.OpenParams{
		Config: cfg.ModelConfig, Cloud: cfg.CloudSpec, ControllerUUID: cfg.ControllerUUID.String(),
	}, environs.NoopCredentialInvalidator())
}
