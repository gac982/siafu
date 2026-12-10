// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Siafu contributors

package results

import (
	"reflect"
	"testing"
)

func filterEntries() []IndexEntry {
	return []IndexEntry{
		{RunID: "id1", Name: "smoke api", Tag: "nightly", Mode: "closed", Verdict: "PASS"},
		{RunID: "id2", Name: "API load", Tag: "release", Mode: "open", Verdict: "FAIL"},
		{RunID: "id3", Name: "otra", Mode: "open", Verdict: "ABORTED"},
	}
}

func runIDs(entries []IndexEntry) []string {
	ids := make([]string, len(entries))
	for i, entry := range entries {
		ids[i] = entry.RunID
	}
	return ids
}

func TestFilterRuns(t *testing.T) {
	tests := []struct {
		name  string
		query Query
		want  []string
	}{
		{"mode case-insensitive", Query{Mode: "OPEN"}, []string{"id2", "id3"}},
		{"verdict", Query{Verdict: "fail"}, []string{"id2"}},
		{"text matches name", Query{Text: "API"}, []string{"id1", "id2"}},
		{"text matches tag", Query{Text: "nightly"}, []string{"id1"}},
		{"text matches id", Query{Text: "id3"}, []string{"id3"}},
		{"limit", Query{Limit: 1}, []string{"id1"}},
		{"no match", Query{Text: "zzz"}, []string{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Filter(filterEntries(), tt.query)
			if ids := runIDs(got); !reflect.DeepEqual(ids, tt.want) {
				t.Errorf("Filter() = %v; want %v", ids, tt.want)
			}
		})
	}
}

func TestFilterRunsKeepsAllWithoutQuery(t *testing.T) {
	all := filterEntries()
	got := Filter(all, Query{})
	if !reflect.DeepEqual(got, all) {
		t.Errorf("Filter() = %+v; want all entries", got)
	}
}
