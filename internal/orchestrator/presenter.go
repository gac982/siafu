// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Siafu contributors

package orchestrator

import (
	"context"
	"fmt"
	"io"
	"sync/atomic"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/gac982/siafu/internal/engine"
	"github.com/gac982/siafu/internal/report"
	"github.com/gac982/siafu/internal/tui"
)

// Presenter receives frames and the final report. Finish returns the process
// exit code and may wait for the user to acknowledge the report.
type Presenter interface {
	OnFrame(frame tui.Frame)
	OnReport(rep report.Report)
	Finish(ctx context.Context, rep report.Report) int
	Done() <-chan error
	Quit()
	Wait()
}

type plainPresenter struct {
	stdout      io.Writer
	lastElapsed time.Duration
}

func newPlainPresenter(stdout io.Writer) *plainPresenter {
	return &plainPresenter{stdout: stdout}
}

func (p *plainPresenter) OnFrame(frame tui.Frame) {
	if frame.Elapsed-p.lastElapsed < 5*time.Second {
		return
	}
	p.lastElapsed = frame.Elapsed
	if frame.Mode == "open" {
		fmt.Fprintf(p.stdout, "[siafu] %s/%s · etapa %d/%d · target %.0f/s · achieved %.0f/s · in-flight %d · descartes %d · p95 %s · errores %.2f%%\n",
			shortDuration(frame.Elapsed), shortDuration(frame.Planned),
			frame.Stage, frame.Stages,
			frame.TargetRate, frame.AchievedRate,
			frame.InFlight, frame.Dropped,
			shortDuration(frame.Metrics.Latency.P95), frame.Metrics.ErrorRate*100)
		return
	}
	fmt.Fprintf(p.stdout, "[siafu] %s/%s · etapa %d/%d · VUs %d/%d · RPS %.1f · p95 %s · errores %.2f%%\n",
		shortDuration(frame.Elapsed), shortDuration(frame.Planned),
		frame.Stage, frame.Stages,
		frame.VUsActive, frame.VUsTarget,
		frame.Metrics.RPSRecent, shortDuration(frame.Metrics.Latency.P95), frame.Metrics.ErrorRate*100)
}

func (p *plainPresenter) OnReport(rep report.Report) {
	_ = report.WriteText(p.stdout, rep)
}

func (p *plainPresenter) Finish(_ context.Context, rep report.Report) int { return rep.ExitCode() }
func (p *plainPresenter) Done() <-chan error                              { return nil }
func (p *plainPresenter) Quit()                                           {}
func (p *plainPresenter) Wait()                                           {}

type tuiProgram interface {
	Send(tea.Msg)
	Quit()
	Run() (tea.Model, error)
}

var newTUIProgram = func(model tea.Model, opts ...tea.ProgramOption) tuiProgram {
	return tea.NewProgram(model, opts...)
}

type tuiPresenter struct {
	program  tuiProgram
	done     chan error
	finished atomic.Bool
	stderr   io.Writer
}

func newTUIPresenter(ctx context.Context, cancel context.CancelFunc, loadEngine *engine.Engine, stderr io.Writer) *tuiPresenter {
	p := &tuiPresenter{stderr: stderr}
	model := tui.New(tui.Actions{
		Stop: loadEngine.Stop,
		Quit: func() {
			if !p.finished.Load() {
				cancel()
			}
		},
	})
	p.program = newTUIProgram(model, tea.WithContext(ctx))
	p.done = make(chan error, 1)
	go func() {
		_, err := p.program.Run()
		p.done <- err
	}()
	return p
}

func (p *tuiPresenter) OnFrame(frame tui.Frame) {
	p.program.Send(tui.FrameMsg{Frame: frame})
}

func (p *tuiPresenter) OnReport(rep report.Report) {
	p.finished.Store(true)
	p.program.Send(tui.ReportMsg{Report: rep})
}

func (p *tuiPresenter) Finish(ctx context.Context, rep report.Report) int {
	select {
	case err := <-p.done:
		if err != nil {
			fmt.Fprintln(p.stderr, err)
			return 3
		}
		return rep.ExitCode()
	case <-ctx.Done():
		p.program.Quit()
		<-p.done
		return abortCode(rep)
	}
}

func (p *tuiPresenter) Done() <-chan error { return p.done }
func (p *tuiPresenter) Quit()              { p.program.Quit() }
func (p *tuiPresenter) Wait()              { <-p.done }
