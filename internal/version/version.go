// Copyright (c) 2026 Bryce Anglin
// SPDX-License-Identifier: MIT

package version

import "fmt"

var (
	Version = "dev"
	Commit  = "none"
	Date    = "unknown"
)

func String() string {
	return fmt.Sprintf("%s (commit %s, built %s)", Version, Commit, Date)
}
