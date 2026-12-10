// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Siafu contributors

package httpx

import (
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"sync/atomic"
)

// lazyJar implements http.CookieJar but only allocates the underlying
// cookiejar.Jar when the target sets a cookie. Most load tests never use
// cookies, so this removes per-VU state without changing session semantics.
type lazyJar struct {
	jar atomic.Pointer[cookiejar.Jar]
}

func newLazyJar() *lazyJar { return &lazyJar{} }

func (j *lazyJar) SetCookies(u *url.URL, cookies []*http.Cookie) {
	if len(cookies) == 0 {
		return
	}

	jar := j.jar.Load()
	if jar == nil {
		created, _ := cookiejar.New(nil)
		if j.jar.CompareAndSwap(nil, created) {
			jar = created
		} else {
			jar = j.jar.Load()
		}
	}
	if jar != nil {
		jar.SetCookies(u, cookies)
	}
}

func (j *lazyJar) Cookies(u *url.URL) []*http.Cookie {
	jar := j.jar.Load()
	if jar == nil {
		return nil
	}
	return jar.Cookies(u)
}

func (j *lazyJar) allocated() bool {
	return j.jar.Load() != nil
}
