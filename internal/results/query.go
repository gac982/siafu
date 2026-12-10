// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Siafu contributors

package results

import "strings"

// Query filters stored runs. Empty fields do not filter and a non-positive
// Limit keeps every match.
type Query struct {
	Mode    string
	Verdict string
	Text    string
	Limit   int
}

// Filter returns the entries matching the query, preserving their order.
func Filter(entries []IndexEntry, query Query) []IndexEntry {
	filtered := make([]IndexEntry, 0, len(entries))
	for _, entry := range entries {
		if query.Mode != "" && !strings.EqualFold(entry.Mode, query.Mode) {
			continue
		}
		if query.Verdict != "" && !strings.EqualFold(entry.Verdict, query.Verdict) {
			continue
		}
		if query.Text != "" && !containsFold(entry.Name+" "+entry.Tag+" "+entry.RunID, query.Text) {
			continue
		}
		filtered = append(filtered, entry)
	}
	if query.Limit > 0 && len(filtered) > query.Limit {
		filtered = filtered[:query.Limit]
	}
	return filtered
}

func containsFold(haystack, needle string) bool {
	return strings.Contains(strings.ToLower(haystack), strings.ToLower(needle))
}
