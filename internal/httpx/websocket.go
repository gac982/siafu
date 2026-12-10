// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Siafu contributors

package httpx

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/coder/websocket"

	"github.com/gac982/siafu/internal/config"
	"github.com/gac982/siafu/internal/vars"
)

const wsReadLimit = 1 << 20 // 1 MiB

// OpenWebSockets returns the number of live WebSocket connections.
func (c *Client) OpenWebSockets() int { return len(c.wsConns) }

// CloseWebSockets closes every connection owned by this virtual user. It is
// safe to call after an iteration, including after an error or cancellation.
// The shared handshake transport is left open; it belongs to the engine.
func (c *Client) CloseWebSockets() {
	for name, conn := range c.wsConns {
		_ = conn.CloseNow()
		delete(c.wsConns, name)
	}
}

// ResetIteration releases the per-iteration session state.
func (c *Client) ResetIteration() { c.CloseWebSockets() }

// Protocol identifies the compiled WebSocket action.
func (w *PreparedWebSocket) Protocol() string { return "websocket" }

// EnvRefs returns the environment variables referenced by this action.
func (w *PreparedWebSocket) EnvRefs() []string {
	return mergeEnvRefs(templateEnvRefs(w.URL, w.Text), mapEnvRefs(w.Headers))
}

func (w *PreparedWebSocket) Extracts() bool { return false }

// Execute runs one WebSocket action against a virtual user's session.
func (w *PreparedWebSocket) Execute(ctx context.Context, session Session, scope vars.Scope) Result {
	switch w.Action {
	case config.WSActionConnect:
		return w.connect(ctx, session, scope)
	case config.WSActionSend:
		return w.send(ctx, session, scope)
	case config.WSActionReceive:
		return w.receive(ctx, session, scope)
	case config.WSActionClose:
		return w.closeAction(ctx, session)
	default:
		return Result{
			Protocol: "WebSocket",
			ErrKind:  ErrWebSocketProtocol,
			Err:      fmt.Errorf("acción WebSocket desconocida %q", w.Action),
		}
	}
}

func (w *PreparedWebSocket) connect(ctx context.Context, session Session, scope vars.Scope) Result {
	start := time.Now()
	res := Result{Protocol: "WebSocket"}
	if existing, ok := session.WSConn(w.Connection); ok && existing != nil {
		res.Duration = time.Since(start)
		res.ErrKind = ErrWebSocketProtocol
		res.Err = fmt.Errorf("la conexión WebSocket %q ya existe", w.Connection)
		return res
	}

	rawURL, err := w.URL.Render(scope)
	if err != nil {
		res.Duration = time.Since(start)
		res.ErrKind = ErrTemplate
		res.Err = session.Sanitize(err)
		return res
	}
	resolved, err := session.ResolveURL(rawURL)
	if err != nil {
		res.Duration = time.Since(start)
		res.ErrKind = ErrTemplate
		res.Err = session.Sanitize(err)
		return res
	}
	headers, err := renderWSHeaders(w.Headers, scope)
	if err != nil {
		res.Duration = time.Since(start)
		res.ErrKind = ErrTemplate
		res.Err = session.Sanitize(err)
		return res
	}

	ctx, cancel := w.context(ctx, session)
	defer cancel()
	conn, resp, err := websocket.Dial(ctx, resolved, &websocket.DialOptions{
		HTTPClient:   session.WSHTTPClient(),
		HTTPHeader:   headers,
		Subprotocols: w.Subprotocols,
	})
	res.Duration = time.Since(start)
	if resp != nil {
		res.Status = resp.StatusCode
	}
	if err != nil {
		res.ErrKind = classifyWSError(ctx, err, ErrWebSocketDial)
		res.Err = session.Sanitize(err)
		return res
	}
	conn.SetReadLimit(wsReadLimit)
	session.SetWSConn(w.Connection, conn)
	res.Status = 101
	res.Checks, res.CheckReason = evaluateWSConnect(w.Expect, res.Status, res.Duration)
	return res
}

func (w *PreparedWebSocket) send(ctx context.Context, session Session, scope vars.Scope) Result {
	start := time.Now()
	res := Result{Protocol: "WebSocket"}
	conn, ok := session.WSConn(w.Connection)
	if !ok {
		res.Duration = time.Since(start)
		res.ErrKind = ErrWebSocketProtocol
		res.Err = fmt.Errorf("la conexión WebSocket %q no existe", w.Connection)
		return res
	}

	typ := websocket.MessageText
	var data []byte
	if w.Binary != nil {
		typ = websocket.MessageBinary
		data = w.Binary
	} else {
		text, err := w.Text.Render(scope)
		if err != nil {
			res.Duration = time.Since(start)
			res.ErrKind = ErrTemplate
			res.Err = session.Sanitize(err)
			return res
		}
		data = []byte(text)
	}

	ctx, cancel := w.context(ctx, session)
	defer cancel()
	err := conn.Write(ctx, typ, data)
	res.Duration = time.Since(start)
	res.Bytes = int64(len(data))
	if err != nil {
		session.DropWSConn(w.Connection)
		res.ErrKind = classifyWSError(ctx, err, ErrWebSocketSend)
		res.Err = session.Sanitize(err)
		return res
	}
	res.Checks, res.CheckReason = evaluateWSDuration(w.Expect, res.Duration)
	return res
}

func (w *PreparedWebSocket) receive(ctx context.Context, session Session, scope vars.Scope) Result {
	start := time.Now()
	res := Result{Protocol: "WebSocket"}
	conn, ok := session.WSConn(w.Connection)
	if !ok {
		res.Duration = time.Since(start)
		res.ErrKind = ErrWebSocketProtocol
		res.Err = fmt.Errorf("la conexión WebSocket %q no existe", w.Connection)
		return res
	}

	ctx, cancel := w.context(ctx, session)
	defer cancel()
	typ, data, err := conn.Read(ctx)
	res.Duration = time.Since(start)
	res.Bytes = int64(len(data))
	if err != nil {
		session.DropWSConn(w.Connection)
		res.ErrKind = classifyWSError(ctx, err, ErrWebSocketReceive)
		res.Err = session.Sanitize(err)
		return res
	}
	res.Checks, res.CheckReason = evaluateWSReceive(w.Expect, typ, data, res.Duration)
	return res
}

func (w *PreparedWebSocket) closeAction(ctx context.Context, session Session) Result {
	start := time.Now()
	res := Result{Protocol: "WebSocket"}
	conn, ok := session.WSConn(w.Connection)
	if !ok {
		res.Duration = time.Since(start)
		res.ErrKind = ErrWebSocketProtocol
		res.Err = fmt.Errorf("la conexión WebSocket %q no existe", w.Connection)
		return res
	}
	session.DeleteWSConn(w.Connection)
	closeCtx, cancel := w.context(ctx, session)
	defer cancel()

	// coder/websocket.Close performs the RFC 6455 handshake with an internal
	// five-second cap and does not accept a context. Run it aside so the step
	// deadline bounds the virtual user; the goroutine still closes the socket
	// when the library finishes.
	closeDone := make(chan error, 1)
	go func() {
		closeDone <- conn.Close(websocket.StatusCode(w.CloseCode), w.CloseReason)
	}()

	select {
	case err := <-closeDone:
		res.Duration = time.Since(start)
		if err != nil {
			_ = conn.CloseNow()
			res.ErrKind = classifyWSError(closeCtx, err, ErrWebSocketClosed)
			res.Err = session.Sanitize(err)
			return res
		}
		res.Checks, res.CheckReason = evaluateWSDuration(w.Expect, res.Duration)
		return res
	case <-closeCtx.Done():
		res.Duration = time.Since(start)
		res.ErrKind = classifyWSError(closeCtx, closeCtx.Err(), ErrWebSocketTimeout)
		res.Err = session.Sanitize(closeCtx.Err())
		return res
	}
}

func (c *Client) dropWSConn(name string) {
	if conn, ok := c.wsConns[name]; ok {
		_ = conn.CloseNow()
		delete(c.wsConns, name)
	}
}

func (w *PreparedWebSocket) context(ctx context.Context, session Session) (context.Context, context.CancelFunc) {
	timeout := w.Timeout
	if timeout <= 0 {
		timeout = session.WSTimeout()
	}
	if timeout > 0 {
		return context.WithTimeout(ctx, timeout)
	}
	return context.WithCancel(ctx)
}

func renderWSHeaders(headers map[string]vars.Template, scope vars.Scope) (http.Header, error) {
	rendered := make(http.Header, len(headers))
	for name, tpl := range headers {
		value, err := tpl.Render(scope)
		if err != nil {
			return nil, fmt.Errorf("header %s: %w", name, err)
		}
		rendered.Set(name, value)
	}
	return rendered, nil
}

func classifyWSError(ctx context.Context, err error, fallback ErrorKind) ErrorKind {
	if errors.Is(err, context.DeadlineExceeded) || ctx.Err() == context.DeadlineExceeded {
		return ErrWebSocketTimeout
	}
	if errors.Is(err, context.Canceled) || ctx.Err() == context.Canceled {
		return ErrCanceled
	}
	if websocket.CloseStatus(err) != -1 {
		return ErrWebSocketClosed
	}
	return fallback
}

func evaluateWSConnect(expect config.WebSocketExpect, status int, duration time.Duration) ([]Check, string) {
	checks := make([]Check, 0, 2)
	reason := ""
	statusPass := status == 101
	if len(expect.Status) > 0 {
		statusPass = false
		for _, code := range expect.Status {
			if status == code {
				statusPass = true
				break
			}
		}
	}
	checks = append(checks, Check{Name: "status", Passed: statusPass})
	if !statusPass {
		reason = "status"
	}
	if expect.MaxDuration.Value() > 0 {
		pass := duration <= expect.MaxDuration.Value()
		checks = append(checks, Check{Name: "duration", Passed: pass})
		if !pass && reason == "" {
			reason = "duration"
		}
	}
	return checks, reason
}

func evaluateWSDuration(expect config.WebSocketExpect, duration time.Duration) ([]Check, string) {
	if expect.MaxDuration.Value() <= 0 {
		return nil, ""
	}
	pass := duration <= expect.MaxDuration.Value()
	if !pass {
		return []Check{{Name: "duration", Passed: false}}, "duration"
	}
	return []Check{{Name: "duration", Passed: true}}, ""
}

func evaluateWSReceive(expect config.WebSocketExpect, typ websocket.MessageType, data []byte, duration time.Duration) ([]Check, string) {
	checks := make([]Check, 0, 2)
	reason := ""
	if expect.MessageContains != "" {
		pass := typ == websocket.MessageText && bytes.Contains(data, []byte(expect.MessageContains))
		checks = append(checks, Check{Name: "message", Passed: pass, Detail: typ.String()})
		if !pass {
			reason = "message"
		}
	}
	if expect.MaxDuration.Value() > 0 {
		pass := duration <= expect.MaxDuration.Value()
		checks = append(checks, Check{Name: "duration", Passed: pass})
		if !pass && reason == "" {
			reason = "duration"
		}
	}
	return checks, reason
}
