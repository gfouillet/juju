//go:build linux

// Copyright 2026 Canonical Ltd.
// Licensed under the AGPLv3, see LICENCE file for details.

package dummy

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/juju/clock"
	"github.com/juju/errors"
	"github.com/juju/names/v6"
	"github.com/juju/retry"

	"github.com/juju/juju/agent"
	"github.com/juju/juju/api"
	"github.com/juju/juju/api/client/client"
	"github.com/juju/juju/cloud"
	"github.com/juju/juju/core/instance"
	"github.com/juju/juju/core/network"
	"github.com/juju/juju/core/version"
	"github.com/juju/juju/environs"
	"github.com/juju/juju/environs/simplestreams"
	envtools "github.com/juju/juju/environs/tools"
	"github.com/juju/juju/internal/charmhub"
	"github.com/juju/juju/internal/cloudconfig/instancecfg"
	"github.com/juju/juju/internal/uuid"
)

type fakeProvider struct{ *environProvider }
type localEnviron struct{ *environ }

// RegisterFake registers the local provider and its agent binary source.
func RegisterFake() {
	environs.RegisterProvider("fake", fakeProvider{&dummy})
	envtools.RegisterToolsDataSourceFunc("fake", func(env environs.Environ) (simplestreams.DataSource, error) {
		if _, ok := env.(*localEnviron); !ok {
			return nil, errors.NotSupportedf("local fake agent binaries")
		}
		dir, err := fakeToolsDir()
		if err != nil {
			return nil, err
		}
		source := url.URL{Scheme: "file", Path: filepath.Join(dir, "tools")}
		return simplestreams.NewDataSource(simplestreams.Config{Description: "local fake agent", BaseURL: source.String(), Priority: simplestreams.SPECIFIC_CLOUD_DATA}), nil
	})
}

func (p fakeProvider) DetectClouds() ([]cloud.Cloud, error) {
	// The development cloud is only available by explicit name.
	return nil, nil
}

func (p fakeProvider) DetectCloud(name string) (cloud.Cloud, error) {
	if name != "fake" {
		return cloud.Cloud{}, errors.NotFoundf("cloud %q", name)
	}
	return p.localCloud(), nil
}

func (fakeProvider) localCloud() cloud.Cloud {
	return cloud.Cloud{
		Name:        "fake",
		Type:        "fake",
		Description: "Local Juju controller with simulated machines and units",
		AuthTypes:   []cloud.AuthType{cloud.EmptyAuthType},
		Regions:     []cloud.Region{{Name: "dummy-region"}},
	}
}

func (p fakeProvider) DetectRegions() ([]cloud.Region, error) {
	return p.localCloud().Regions, nil
}

func (p fakeProvider) Open(ctx context.Context, args environs.OpenParams, invalidator environs.CredentialInvalidator) (environs.Environ, error) {
	env, err := p.environProvider.Open(ctx, args, invalidator)
	if err != nil {
		return nil, err
	}
	// Inside the controller the provisioner manages only the in-memory cloud.
	if env.(*environ).startAgents != nil {
		return env, nil
	}
	return &localEnviron{env.(*environ)}, nil
}

func fakeToolsDir() (string, error) {
	if dir := os.Getenv("JUJU_FAKE_TOOLS_DIR"); dir != "" {
		return filepath.Abs(dir)
	}
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(exe), "fake-provider"), nil
}

func (e *localEnviron) Bootstrap(ctx environs.BootstrapContext, args environs.BootstrapParams) (*environs.BootstrapResult, error) {
	result, err := e.environ.Bootstrap(ctx, args)
	if err != nil {
		return nil, err
	}
	finalize := result.CloudBootstrapFinalizer
	result.CloudBootstrapFinalizer = func(ctx environs.BootstrapContext, cfg *instancecfg.InstanceConfig, opts environs.BootstrapDialOpts) error {
		if err := finalize(ctx, cfg, opts); err != nil {
			return err
		}
		cons := args.BootstrapConstraints
		cfg.Bootstrap.BootstrapMachineHardwareCharacteristics = &instance.HardwareCharacteristics{
			Arch: cons.Arch, Mem: cons.Mem, CpuCores: cons.CpuCores, CpuPower: cons.CpuPower, RootDisk: cons.RootDisk, Tags: cons.Tags,
		}
		return e.startController(ctx, cfg)
	}
	return result, nil
}

const fakeControllerLabel = "org.juju.fake-controller"

func (e *localEnviron) startController(ctx environs.BootstrapContext, cfg *instancecfg.InstanceConfig) error {
	id := cfg.ControllerTag.Id()
	uuidBytes, err := uuid.UUIDFromString(id)
	if err != nil {
		return err
	}
	// A distinct loopback address lets Juju use its configured API port on
	// both sides of the container without reserving a shared host port.
	host := net.IPv4(127, uuidBytes[0], uuidBytes[1], uuidBytes[2]).String()
	dir, err := fakeToolsDir()
	if err != nil {
		return err
	}
	tool := cfg.ToolsList()[0]
	if tool.Version.Number != version.Current {
		return fmt.Errorf("fake requires agent %s, got %s", version.Current, tool.Version)
	}
	executable := filepath.Join(dir, "jujud")
	archive := filepath.Join(dir, "tools", "released", "juju-"+tool.Version.String()+".tgz")
	for _, path := range []string{executable, archive} {
		if _, err := os.Stat(path); err != nil {
			return fmt.Errorf("local fake controller assets (make fake-provider): %w", err)
		}
	}
	seed, err := os.MkdirTemp("/dev/shm", "juju-fake-bootstrap-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(seed)
	if err := writeSeed(seed, cfg); err != nil {
		return err
	}
	port := cfg.ControllerConfig.APIPort()
	charm, err := localControllerCharm(dir, cfg)
	if err != nil {
		return err
	}
	containerID, err := launchController(ctx, id, host, port, executable, archive, seed, tool.Version.String(), charm)
	if err != nil {
		return err
	}
	info := *cfg.APIInfo
	info.Tag = names.NewUserTag("admin")
	info.Addrs = []string{net.JoinHostPort(host, fmt.Sprint(port))}
	if err := waitForController(ctx, containerID, info); err != nil {
		return err
	}
	estate, err := e.state()
	if err != nil {
		return err
	}
	estate.mu.Lock()
	defer estate.mu.Unlock()
	inst := estate.insts[BootstrapInstanceId]
	inst.mu.Lock()
	defer inst.mu.Unlock()
	// This is the provider endpoint reachable from the bootstrap client.
	// Juju discards addresses scoped to the guest machine itself.
	inst.addresses = network.NewMachineAddresses([]string{host}, network.WithScope(network.ScopeCloudLocal)).AsProviderAddresses()
	return nil
}

// Prefer an explicit local charm. A packaged charm is valid only for the
// public store, channel and architecture for which it was downloaded.
func localControllerCharm(dir string, cfg *instancecfg.InstanceConfig) (string, error) {
	if path := cfg.Bootstrap.ControllerCharm; path != "" {
		return filepath.Abs(path)
	}
	track := fmt.Sprintf("%d.%d", version.Current.Major, version.Current.Minor)
	store, _ := cfg.Bootstrap.ControllerModelConfig.CharmHubURL()
	if store != charmhub.DefaultServerURL || cfg.Bootstrap.ControllerCharmChannel.String() != track+"/stable" {
		return "", nil
	}
	name := fmt.Sprintf("juju-controller-%s-stable-%s.charm", track, cfg.ToolsList()[0].Version.Arch)
	path := filepath.Join(dir, name)
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return "", nil
	} else if err != nil {
		return "", err
	}
	return path, nil
}

// Bootstrap state lives in tmpfs. The controller reads the tool and charm
// archives from read-only mounts.
func launchController(ctx context.Context, id, host string, port int, executable, archive, seed, agentVersion, charm string) (string, error) {
	ip, err := exec.LookPath("busybox")
	if err != nil {
		return "", err
	}
	image := os.Getenv("JUJU_FAKE_IMAGE")
	if image == "" {
		image = "public.ecr.aws/ubuntu/ubuntu:24.04"
	}
	args := []string{"run", "--detach", "--pull=never", "--read-only", "--network=slirp4netns",
		"--name", "juju-fake-" + id,
		"--label", fakeControllerLabel + "=" + id,
		"-p", fmt.Sprintf("%s:%d:%d", host, port, port),
		"--tmpfs", "/run", "--tmpfs", "/tmp",
		"--tmpfs", "/usr/local/bin", "--tmpfs", "/usr/bin:exec,tmpcopyup",
		"--tmpfs", "/etc/profile.d", "--tmpfs", "/var/log/juju",
		"--tmpfs", "/var/lib/juju", "--tmpfs", "/home/ubuntu",
		"-v", "/etc/ssl/certs/ca-certificates.crt:/etc/ssl/certs/ca-certificates.crt:ro",
		"-v", ip + ":/usr/local/sbin/ip:ro",
		"-v", executable + ":/opt/jujud:ro",
		"-v", archive + ":/opt/tools.tar.gz:ro",
		"-v", seed + ":/opt/seed:ro"}
	if charm != "" {
		args = append(args, "-v", charm+":/var/lib/juju/charms/controller.charm:ro")
	}
	args = append(args, "--entrypoint", "/bin/sh", image, "-ec", startLocalController, "bootstrap", agentVersion)
	return podman(ctx, args...)
}

const startLocalController = `umask 077
cd /var/lib/juju
mkdir -p agents/machine-0 "tools/$1"
cp /opt/seed/agent.conf agents/machine-0/
cp /opt/seed/bootstrap-params .
cp /opt/seed/downloaded-tools.txt "tools/$1/"
ln -s /opt/jujud "tools/$1/jujud"
ln -s /opt/tools.tar.gz "tools/$1/tools.tar.gz"
ln -s "$1" tools/machine-0
/opt/jujud bootstrap-state
exec /opt/jujud machine --machine-id 0`

// The machiner reports its interface before the API address setter publishes
// it. Provisioning needs the published endpoint to construct agent tools URLs.
func waitForController(ctx context.Context, containerID string, info api.Info) error {
	return retry.Call(retry.CallArgs{Clock: clock.WallClock, Stop: ctx.Done(), Delay: time.Second, Attempts: 120,
		Func: func() error {
			state, err := podman(ctx, "inspect", "--format", "{{.State.Status}}", containerID)
			if err != nil {
				return err
			}
			if state != "running" {
				logs, _ := podman(ctx, "logs", "--tail", "10", containerID)
				return errors.NotProvisionedf("controller container %s is %s (%s)", containerID, state, logs)
			}
			conn, err := api.Open(ctx, &info, api.DialOpts{Timeout: 3 * time.Second})
			if err != nil {
				return err
			}
			defer conn.Close()
			status, err := client.NewClient(conn, logger).Status(ctx, nil)
			if err != nil {
				return err
			}
			if !hasPublishedMachineAddress(conn.APIHostPorts(), status.Machines["0"].IPAddresses) {
				return fmt.Errorf("waiting for controller machine address to be published as an API endpoint")
			}
			return nil
		},
		IsFatalError: func(err error) bool { return errors.Is(err, errors.NotProvisioned) },
	})
}

// APIHostPorts includes the loopback address dialled by the bootstrap client,
// even when login returned no advertised servers. Only the container's own
// interface is usable by the agents running inside its network namespace.
func hasPublishedMachineAddress(servers []network.MachineHostPorts, machineIPs []string) bool {
	for _, endpoints := range servers {
		for _, endpoint := range endpoints {
			ip := endpoint.IP()
			if ip.IsGlobalUnicast() && slices.Contains(machineIPs, ip.String()) {
				return true
			}
		}
	}
	return false
}

func writeSeed(dir string, cfg *instancecfg.InstanceConfig) error {
	config, err := cfg.AgentConfig(names.NewMachineTag("0"), version.Current)
	if err != nil {
		return err
	}
	agentData, err := config.(agent.ConfigRenderer).Render()
	if err != nil {
		return err
	}
	bootstrapData, err := cfg.Bootstrap.StateInitializationParams.Marshal()
	if err != nil {
		return err
	}
	tool := *cfg.ToolsList()[0]
	tool.URL = "file:///opt/tools.tar.gz"
	toolsData, err := json.Marshal(tool)
	if err != nil {
		return err
	}
	for name, data := range map[string][]byte{"agent.conf": agentData, "bootstrap-params": bootstrapData, "downloaded-tools.txt": toolsData} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			return err
		}
	}
	return nil
}

func (e *localEnviron) DestroyController(ctx context.Context, id string) error {
	if !uuid.IsValidUUIDString(id) {
		return fmt.Errorf("invalid controller UUID %q", id)
	}
	ids, err := podman(ctx, "ps", "-aq", "--no-trunc", "--filter", "label="+fakeControllerLabel+"="+id)
	if err != nil {
		return err
	}
	for _, cid := range strings.Fields(ids) {
		if _, err := podman(ctx, "rm", "-f", "--ignore", cid); err != nil {
			return err
		}
	}
	return e.environ.DestroyController(ctx, id)
}

func podman(ctx context.Context, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "podman", args...)
	out, err := cmd.Output()
	if err != nil {
		if exit, ok := err.(*exec.ExitError); ok {
			return "", fmt.Errorf("podman %s: %w: %s", args[0], err, strings.TrimSpace(string(exit.Stderr)))
		}
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}
