//go:build linux

// Copyright 2026 Canonical Ltd.
// Licensed under the AGPLv3, see LICENCE file for details.

package dummy

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/juju/tc"

	"github.com/juju/juju/core/network"
	"github.com/juju/juju/core/semversion"
	"github.com/juju/juju/core/version"
	"github.com/juju/juju/domain/deployment/charm"
	"github.com/juju/juju/internal/cloudconfig/instancecfg"
	jujutesting "github.com/juju/juju/internal/testing"
	"github.com/juju/juju/internal/tools"
)

type localControllerCharmSuite struct{}

func TestLocalControllerCharm(t *testing.T) { tc.Run(t, &localControllerCharmSuite{}) }

func (*localControllerCharmSuite) TestUsesOnlyMatchingArchive(c *tc.C) {
	dir := c.MkDir()
	track := fmt.Sprintf("%d.%d", version.Current.Major, version.Current.Minor)
	cfg := &instancecfg.InstanceConfig{Bootstrap: &instancecfg.BootstrapConfig{}}
	cfg.Bootstrap.ControllerModelConfig = jujutesting.ModelConfig(c)
	cfg.Bootstrap.ControllerCharmChannel = charm.Channel{Track: track, Risk: charm.Stable}
	err := cfg.SetTools(tools.List{{Version: semversion.Binary{Arch: "amd64"}}})
	c.Assert(err, tc.ErrorIsNil)

	check := func(expected string) {
		path, err := localControllerCharm(dir, cfg)
		c.Assert(err, tc.ErrorIsNil)
		c.Check(path, tc.Equals, expected)
	}
	check("")
	path := filepath.Join(dir, "juju-controller-"+track+"-stable-amd64.charm")
	c.Assert(os.WriteFile(path, nil, 0600), tc.ErrorIsNil)
	check(path)
	cfg.Bootstrap.ControllerCharmChannel.Risk = charm.Edge
	check("")
	cfg.Bootstrap.ControllerCharmChannel.Risk = charm.Stable
	cfg.Bootstrap.ControllerModelConfig = jujutesting.CustomModelConfig(c, jujutesting.Attrs{
		"charmhub-url": "https://charmhub.example.com",
	})
	check("")
	cfg.Bootstrap.ControllerCharm = filepath.Join(dir, "custom.charm")
	check(cfg.Bootstrap.ControllerCharm)
}

func TestFakeBootstrapAddressReadiness(t *testing.T) {
	dialled := network.NewMachineHostPorts(17070, "127.1.2.3")
	published := network.NewMachineHostPorts(17070, "10.0.2.100")
	machineIPs := []string{"127.1.2.3", "10.0.2.100"}
	tc.Check(t, hasPublishedMachineAddress([]network.MachineHostPorts{dialled}, machineIPs), tc.IsFalse)
	tc.Check(t, hasPublishedMachineAddress([]network.MachineHostPorts{published}, nil), tc.IsFalse)
	tc.Check(t, hasPublishedMachineAddress([]network.MachineHostPorts{dialled, published}, machineIPs), tc.IsTrue)
}
