// Copyright 2026 Canonical Ltd.
// Licensed under the AGPLv3, see LICENCE file for details.

package dummy

import (
	"context"

	"github.com/juju/juju/internal/cloudconfig/instancecfg"
)

// RestoreBootstrapInstance seeds machine 0 when a CI controller process starts.
func RestoreBootstrapInstance(modelUUID string, start func(string, *instancecfg.InstanceConfig) context.CancelFunc) {
	dummy.mu.Lock()
	defer dummy.mu.Unlock()
	dummy.startAgents = start
	state := newState("controller", dummy.ops)
	state.addBootstrapInstance("")
	dummy.state[modelUUID] = state
}
