//go:build linux

// Copyright 2026 Canonical Ltd.
// Licensed under the AGPLv3, see LICENCE file for details.

package fakeprovider_test

import (
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/juju/tc"

	"github.com/juju/juju/api/jujuclient"
	"github.com/juju/juju/juju/osenv"
	jujutesting "github.com/juju/juju/juju/testing"
)

var runPrototype = flag.Bool("fake-prototype", false, "run the prototype fixture with an external Juju CLI")

type prototypeSuite struct {
	jujutesting.ApiServerSuite
	shell string
	path  string
}

func TestPrototype(t *testing.T) {
	if !*runPrototype {
		t.Skip("requires an external Juju CLI")
	}
	// Keep the fixture databases, logs and client store on tmpfs.
	t.Setenv("TMPDIR", "/dev/shm")
	shell, err := exec.LookPath("bash")
	if err != nil {
		t.Fatal(err)
	}
	// The fixture isolates PATH before the test starts.
	s := &prototypeSuite{shell: shell, path: os.Getenv("PATH")}
	s.LoopbackOnly = true
	tc.Run(t, s)
}

// TestModelConstraints runs the existing shell assertion against a seeded model.
func (s *prototypeSuite) TestModelConstraints(c *tc.C) {
	dataDir := registerClient(c, &s.ApiServerSuite, "fake")
	testsDir, err := filepath.Abs("../..")
	c.Assert(err, tc.ErrorIsNil)
	cmd := exec.CommandContext(c.Context(), s.shell, "-ec", `
		set -o pipefail
		source includes/colors.sh
		source includes/check.sh
		source suites/cli/model_constraints.sh
		run_model_constraints
	`)
	cmd.Dir = testsDir
	cmd.Env = append(os.Environ(),
		"PATH="+s.path, "HOME="+c.MkDir(), "JUJU_DATA="+dataDir,
		"JUJU_MODEL=", "JUJU_CONTROLLER=",
	)
	out, err := cmd.CombinedOutput()
	c.Assert(err, tc.ErrorIsNil, tc.Commentf("%s", out))
}

func registerClient(c *tc.C, s *jujutesting.ApiServerSuite, name string) string {
	dataDir := c.MkDir()
	previous := osenv.SetJujuXDGDataHome(dataDir)
	c.Cleanup(func() { osenv.SetJujuXDGDataHome(previous) })
	info := s.ControllerModelApiInfo()
	store := jujuclient.NewFileClientStore()
	err := store.AddController(name, jujuclient.ControllerDetails{
		ControllerUUID: s.ControllerUUID,
		CACert:         info.CACert,
		APIEndpoints:   info.Addrs,
		Cloud:          "dummy",
		CloudType:      "dummy",
		CloudRegion:    "dummy-region",
	})
	c.Assert(err, tc.ErrorIsNil)
	err = store.UpdateAccount(name, jujuclient.AccountDetails{
		User: "admin", Password: jujutesting.AdminSecret,
	})
	c.Assert(err, tc.ErrorIsNil)
	err = store.UpdateModel(name, "prod/controller", jujuclient.ModelDetails{
		ModelUUID: s.ControllerModelUUID(), ModelType: "iaas",
	})
	c.Assert(err, tc.ErrorIsNil)
	err = store.SetCurrentController(name)
	c.Assert(err, tc.ErrorIsNil)
	err = store.SetCurrentModel(name, "prod/controller")
	c.Assert(err, tc.ErrorIsNil)

	return dataDir
}
