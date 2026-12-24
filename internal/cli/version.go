// Copyright (c) 2026 Bryce Anglin
// SPDX-License-Identifier: MIT

package cli

import (
	"fmt"

	"github.com/banglin82/stigctl/internal/version"
	"github.com/spf13/cobra"
)

func newVersionCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print stigctl version information",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Fprintln(cmd.OutOrStdout(), "stigctl "+version.String())
		},
	}
}
