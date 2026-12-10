// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Siafu contributors

// Package menu implements the interactive Bubble Tea interface.
package menu

import "io"

// Run starts the interactive menu and returns the process exit code.
func Run(in io.Reader, out, errOut io.Writer) int {
	return runMenuUI(in, out, errOut)
}
