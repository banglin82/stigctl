// Copyright (c) 2026 Bryce Anglin
// SPDX-License-Identifier: MIT

package main

import (
	"context"
	"os"

	"charm.land/fang/v2"
	"github.com/banglin82/stigctl/internal/cli"
)

func main() {
	if err := fang.Execute(context.Background(), cli.NewRootCommand()); err != nil {
		os.Exit(1)
	}
}
