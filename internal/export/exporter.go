// Copyright (c) 2026 Bryce Anglin
// SPDX-License-Identifier: MIT

package export

import (
	"context"
	"io"

	"github.com/banglin82/stigctl/internal/results"
	"github.com/banglin82/stigctl/internal/xccdf"
)

type Target struct {
	Hostname   string
	IPAddress  string
	MACAddress string
	FQDN       string
	Comments   string
	Role       string
}

type Request struct {
	Baseline  string
	Benchmark xccdf.Benchmark
	Target    Target
	Results   []results.Result
}

type Exporter interface {
	Export(context.Context, io.Writer, Request) error
}
