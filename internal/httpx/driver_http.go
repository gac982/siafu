// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Siafu contributors

package httpx

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gac982/siafu/internal/config"
	"github.com/gac982/siafu/internal/redact"
	"github.com/gac982/siafu/internal/vars"
)

// httpDriver executes one prepared HTTP request.
type httpDriver struct {
	Method       string
	URL          vars.Template
	Headers      map[string]vars.Template
	Body         vars.Template
	Expect       config.Expect
	Extract      map[string]ExtractSpec
	ExtractOrder []string
}

func (d *httpDriver) Protocol() string { return "http" }

func (d *httpDriver) EnvRefs() []string {
	return mergeEnvRefs(templateEnvRefs(d.URL, d.Body), mapEnvRefs(d.Headers))
}

func (d *httpDriver) Extracts() bool { return len(d.Extract) > 0 }

func (d *httpDriver) Execute(ctx context.Context, session Session, scope vars.Scope) Result {
	start := time.Now()
	requiredProto := session.RequiredProtocol()
	budget, policy := session.Analysis()

	rawURL, err := d.URL.Render(scope)
	if err != nil {
		return Result{Duration: time.Since(start), ErrKind: ErrTemplate, Err: session.Sanitize(err)}
	}
	resolved, err := session.ResolveURL(rawURL)
	if err != nil {
		return Result{Duration: time.Since(start), ErrKind: ErrTemplate, Err: session.Sanitize(err)}
	}

	body, err := d.Body.Render(scope)
	if err != nil {
		return Result{Duration: time.Since(start), ErrKind: ErrTemplate, Err: session.Sanitize(err)}
	}

	headers := make(http.Header, len(d.Headers))
	for name, tpl := range d.Headers {
		value, err := tpl.Render(scope)
		if err != nil {
			return Result{Duration: time.Since(start), ErrKind: ErrTemplate, Err: session.Sanitize(err)}
		}
		headers.Set(name, value)
	}

	resolvedURL, err := url.Parse(resolved)
	if err != nil {
		return Result{Duration: time.Since(start), ErrKind: ErrTemplate, Err: session.Sanitize(err)}
	}
	if !sameOrigin(session.BaseURL(), resolvedURL) {
		for name := range headers {
			if redact.SensitiveHeader(name) {
				headers.Del(name)
			}
		}
	}

	var bodyReader io.Reader
	if body != "" {
		bodyReader = strings.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, d.Method, resolved, bodyReader)
	if err != nil {
		return Result{Duration: time.Since(start), ErrKind: ErrTemplate, Err: session.Sanitize(err)}
	}
	req.Header = headers

	analyze := d.Expect.BodyContains != "" || len(d.Extract) > 0

	resp, err := session.HTTPClient().Do(req)
	if err != nil {
		return Result{
			Duration: time.Since(start),
			ErrKind:  classifyError(ctx, err),
			Err:      session.Sanitize(err),
		}
	}
	defer resp.Body.Close()

	if requiredProto != 0 && resp.ProtoMajor != requiredProto {
		return Result{
			Duration: time.Since(start),
			Status:   resp.StatusCode,
			Protocol: resp.Proto,
			ErrKind:  ErrProtocol,
			Err:      fmt.Errorf("HTTP/%d requerido; el servidor negoció %s", requiredProto, resp.Proto),
		}
	}

	var data []byte
	var bytesRead int64
	var readKind ErrorKind
	var readErr error
	var skipped bool
	release := func() {}
	if analyze {
		data, bytesRead, readKind, readErr, release, skipped = readAnalyzedBody(ctx, resp.Body, budget, policy)
	} else {
		data, bytesRead, readKind, readErr = readResponseBody(resp.Body, false)
	}
	defer release()
	duration := time.Since(start)

	result := Result{
		Status:          resp.StatusCode,
		Protocol:        resp.Proto,
		Duration:        duration,
		Bytes:           bytesRead,
		AnalysisSkipped: skipped,
	}
	if readKind == ErrBodyTooLarge {
		result.ErrKind = ErrBodyTooLarge
		result.Err = fmt.Errorf("el cuerpo supera el límite de lectura")
		return result
	}
	if readErr != nil {
		result.ErrKind = readKind
		if result.ErrKind == "" {
			result.ErrKind = classifyError(ctx, readErr)
		}
		result.Err = session.Sanitize(readErr)
		return result
	}

	expect := d.Expect
	if skipped {
		expect.BodyContains = ""
	}
	checks, reason := evaluateChecks(expect, resp.StatusCode, duration, data)
	result.Checks = checks
	result.CheckReason = reason
	if reason != "" {
		return result
	}

	if len(d.Extract) > 0 && !skipped {
		extracted := make(map[string]string, len(d.Extract))
		order := d.ExtractOrder
		if len(order) == 0 {
			order = sortedExtractKeys(d.Extract)
		}
		var decodedJSON any
		var decodeErr error
		jsonDecoded := false
		for _, key := range order {
			spec := d.Extract[key]
			var value string
			var err error
			switch spec.Source {
			case ExtractJSON:
				if !jsonDecoded {
					decodedJSON, decodeErr = decodeJSON(data)
					jsonDecoded = true
					if decodeErr != nil {
						result.ErrKind = ErrExtract
						result.Err = session.Sanitize(fmt.Errorf("extraer %s: %w", key, decodeErr))
						return result
					}
				}
				value, err = extractJSONValue(decodedJSON, spec.Path)
			case ExtractHeader:
				value, err = extractHeader(resp.Header, spec.Path)
			default:
				err = fmt.Errorf("origen de extracción desconocido")
			}
			if err != nil {
				result.ErrKind = ErrExtract
				result.Err = session.Sanitize(fmt.Errorf("extraer %s: %w", key, err))
				return result
			}
			extracted[key] = value
		}
		result.Extracted = extracted
	}

	return result
}
