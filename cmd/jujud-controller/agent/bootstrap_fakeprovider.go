// Copyright 2026 Canonical Ltd.
// Licensed under the AGPLv3, see LICENCE file for details.

package agent

import (
	"context"

	"github.com/juju/juju/agent/agentbootstrap"
	coredatabase "github.com/juju/juju/core/database"
	corelogger "github.com/juju/juju/core/logger"
	"github.com/juju/juju/core/model"
	cloudstate "github.com/juju/juju/domain/cloud/state"
	"github.com/juju/juju/internal/database"
	"github.com/juju/juju/internal/provider/dummy"
)

// The bootstrap command and machine agent have separate in-memory clouds.
func restoreFakeController(modelID string) {
	dummy.RestoreBootstrapInstance(modelID, startSimulatedAgents)
}

func withFakeCloud(initialize agentbootstrap.DqliteInitializerFunc) agentbootstrap.DqliteInitializerFunc {
	return func(ctx context.Context, mgr database.BootstrapNodeManager, modelID model.UUID, log corelogger.Logger, opts ...database.BootstrapOpt) error {
		allowFake := func(ctx context.Context, ctrl, _ coredatabase.TxnRunner) error {
			return cloudstate.AllowCloudType(ctx, ctrl, 667, "fake")
		}
		// The controller cloud row references this type during bootstrap.
		return initialize(ctx, mgr, modelID, log, append([]database.BootstrapOpt{allowFake}, opts...)...)
	}
}
