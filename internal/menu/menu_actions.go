// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Siafu contributors

package menu

import (
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/gac982/siafu/internal/admission"
	"github.com/gac982/siafu/internal/config"
	"github.com/gac982/siafu/internal/humanfmt"
	"github.com/gac982/siafu/internal/report"
	"github.com/gac982/siafu/internal/results"
	"github.com/gac982/siafu/internal/safetext"
)

type historyFilters struct {
	mode    string
	verdict string
	query   string
}

func buildRunArgs(path, resultsDir, seed, tag string, noSave, noTUI, debug bool) []string {
	args := []string{path, "--results-dir", resultsDir}
	if tag != "" {
		args = append(args, "--tag", tag)
	}
	if seed != "" {
		args = append(args, "--seed", seed)
	}
	if noSave {
		args = append(args, "--no-save")
	}
	if noTUI {
		args = append(args, "--no-tui")
	}
	if debug {
		args = append(args, "--debug")
	}
	return args
}

func configCandidates() []string {
	patterns := []string{"*.yaml", "*.yml", "examples/*.yaml", "examples/*.yml"}
	seen := make(map[string]bool)
	var candidates []string
	for _, pattern := range patterns {
		matches, err := filepath.Glob(pattern)
		if err != nil {
			continue
		}
		for _, match := range matches {
			if strings.HasPrefix(match, "-") {
				match = "./" + match
			}
			if seen[match] {
				continue
			}
			seen[match] = true
			candidates = append(candidates, match)
		}
	}
	sort.Strings(candidates)
	return candidates
}

func verdictLabel(value string) string {
	if value == "" {
		return "—"
	}
	return report.Verdict(value).Label()
}

func modeLabel(value string) string {
	switch strings.ToLower(value) {
	case "closed":
		return "cerrado"
	case "open":
		return "abierto"
	case "":
		return "—"
	default:
		return value
	}
}

func openInBrowser(url string) error {
	var lastErr error
	for _, command := range []string{"xdg-open", "open"} {
		cmd := exec.Command(command, url)
		if err := cmd.Start(); err == nil {
			_ = cmd.Process.Release()
			return nil
		} else {
			lastErr = err
		}
	}
	if lastErr == nil {
		lastErr = errors.New("no se encontró un comando para abrir el navegador")
	}
	return lastErr
}

func (d *menuDeps) warn(msg string) { d.warning = "aviso: " + msg }

func (d *menuDeps) attachWarnings(store *results.Store) {
	store.Warn = d.warn
}

func openRunsStore(deps *menuDeps, dir string) (*results.Store, error) {
	store, err := results.OpenStore(dir)
	if err != nil {
		return nil, err
	}
	deps.attachWarnings(store)
	return store, nil
}

func validateFile(path string) (*config.Config, error) {
	cfg, err := config.Load(path)
	if err != nil {
		return nil, err
	}
	if err := admission.Check(cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}

// runDetailText returns the stored summary or a compact fallback built from
// the run record when the summary is missing.
func runDetailText(store *results.Store, id string) string {
	if summary, err := store.Summary(id); err == nil {
		return summary
	}
	record, err := store.Load(id)
	if err != nil {
		return err.Error()
	}
	return fmt.Sprintf("%s · %s\nVeredicto: %s · modo %s\np95 %.1fms · RPS %.1f · peticiones %d · errores %.2f%%\n",
		safetext.Line(record.Name), record.RunID, record.Verdict, record.Mode,
		record.Global.P95MS, record.Global.RPSAvg, record.Global.Requests, record.Global.ErrorRate*100)
}

func comparisonText(cmp results.Comparison) string {
	var b strings.Builder
	fmt.Fprintf(&b, "A: %s · %s (%s)\n", cmp.A.RunID, safetext.Line(cmp.A.Name), cmp.A.Verdict)
	fmt.Fprintf(&b, "B: %s · %s (%s)\n\n", cmp.B.RunID, safetext.Line(cmp.B.Name), cmp.B.Verdict)
	fmt.Fprintf(&b, "%-12s %-12s %-12s %s\n", "MÉTRICA", "A", "B", "DELTA")
	fmt.Fprintf(&b, "%-12s %-12s %-12s %s\n", "p95", humanfmt.Millis(cmp.A.P95MS), humanfmt.Millis(cmp.B.P95MS), humanfmt.SignedMillis(cmp.Delta.P95MS))
	fmt.Fprintf(&b, "%-12s %-12.1f %-12.1f %s\n", "RPS", cmp.A.RPSAvg, cmp.B.RPSAvg, humanfmt.SignedFloat(cmp.Delta.RPSAvg))
	fmt.Fprintf(&b, "%-12s %-12s %-12s %s\n", "error rate", humanfmt.Percent(cmp.A.ErrorRate), humanfmt.Percent(cmp.B.ErrorRate), humanfmt.SignedPercent(cmp.Delta.ErrorRate))
	fmt.Fprintf(&b, "%-12s %-12d %-12d %+d\n", "requests", cmp.A.Requests, cmp.B.Requests, cmp.Delta.Requests)
	return b.String()
}
