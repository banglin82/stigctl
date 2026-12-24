// Copyright (c) 2026 Bryce Anglin
// SPDX-License-Identifier: MIT

package validation

import (
	"context"

	"github.com/banglin82/stigctl/internal/results"
)

type Request struct {
	Baseline string
	Profile  string
	GossFile string
	Vars     []string
	Package  string
}

type Validator interface {
	Validate(context.Context, Request) ([]results.Result, error)
}
