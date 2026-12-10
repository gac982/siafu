// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Siafu contributors

package results

// Comparison is the diff between two stored runs.
type Comparison struct {
	A     IndexEntry      `json:"a"`
	B     IndexEntry      `json:"b"`
	Delta ComparisonDelta `json:"delta"`
}

// ComparisonDelta holds the B-minus-A differences shown by the CLI and web.
type ComparisonDelta struct {
	P95MS          float64 `json:"p95_ms"`
	RPSAvg         float64 `json:"rps_avg"`
	ErrorRate      float64 `json:"error_rate"`
	Requests       int64   `json:"requests"`
	VerdictChanged bool    `json:"verdict_changed"`
}

// Compare diffs the index entries of two runs.
func Compare(first, second RunRecord) Comparison {
	a := first.IndexEntry()
	b := second.IndexEntry()
	return Comparison{
		A: a,
		B: b,
		Delta: ComparisonDelta{
			P95MS:          b.P95MS - a.P95MS,
			RPSAvg:         b.RPSAvg - a.RPSAvg,
			ErrorRate:      b.ErrorRate - a.ErrorRate,
			Requests:       b.Requests - a.Requests,
			VerdictChanged: a.Verdict != b.Verdict,
		},
	}
}
