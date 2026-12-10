// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Siafu contributors

package results

import "testing"

func TestCompareRuns(t *testing.T) {
	first := RunRecord{
		SchemaVersion: SchemaVersion,
		RunID:         "a",
		Name:          "alpha",
		Mode:          "closed",
		Verdict:       "PASS",
		Global: Global{
			P95MS: 100, RPSAvg: 10, ErrorRate: 0.01, Requests: 100,
		},
	}
	second := RunRecord{
		SchemaVersion: SchemaVersion,
		RunID:         "b",
		Name:          "beta",
		Mode:          "open",
		Verdict:       "FAIL",
		Global: Global{
			P95MS: 150, RPSAvg: 8, ErrorRate: 0.02, Requests: 120,
		},
	}

	cmp := Compare(first, second)
	if cmp.A.RunID != "a" || cmp.B.RunID != "b" {
		t.Fatalf("Compare() = %+v", cmp)
	}
	want := ComparisonDelta{P95MS: 50, RPSAvg: -2, ErrorRate: 0.01, Requests: 20, VerdictChanged: true}
	if cmp.Delta != want {
		t.Errorf("Delta = %+v; want %+v", cmp.Delta, want)
	}
}
