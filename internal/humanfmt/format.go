// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Siafu contributors

// Package humanfmt renders numbers for reports and the UI.
package humanfmt

import (
	"fmt"
	"math"
)

// Bytes renders a byte count with binary units.
func Bytes(value uint64) string {
	const unit = 1024
	if value < unit {
		return fmt.Sprintf("%d B", value)
	}
	div, exp := uint64(unit), 0
	for n := value / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	if exp >= len("KMGTPE") {
		exp = len("KMGTPE") - 1
	}
	return fmt.Sprintf("%.1f %cB", float64(value)/float64(div), "KMGTPE"[exp])
}

// Rate renders a per-second throughput.
func Rate(value float64) string {
	return Bytes(uint64(value)) + "/s"
}

// Millis renders a duration expressed in milliseconds.
func Millis(ms float64) string {
	if math.Abs(ms) >= 1000 {
		return fmt.Sprintf("%.2fs", ms/1000)
	}
	return fmt.Sprintf("%.1fms", ms)
}

// Percent renders a 0..1 ratio as a percentage.
func Percent(rate float64) string {
	return fmt.Sprintf("%.2f%%", rate*100)
}

// SignedMillis renders a millisecond delta with an explicit plus sign.
func SignedMillis(ms float64) string {
	if ms >= 0 {
		return "+" + Millis(ms)
	}
	return Millis(ms)
}

// SignedFloat renders a float delta with an explicit plus sign.
func SignedFloat(value float64) string {
	if value >= 0 {
		return fmt.Sprintf("+%.1f", value)
	}
	return fmt.Sprintf("%.1f", value)
}

// SignedPercent renders a ratio delta in percentage points.
func SignedPercent(rate float64) string {
	if rate >= 0 {
		return fmt.Sprintf("+%.2fpp", rate*100)
	}
	return fmt.Sprintf("%.2fpp", rate*100)
}
