package main

import (
	"crypto/subtle"
	"net"
	"net/http"
	"net/url"
	"strings"
)

func (s *server) authorized(r *http.Request) bool {
	if !loopbackSource(r) {
		return false
	}
	if !constantTimeEqual(r.Header.Get(tokenHeader), s.token) &&
		!constantTimeEqual(cookieValue(r, sessionCookie), s.token) {
		return false
	}
	if unsafeMethod(r.Method) && !s.csrfOK(r) {
		return false
	}
	return true
}

func constantTimeEqual(a, b string) bool {
	if a == "" || b == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}

func unsafeMethod(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	default:
		return false
	}
}

func (s *server) csrfOK(r *http.Request) bool {
	got := r.Header.Get(csrfHeader)
	if got == "" {
		got = r.Header.Get(legacyCSRFHeader)
	}
	if got == "" {
		got = r.Header.Get("X-XSRF-Token")
	}
	if got == "" {
		got = cookieValue(r, csrfCookie)
	}
	return constantTimeEqual(got, s.csrfToken)
}

func cookieValue(r *http.Request, name string) string {
	c, err := r.Cookie(name)
	if err != nil {
		return ""
	}
	return c.Value
}

// loopbackSource rejects any explicit cross-site Origin or Referer. A missing
// header is normal for same-origin fetch/XHR without credentials.
func loopbackSource(r *http.Request) bool {
	for _, raw := range []string{r.Header.Get("Origin"), r.Header.Get("Referer")} {
		if strings.TrimSpace(raw) == "" {
			continue
		}
		u, err := url.Parse(raw)
		if err != nil || !isLoopbackURL(u) {
			return false
		}
	}
	return true
}

func isLoopbackURL(u *url.URL) bool {
	if u == nil || u.Host == "" {
		return false
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return false
	}
	host := u.Hostname()
	if host == "" {
		return false
	}
	if strings.EqualFold(host, "localhost") || strings.HasSuffix(strings.ToLower(host), ".localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
