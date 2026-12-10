// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Siafu contributors

package httpx

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gac982/siafu/internal/config"
	"github.com/gac982/siafu/internal/vars"
)

func TestRedirectStripsSensitiveHeadersCrossOrigin(t *testing.T) {
	seen := make(chan string, 1)
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen <- r.Header.Get("X-Api-Key")
		w.WriteHeader(200)
	}))
	t.Cleanup(other.Close)

	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, other.URL+"/final", http.StatusFound)
	}))
	t.Cleanup(target.Close)

	cfg := targetFor(target.URL)
	cfg.Headers = map[string]string{"X-Api-Key": "secret"}
	client := clientFor(t, cfg)
	step := prepareOne(t, cfg, config.Step{Name: "redirect", Request: config.Request{Method: "GET", URL: "/start"}})

	res := client.Do(context.Background(), step, vars.Scope{})
	if res.Failed() {
		t.Fatalf("redirect failed: %+v (err: %v)", res, res.Err)
	}
	if got := <-seen; got != "" {
		t.Fatalf("cross-origin redirect leaked X-Api-Key = %q", got)
	}
}

func TestRedirectRejectsHTTPSDowngrade(t *testing.T) {
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
	}))
	t.Cleanup(other.Close)

	target := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, other.URL+"/final", http.StatusFound)
	}))
	t.Cleanup(target.Close)

	cfg := targetFor(target.URL)
	cfg.TLS.InsecureSkipVerify = true
	client := clientFor(t, cfg)
	step := prepareOne(t, cfg, config.Step{Name: "downgrade", Request: config.Request{Method: "GET", URL: "/start"}})

	res := client.Do(context.Background(), step, vars.Scope{})
	if res.ErrKind != ErrRedirect {
		t.Fatalf("ErrKind = %q; want %q (err: %v)", res.ErrKind, ErrRedirect, res.Err)
	}
}

func TestAbsoluteCrossOriginStripsSensitiveHeaders(t *testing.T) {
	seen := make(chan string, 1)
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen <- r.Header.Get("X-Api-Key")
		w.WriteHeader(200)
	}))
	t.Cleanup(other.Close)

	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
	}))
	t.Cleanup(target.Close)

	cfg := targetFor(target.URL)
	cfg.Headers = map[string]string{"X-Api-Key": "secret"}
	client := clientFor(t, cfg)
	step := prepareOne(t, cfg, config.Step{Name: "absolute", Request: config.Request{Method: "GET", URL: other.URL + "/final"}})

	res := client.Do(context.Background(), step, vars.Scope{})
	if res.Failed() {
		t.Fatalf("absolute request failed: %+v (err: %v)", res, res.Err)
	}
	if got := <-seen; got != "" {
		t.Fatalf("absolute cross-origin request leaked X-Api-Key = %q", got)
	}
}

func TestResolveURLRejectsUnsupportedScheme(t *testing.T) {
	target := targetFor("http://127.0.0.1:1")
	step := prepareOne(t, target, config.Step{Name: "ftp", Request: config.Request{Method: "GET", URL: "ftp://example.com/file"}})
	res := clientFor(t, target).Do(context.Background(), step, vars.Scope{})
	if res.ErrKind != ErrTemplate {
		t.Fatalf("ErrKind = %q; want %q (err: %v)", res.ErrKind, ErrTemplate, res.Err)
	}
}
