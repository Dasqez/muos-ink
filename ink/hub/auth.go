package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"
	syncatomic "sync/atomic"
	"time"
)

type session struct {
	user, sig string
	until     time.Time
}

var account syncatomic.Pointer[session]
var loginNeeded = errors.New("Archive.org / sign in")
var blocked = errors.New("Archive.org / access denied after login")
var forbidden = errors.New("HTTP 403 / access denied")

func archiveDownload(raw string) bool {
	u, e := url.Parse(raw)
	return e == nil && u.Scheme == "https" && u.Host == "archive.org" && u.User == nil && strings.HasPrefix(u.Path, "/download/") && path.Clean(u.Path) == u.Path && !strings.ContainsAny(u.Path, "\\%")
}

func attach(r *http.Request) *session {
	s := account.Load()
	if s == nil || !time.Now().Before(s.until) || !archiveDownload(r.URL.String()) {
		return nil
	}
	r.AddCookie(&http.Cookie{Name: "logged-in-user", Value: s.user})
	r.AddCookie(&http.Cookie{Name: "logged-in-sig", Value: s.sig})
	return s
}

func signIn(ctx context.Context, email, password string, transport http.RoundTripper) (*session, string) {
	form := url.Values{"email": {email}, "password": {password}}
	req, _ := http.NewRequestWithContext(ctx, "POST", "https://archive.org/services/xauthn/?op=login", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	c := http.Client{Timeout: 20 * time.Second, Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, e := c.Do(req)
	if e != nil {
		return nil, "Network or TLS error"
	}
	defer res.Body.Close()
	if res.StatusCode == 429 {
		return nil, "Rate limited / try later"
	}
	if res.StatusCode == 401 || res.StatusCode == 403 {
		return nil, "Login rejected"
	}
	if res.StatusCode != 200 {
		return nil, fmt.Sprintf("Login HTTP %d", res.StatusCode)
	}
	var v struct {
		Success bool
		Values  struct{ Cookies map[string]string }
	}
	if json.NewDecoder(io.LimitReader(res.Body, 65536)).Decode(&v) != nil || !v.Success {
		return nil, "Login failed"
	}
	s := &session{v.Values.Cookies["logged-in-user"], v.Values.Cookies["logged-in-sig"], time.Now().Add(30 * 24 * time.Hour)}
	for _, x := range []string{s.user, s.sig} {
		if x == "" || (&http.Cookie{Name: "value", Value: x}).Valid() != nil {
			return nil, "Missing session data"
		}
	}
	for _, cookie := range res.Cookies() {
		if cookie.Name == "logged-in-user" || cookie.Name == "logged-in-sig" {
			if cookie.MaxAge < 0 {
				return nil, "Expired session"
			}
			if cookie.MaxAge > 0 && cookie.MaxAge < 30*86400 {
				if t := time.Now().Add(time.Duration(cookie.MaxAge) * time.Second); t.Before(s.until) {
					s.until = t
				}
			}
		}
		if (cookie.Name == "logged-in-user" || cookie.Name == "logged-in-sig") && !cookie.Expires.IsZero() && cookie.Expires.Before(s.until) {
			s.until = cookie.Expires
		}
	}
	if !s.until.After(time.Now()) {
		return nil, "Expired session"
	}
	return s, "Signed in"
}

func unlock(jobs []Job) bool {
	changed := false
	for i, j := range jobs {
		if j.State == "Locked" && archiveDownload(j.URL) {
			jobs[i].State = "Queued"
			jobs[i].Attempts = 0
			jobs[i].After = 0
			jobs[i].Message = ""
			changed = true
		}
	}
	return changed
}
func migrateLocks(jobs []Job) {
	for i, j := range jobs {
		if (j.State == "Retry" || j.State == "Error") && strings.HasPrefix(j.Message, "HTTP 401") && archiveDownload(j.URL) {
			jobs[i].State = "Locked"
			jobs[i].Message = loginNeeded.Error()
		}
	}
}
