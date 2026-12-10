// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Siafu contributors

package tui

import (
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestTruncatePreservesANSI(t *testing.T) {
	styled := "\x1b[31mhola mundo\x1b[0m"
	got := truncate(styled, 6)
	want := ansi.Truncate(styled, 6, "…")
	if got != want {
		t.Fatalf("truncate() = %q; want %q", got, want)
	}
	if width := lipgloss.Width(got); width > 6 {
		t.Fatalf("visual width = %d; want <= 6", width)
	}
}
