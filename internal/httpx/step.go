// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Siafu contributors

package httpx

import (
	"context"
	"net/http"
	"net/url"
	"sort"
	"time"

	"github.com/coder/websocket"

	"github.com/gac982/siafu/internal/vars"
)

// Driver executes one protocol action against a per-VU session. Adding a
// protocol means implementing Driver and preparing it; Client and the engine
// never branch on the protocol kind.
type Driver interface {
	Protocol() string
	EnvRefs() []string
	Extracts() bool
	Execute(ctx context.Context, session Session, scope vars.Scope) Result
}

// Session is the per-VU state protocol drivers share. *Client implements it.
type Session interface {
	HTTPClient() *http.Client
	WSHTTPClient() *http.Client
	BaseURL() *url.URL
	RequiredProtocol() int
	Analysis() (*AnalysisBudget, string)
	WSTimeout() time.Duration
	ResolveURL(raw string) (string, error)
	Sanitize(error) error
	WSConn(name string) (*websocket.Conn, bool)
	SetWSConn(name string, conn *websocket.Conn)
	DropWSConn(name string)
	DeleteWSConn(name string)
	ResetIteration()
}

// PreparedStep is one compiled action, immutable and shared by every virtual
// user. The protocol details live in driver.
type PreparedStep struct {
	Name   string
	WS     *PreparedWebSocket
	driver Driver
}

// Protocol identifies the step protocol ("http" or "websocket").
func (s PreparedStep) Protocol() string { return s.driver.Protocol() }

// EnvRefs returns the environment variables referenced by this step.
func (s PreparedStep) EnvRefs() []string { return s.driver.EnvRefs() }

// Extracts reports whether the step captures variables from the response.
func (s PreparedStep) Extracts() bool { return s.driver.Extracts() }

// Execute runs the step against a virtual user's session.
func (s PreparedStep) Execute(ctx context.Context, session Session, scope vars.Scope) Result {
	return s.driver.Execute(ctx, session, scope)
}

// mergeEnvRefs returns the sorted union of environment variable names.
func mergeEnvRefs(sets ...[]string) []string {
	seen := make(map[string]struct{})
	for _, set := range sets {
		for _, name := range set {
			seen[name] = struct{}{}
		}
	}
	refs := make([]string, 0, len(seen))
	for name := range seen {
		refs = append(refs, name)
	}
	sort.Strings(refs)
	return refs
}

func templateEnvRefs(templates ...vars.Template) []string {
	var names []string
	for _, tpl := range templates {
		for _, ref := range tpl.Refs() {
			if ref.Kind == vars.KindEnv {
				names = append(names, ref.Name)
			}
		}
	}
	return mergeEnvRefs(names)
}

func mapEnvRefs(templates map[string]vars.Template) []string {
	sets := make([][]string, 0, len(templates))
	for _, tpl := range templates {
		sets = append(sets, templateEnvRefs(tpl))
	}
	return mergeEnvRefs(sets...)
}
