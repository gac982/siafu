// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Siafu contributors

package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/gac982/siafu/internal/results"
)

func TestPrintRunsListSanitizesName(t *testing.T) {
	var out bytes.Buffer
	printRunsList(&out, []results.IndexEntry{{
		RunID: "20260101-000000-evil", Name: "\x1b]0;evil\x07demo",
		Mode: "closed", Verdict: "PASS",
	}})
	if strings.ContainsRune(out.String(), 0x1b) || strings.ContainsRune(out.String(), 0x07) {
		t.Errorf("lista con controles: %q", out.String())
	}
}

func TestRunRunsShowSanitizesSummary(t *testing.T) {
	dir := t.TempDir()
	store, err := results.NewStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	rec, err := store.Save(results.RunRecord{Name: "evil", Mode: "closed", Verdict: "PASS"},
		[]results.SeriesPoint{{TMS: 1000, RPS: 1}}, "resumen \x1b]0;evil\x07\n")
	if err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := runRunsShow([]string{rec.RunID, "--results-dir", dir}, &out, &errOut); code != 0 {
		t.Fatalf("code = %d (%s)", code, errOut.String())
	}
	if strings.ContainsRune(out.String(), 0x1b) || strings.ContainsRune(out.String(), 0x07) {
		t.Errorf("summary con controles: %q", out.String())
	}
}
