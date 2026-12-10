// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Siafu contributors

package orchestrator

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gac982/siafu/internal/config"
	"github.com/gac982/siafu/internal/engine"
	"github.com/gac982/siafu/internal/logbuf"
	"github.com/gac982/siafu/internal/metrics"
	"github.com/gac982/siafu/internal/report"
	"github.com/gac982/siafu/internal/sysmetrics"
	"github.com/gac982/siafu/internal/tui"
)

type fakePresenter struct {
	frames   int
	reports  []report.Report
	done     chan error
	quit     bool
	waited   bool
	finished int
}

func (f *fakePresenter) OnFrame(tui.Frame) { f.frames++ }
func (f *fakePresenter) OnReport(rep report.Report) {
	f.reports = append(f.reports, rep)
}
func (f *fakePresenter) Finish(_ context.Context, rep report.Report) int {
	f.finished++
	return rep.ExitCode()
}
func (f *fakePresenter) Done() <-chan error { return f.done }
func (f *fakePresenter) Quit()              { f.quit = true }
func (f *fakePresenter) Wait()              { f.waited = true }

func presenterRun(t *testing.T) (*engine.Engine, *engine.Run, <-chan metrics.Snapshot, chan<- metrics.Snapshot, chan<- engine.Result) {
	t.Helper()
	snapshots := make(chan metrics.Snapshot, 1)
	done := make(chan engine.Result, 1)
	run := &engine.Run{Snapshots: snapshots, Done: done}
	return &engine.Engine{}, run, snapshots, snapshots, done
}

func TestRunWithPresenterFramesAndReport(t *testing.T) {
	cfg := orchConfig("http://127.0.0.1:1", configEmptyThresholds(), nil)
	eng, run, _, snapshots, done := presenterRun(t)
	presenter := &fakePresenter{done: nil}
	var stderr bytes.Buffer
	opts := Options{Stdout: io.Discard, Stderr: &stderr, Now: time.Now}

	snapshots <- metrics.Snapshot{Total: 2, RPSRecent: 1.5, Elapsed: time.Second}
	go func() {
		time.Sleep(300 * time.Millisecond)
		done <- engine.Result{Snapshot: metrics.Snapshot{Elapsed: 2 * time.Second}}
	}()

	rep, code := runWithPresenter(context.Background(), cfg, eng, run, nil, &sysmetrics.Accumulator{}, logbuf.New(10), &atomic.Bool{}, NewRecorder(), presenter, opts)
	if code != rep.ExitCode() || presenter.finished != 1 {
		t.Fatalf("code/finished = %d/%d", code, presenter.finished)
	}
	if presenter.frames == 0 {
		t.Error("no frame was presented")
	}
	if len(presenter.reports) != 1 {
		t.Errorf("reports = %d; want 1", len(presenter.reports))
	}
	if stderr.Len() != 0 {
		t.Errorf("stderr = %q", stderr.String())
	}
}

func TestRunWithPresenterContextAbort(t *testing.T) {
	cfg := orchConfig("http://127.0.0.1:1", configEmptyThresholds(), nil)
	eng, run, _, _, done := presenterRun(t)
	presenter := &fakePresenter{}
	ctx, cancel := context.WithCancel(context.Background())

	go func() {
		time.Sleep(50 * time.Millisecond)
		cancel()
		time.Sleep(50 * time.Millisecond)
		done <- engine.Result{Snapshot: metrics.Snapshot{Elapsed: time.Second}, Aborted: true}
	}()

	rep, code := runWithPresenter(ctx, cfg, eng, run, nil, &sysmetrics.Accumulator{}, logbuf.New(10), &atomic.Bool{}, NewRecorder(), presenter, Options{Stderr: io.Discard})
	if code != 130 || !rep.Aborted || !presenter.quit || !presenter.waited {
		t.Fatalf("code/aborted/quit/waited = %d/%v/%v/%v", code, rep.Aborted, presenter.quit, presenter.waited)
	}
	if len(presenter.reports) != 1 {
		t.Errorf("reports = %d; want 1", len(presenter.reports))
	}
}

func TestRunWithPresenterExternalQuit(t *testing.T) {
	cfg := orchConfig("http://127.0.0.1:1", configEmptyThresholds(), nil)
	eng, run, _, _, done := presenterRun(t)
	doneCh := make(chan error, 1)
	presenter := &fakePresenter{done: doneCh}
	var stderr bytes.Buffer

	go func() {
		time.Sleep(50 * time.Millisecond)
		doneCh <- errors.New("ui failed")
		time.Sleep(50 * time.Millisecond)
		done <- engine.Result{Snapshot: metrics.Snapshot{Elapsed: time.Second}, Aborted: true}
	}()

	rep, code := runWithPresenter(context.Background(), cfg, eng, run, nil, &sysmetrics.Accumulator{}, logbuf.New(10), &atomic.Bool{}, NewRecorder(), presenter, Options{Stderr: &stderr})
	if code != 130 || !rep.Aborted {
		t.Fatalf("code/aborted = %d/%v", code, rep.Aborted)
	}
	if !bytes.Contains(stderr.Bytes(), []byte("ui failed")) {
		t.Errorf("stderr = %q", stderr.String())
	}
}

func TestPlainPresenterFrames(t *testing.T) {
	var out bytes.Buffer
	p := newPlainPresenter(&out)
	p.OnFrame(tui.Frame{Elapsed: time.Second})
	if out.Len() != 0 {
		t.Fatalf("frame before five seconds was printed: %q", out.String())
	}
	p.OnFrame(tui.Frame{
		Elapsed: 5 * time.Second, Planned: time.Minute, Mode: "closed",
		Stage: 1, Stages: 2, VUsActive: 3, VUsTarget: 4,
		Metrics: metrics.Snapshot{RPSRecent: 9.5, Latency: metrics.Percentiles{P95: 10 * time.Millisecond}, ErrorRate: 0.01},
	})
	if !bytes.Contains(out.Bytes(), []byte("VUs 3/4")) {
		t.Errorf("closed frame = %q", out.String())
	}
	out.Reset()
	p.OnFrame(tui.Frame{
		Elapsed: 10 * time.Second, Planned: time.Minute, Mode: "open",
		Stage: 2, Stages: 2, TargetRate: 100, AchievedRate: 90, InFlight: 4, Dropped: 2,
		Metrics: metrics.Snapshot{Latency: metrics.Percentiles{P95: 20 * time.Millisecond}, ErrorRate: 0.02},
	})
	if !bytes.Contains(out.Bytes(), []byte("target 100/s")) || !bytes.Contains(out.Bytes(), []byte("descartes 2")) {
		t.Errorf("open frame = %q", out.String())
	}
}

func TestTUIPresenterLifecycle(t *testing.T) {
	program := &fakeTUIProgram{quit: make(chan struct{})}
	p := &tuiPresenter{program: program, done: make(chan error, 1), stderr: io.Discard}
	p.OnFrame(tui.Frame{})
	p.OnReport(report.Report{Verdict: report.VerdictPass})
	if len(program.sends) != 2 {
		t.Fatalf("sent messages = %d; want 2", len(program.sends))
	}
	p.done <- nil
	if code := p.Finish(context.Background(), report.Report{Verdict: report.VerdictPass}); code != 0 {
		t.Errorf("Finish code = %d; want 0", code)
	}
	p.Quit()
	select {
	case <-program.quit:
	default:
		t.Error("program was not quit")
	}
	p.done <- nil
	p.Wait()
}

func TestTUIPresenterFinishError(t *testing.T) {
	p := &tuiPresenter{program: &fakeTUIProgram{quit: make(chan struct{})}, done: make(chan error, 1)}
	var stderr bytes.Buffer
	p.stderr = &stderr
	p.done <- errors.New("boom")
	if code := p.Finish(context.Background(), report.Report{Verdict: report.VerdictPass}); code != 3 {
		t.Errorf("Finish code = %d; want 3", code)
	}
	if !bytes.Contains(stderr.Bytes(), []byte("boom")) {
		t.Errorf("stderr = %q", stderr.String())
	}
}

func TestShortDuration(t *testing.T) {
	if got := shortDuration(0); got != "0s" {
		t.Errorf("shortDuration(0) = %q", got)
	}
	if got := shortDuration(500 * time.Millisecond); got != "500ms" {
		t.Errorf("shortDuration(500ms) = %q", got)
	}
	if got := shortDuration(90 * time.Second); got != "01:30" {
		t.Errorf("shortDuration(90s) = %q", got)
	}
}

func TestOpenLoopSummary(t *testing.T) {
	if got := openLoopSummary(nil); got != nil {
		t.Errorf("openLoopSummary(nil) = %+v", got)
	}
	got := openLoopSummary(&engine.OpenLoopResult{
		TargetRate: 100, AchievedRate: 90, AchievedRPS: 80, Dropped: 2, PeakInFlight: 5,
		Stages: []engine.OpenLoopStage{{Index: 1, Duration: time.Second, TargetRate: 100, Requests: 10, Failed: 1, Dropped: 2, Iterations: 3}},
	})
	if got == nil || got.TargetRate != 100 || len(got.Stages) != 1 || got.Stages[0].Iterations != 3 {
		t.Errorf("openLoopSummary = %+v", got)
	}
}

func TestSaveRunIfNeededErrors(t *testing.T) {
	var stderr bytes.Buffer
	rep := report.Report{StartedAt: time.Now()}
	file := t.TempDir() + "/not-a-dir"
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	saveRunIfNeeded(Options{ResultsDir: file, Stderr: &stderr}, rep, NewRecorder(), 0)
	if !bytes.Contains(stderr.Bytes(), []byte("no se pudieron guardar")) {
		t.Errorf("stderr = %q", stderr.String())
	}

	stderr.Reset()
	saveRunIfNeeded(Options{NoSave: true, Stderr: &stderr}, rep, NewRecorder(), 0)
	if stderr.Len() != 0 {
		t.Errorf("NoSave wrote to stderr: %q", stderr.String())
	}
}

func TestConfigHash(t *testing.T) {
	if got := configHash(""); got != "" {
		t.Errorf("configHash(empty) = %q", got)
	}
	if got := configHash(t.TempDir() + "/missing.yaml"); got != "" {
		t.Errorf("configHash(missing) = %q", got)
	}
	path := t.TempDir() + "/cfg.yaml"
	if err := os.WriteFile(path, []byte("version: 1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := configHash(path); len(got) != len("sha256:")+64 {
		t.Errorf("configHash = %q", got)
	}
}

func configEmptyThresholds() config.Thresholds { return config.Thresholds{} }
