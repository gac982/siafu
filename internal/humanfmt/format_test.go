// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Siafu contributors

package humanfmt

import "testing"

func TestBytes(t *testing.T) {
	tests := map[uint64]string{
		0:       "0 B",
		1023:    "1023 B",
		1024:    "1.0 KB",
		1536:    "1.5 KB",
		1048576: "1.0 MB",
	}
	for value, want := range tests {
		if got := Bytes(value); got != want {
			t.Errorf("Bytes(%d) = %q; want %q", value, got, want)
		}
	}
}

func TestRate(t *testing.T) {
	if got := Rate(1500); got != "1.5 KB/s" {
		t.Errorf("Rate(1500) = %q; want 1.5 KB/s", got)
	}
	if got := Rate(0); got != "0 B/s" {
		t.Errorf("Rate(0) = %q; want 0 B/s", got)
	}
}

func TestMillis(t *testing.T) {
	tests := map[float64]string{
		999:   "999.0ms",
		1500:  "1.50s",
		-1500: "-1.50s",
		0:     "0.0ms",
	}
	for value, want := range tests {
		if got := Millis(value); got != want {
			t.Errorf("Millis(%v) = %q; want %q", value, got, want)
		}
	}
}

func TestPercent(t *testing.T) {
	if got := Percent(0.0123); got != "1.23%" {
		t.Errorf("Percent(0.0123) = %q; want 1.23%%", got)
	}
}

func TestSigned(t *testing.T) {
	if got := SignedMillis(50); got != "+50.0ms" {
		t.Errorf("SignedMillis(50) = %q", got)
	}
	if got := SignedMillis(-50); got != "-50.0ms" {
		t.Errorf("SignedMillis(-50) = %q", got)
	}
	if got := SignedFloat(2); got != "+2.0" {
		t.Errorf("SignedFloat(2) = %q", got)
	}
	if got := SignedFloat(-2); got != "-2.0" {
		t.Errorf("SignedFloat(-2) = %q", got)
	}
	if got := SignedPercent(0.01); got != "+1.00pp" {
		t.Errorf("SignedPercent(0.01) = %q", got)
	}
	if got := SignedPercent(-0.01); got != "-1.00pp" {
		t.Errorf("SignedPercent(-0.01) = %q", got)
	}
}
