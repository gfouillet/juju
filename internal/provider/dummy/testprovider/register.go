// Copyright 2026 Canonical Ltd.
// Licensed under the AGPLv3, see LICENCE file for details.

// Package testprovider registers the dummy cloud for test fixtures.
package testprovider

import "github.com/juju/juju/internal/provider/dummy"

func init() {
	dummy.Register()
}
