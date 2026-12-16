//go:build linux && !minimal

// Copyright 2026 Canonical Ltd.
// Licensed under the AGPLv3, see LICENCE file for details.

package all

import "github.com/juju/juju/internal/provider/dummy"

func init() {
	dummy.RegisterFake()
}
