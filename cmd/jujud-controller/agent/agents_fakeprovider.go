// Copyright 2026 Canonical Ltd.
// Licensed under the AGPLv3, see LICENCE file for details.

package agent

import (
	"context"
	"fmt"
	"time"

	"github.com/juju/clock"
	"github.com/juju/names/v6"
	"github.com/juju/worker/v5"

	"github.com/juju/juju/api"
	"github.com/juju/juju/api/agent/deployer"
	leadershipapi "github.com/juju/juju/api/agent/leadership"
	"github.com/juju/juju/api/agent/machiner"
	"github.com/juju/juju/api/agent/uniter"
	"github.com/juju/juju/core/life"
	"github.com/juju/juju/core/status"
	"github.com/juju/juju/domain/deployment/charm"
	"github.com/juju/juju/internal/cloudconfig/instancecfg"
	"github.com/juju/juju/internal/password"
	"github.com/juju/juju/internal/worker/leadership"
	"github.com/juju/juju/rpc/params"
)

// The provisioner owns the credentials and records the instance after returning
// from StartInstance. Authenticate asynchronously like a booting guest.
func startSimulatedAgents(modelID string, cfg *instancecfg.InstanceConfig) context.CancelFunc {
	info := *cfg.APIInfo
	info.ModelTag = names.NewModelTag(modelID)
	info.Nonce = cfg.MachineNonce
	tag := names.NewMachineTag(cfg.MachineId)
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		for ctx.Err() == nil {
			err := simulateMachine(ctx, info, tag)
			if err == nil || ctx.Err() != nil {
				return
			}
			logger.Warningf(ctx, "simulated %s in %s: %v", tag, modelID, err)
			select {
			case <-ctx.Done():
				return
			case <-time.After(time.Second):
			}
		}
	}()
	return cancel
}

func simulateMachine(ctx context.Context, info api.Info, tag names.MachineTag) error {
	conn, err := api.Open(ctx, &info, api.DialOpts{Timeout: 5 * time.Second})
	if err != nil {
		return err
	}
	defer conn.Close()
	machine, err := machiner.NewClient(conn).Machine(ctx, tag)
	if err != nil {
		return err
	}
	if machine.Life() == life.Alive {
		if err = machine.SetStatus(ctx, status.Started, "", nil); err != nil {
			return err
		}
	}
	assignments := deployer.NewClient(conn)
	host, err := assignments.Machine(tag)
	if err != nil {
		return err
	}
	watch, err := host.WatchUnits(ctx)
	if err != nil {
		return err
	}
	defer worker.Stop(watch)
	units := make(map[string]*simulatedUnit)
	defer func() {
		for _, u := range units {
			u.close()
		}
	}()
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case changed, ok := <-watch.Changes():
			if !ok {
				return watch.Wait()
			}
			for _, name := range changed {
				if units[name] == nil {
					units[name] = &simulatedUnit{}
				}
			}
		case <-tick.C:
		}
		for name, u := range units {
			tag := names.NewUnitTag(name)
			assignment, err := assignments.Unit(ctx, tag)
			if params.IsCodeNotFoundOrCodeUnauthorized(err) {
				u.close()
				delete(units, name)
				continue
			}
			if err == nil {
				err = u.advance(ctx, assignment, info, tag)
			}
			if err != nil {
				logger.Warningf(ctx, "simulated unit %s in %s: %v", name, info.ModelTag.Id(), err)
			}
		}
		if err = machine.Refresh(ctx); err != nil {
			return err
		}
		if machine.Life() != life.Alive && len(units) == 0 {
			return machine.EnsureDead(ctx)
		}
	}
}

type simulatedUnit struct {
	conn        api.Connection
	unit        *uniter.Unit
	client      *uniter.Client
	leadership  *leadership.Tracker
	reportedURL string
}

func (u *simulatedUnit) close() {
	if u.leadership != nil {
		worker.Stop(u.leadership)
	}
	if u.conn != nil {
		u.conn.Close()
	}
}

func (u *simulatedUnit) advance(ctx context.Context, assignment *deployer.Unit, info api.Info, tag names.UnitTag) error {
	if u.conn != nil {
		select {
		case <-u.conn.Broken():
			u.close()
			*u = simulatedUnit{}
		default:
		}
	}
	if assignment.Life() != life.Alive {
		if assignment.Life() == life.Dying && u.unit != nil {
			if err := u.unit.EnsureDead(ctx); err != nil {
				return err
			}
		}
		return assignment.Remove(ctx)
	}
	if u.unit == nil {
		if err := u.login(ctx, assignment, info, tag); err != nil {
			return err
		}
	}
	app, err := u.unit.Application(ctx)
	if err != nil {
		return err
	}
	url, _, err := app.CharmURL(ctx)
	if err != nil {
		return err
	}
	if url == u.reportedURL {
		return nil
	}
	ref, err := charm.ParseURL(url)
	if err != nil {
		return err
	}
	switch ref.Name {
	case "ubuntu-lite", "ubuntu", "ubuntu-plus", "juju-qa-test", "juju-qa-fixed-rev", "juju-qa-refresher", "refresher":
		// These fixtures exercise assignment and revision tracking without hooks.
	default:
		msg := fmt.Sprintf("unsupported simulated charm %q", url)
		err = u.unit.SetUnitStatus(ctx, status.Blocked, msg, nil)
		if err == nil {
			u.reportedURL = url
		}
		return err
	}
	target, err := u.client.Charm(url)
	if err != nil {
		return err
	}
	if _, err = target.ArchiveSha256(ctx); err != nil {
		return err
	}
	if err = u.unit.SetCharm(ctx, url); err != nil {
		return err
	}
	// A supported unit participates in normal application leadership for
	// the lifetime of its session, including renewal and handover.
	if u.leadership == nil {
		u.leadership = leadership.NewTracker(tag, leadershipapi.NewClient(u.conn), clock.WallClock, 30*time.Second)
	}
	if err = u.unit.SetUnitStatus(ctx, status.Active, "simulated workload", nil); err != nil {
		return err
	}
	if err = u.unit.SetAgentStatus(ctx, status.Idle, "", nil); err != nil {
		return err
	}
	u.reportedURL = url
	logger.Infof(ctx, "simulated %s in %s is idle at %s", tag, info.ModelTag.Id(), url)
	return nil
}

func (u *simulatedUnit) login(ctx context.Context, assignment *deployer.Unit, info api.Info, tag names.UnitTag) error {
	secret, err := password.RandomPassword()
	if err != nil {
		return err
	}
	if err = assignment.SetPassword(ctx, secret); err != nil {
		return err
	}
	info.Tag, info.Password, info.Nonce = tag, secret, ""
	conn, err := api.Open(ctx, &info, api.DialOpts{Timeout: 5 * time.Second})
	if err != nil {
		return err
	}
	client := uniter.NewClient(conn, tag)
	unit, err := client.Unit(ctx, tag)
	if err != nil {
		conn.Close()
		return err
	}
	u.conn, u.client, u.unit = conn, client, unit
	return nil
}
