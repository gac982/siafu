// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Siafu contributors

package httpx

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/gac982/siafu/internal/config"
)

type partialErrorReader struct {
	data string
	err  error
	read bool
}

func (r *partialErrorReader) Read(p []byte) (int, error) {
	if r.read {
		return 0, r.err
	}
	r.read = true
	return copy(p, r.data), r.err
}

func TestReadAnalyzedBodyCountsBytesOnAcquireError(t *testing.T) {
	budget := NewAnalysisBudget(1)
	if err := budget.Acquire(context.Background(), 1<<20); err != nil {
		t.Fatal(err)
	}
	defer budget.Release(1 << 20)

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()

	_, bytesRead, kind, err, _, _ := readAnalyzedBody(ctx, strings.NewReader("hello"), budget, "")
	if err == nil || kind == "" {
		t.Fatal("readAnalyzedBody() did not report the budget error")
	}
	if bytesRead != 5 {
		t.Fatalf("bytesRead = %d; want 5", bytesRead)
	}
}

func TestReadAnalyzedBodyCountsBytesOnReadError(t *testing.T) {
	budget := NewAnalysisBudget(1)
	if err := budget.Acquire(context.Background(), 1<<20); err != nil {
		t.Fatal(err)
	}
	defer budget.Release(1 << 20)

	body := &partialErrorReader{data: "abc", err: errors.New("boom")}
	_, bytesRead, _, err, _, _ := readAnalyzedBody(context.Background(), body, budget, config.AnalysisSkip)
	if err == nil {
		t.Fatal("readAnalyzedBody() did not return the read error")
	}
	if bytesRead != 3 {
		t.Fatalf("bytesRead = %d; want 3", bytesRead)
	}
}

func TestReadAnalyzedBodyReportsDrainBodyTooLarge(t *testing.T) {
	budget := NewAnalysisBudget(1)
	if err := budget.Acquire(context.Background(), 1<<20); err != nil {
		t.Fatal(err)
	}
	defer budget.Release(1 << 20)

	body := strings.NewReader(strings.Repeat("x", (10<<20)+1024))
	_, bytesRead, kind, err, _, _ := readAnalyzedBody(context.Background(), body, budget, config.AnalysisSkip)
	if kind != ErrBodyTooLarge {
		t.Fatalf("ErrKind = %q; want %q", kind, ErrBodyTooLarge)
	}
	if err != nil {
		t.Fatalf("err = %v; want nil", err)
	}
	if bytesRead <= 10<<20 {
		t.Fatalf("bytesRead = %d; want more than the discard limit", bytesRead)
	}
}

func TestIsTransportError(t *testing.T) {
	for _, kind := range []ErrorKind{ErrDNS, ErrDial, ErrTLS, ErrTimeout, ErrRead, ErrRedirect, ErrProtocol, ErrWebSocketDial, ErrWebSocketProtocol} {
		if !IsTransportError(kind) {
			t.Errorf("IsTransportError(%q) = false", kind)
		}
	}
	for _, kind := range []ErrorKind{"", ErrTemplate, ErrExtract, ErrBodyTooLarge, ErrAnalysisBudget} {
		if IsTransportError(kind) {
			t.Errorf("IsTransportError(%q) = true", kind)
		}
	}
}
