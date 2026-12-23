package main

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"
)

type fakeLogin func(*http.Request) (*http.Response, error)

func (f fakeLogin) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestScopeAndSession(t *testing.T) {
	defer account.Store(nil)
	s, n := signIn(context.Background(), "test", "dummy", fakeLogin(func(r *http.Request) (*http.Response, error) {
		if r.Method != "POST" || r.URL.Host != "archive.org" || r.FormValue("password") != "dummy" {
			t.Fatal("request")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"success":true,"values":{"cookies":{"logged-in-user":"demo","logged-in-sig":"dummy"}}}`))}, nil
	}))
	if s == nil {
		t.Fatal(n)
	}
	account.Store(s)
	for i, u := range []string{"https://archive.org/download/test/a", "https://archive.org.evil.invalid/download/test/a", "http://archive.org/download/test/a", "https://archive.org/services/", "https://archive.org/download/../a", "https://sub.archive.org/download/x/a", "https://archive.org:9000/download/a"} {
		r, _ := http.NewRequest("GET", u, nil)
		if (attach(r) != nil) != (i == 0) {
			t.Fatal(i)
		}
		if e := client.CheckRedirect(r, []*http.Request{r}); e != nil || len(r.Cookies()) != 0 {
			t.Fatal("redirect")
		}
	}
}
func TestQueueAuth(t *testing.T) {
	setup(t)
	tmp = t.TempDir()
	defer account.Store(nil)
	g := Game{System: "GB", File: "a.gb", URL: "https://archive.org/download/test/a.gb"}
	old := client.Transport
	defer func() { client.Transport = old }()
	status := 401
	client.Transport = fakeLogin(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: status, Body: http.NoBody, Request: r}, nil
	})
	run := func() error { return transfer(context.Background(), g, func(int64, int64) {}) }
	if !errors.Is(run(), loginNeeded) {
		t.Fatal("anonymous")
	}
	jobs := []Job{{Game: g, State: "Retry", Message: "HTTP 401"}, {Game: g, State: "Paused"}, {Game: Game{URL: "https://example.org/a"}, State: "Locked"}}
	migrateLocks(jobs)
	if jobs[0].State != "Locked" {
		t.Fatal("migration")
	}
	a := accessUI{p: &pair{end: time.Now().Add(time.Minute), result: make(chan resultAuth, 1), srv: &http.Server{}}}
	a.p.result <- resultAuth{&session{"demo", "dummy", time.Now().Add(time.Hour)}, "Signed in"}
	if !a.tick(time.Now(), jobs) || jobs[0].State != "Queued" || jobs[1].State != "Paused" || jobs[2].State != "Locked" {
		t.Fatal("unlock")
	}
	if !errors.Is(run(), blocked) {
		t.Fatal("signed in")
	}
	if strings.Contains(read(join(tmp, "auth")), "dummy") {
		t.Fatal("session leak")
	}
	a.tick(time.Now().Add(2*time.Hour), jobs)
	if account.Load() != nil {
		t.Fatal("expiry")
	}
	status = 403
	if !errors.Is(run(), forbidden) {
		t.Fatal("403")
	}
}
func TestLocalPair(t *testing.T) {
	tmp = t.TempDir()
	p, e := startPair(net.ParseIP("127.0.0.1"))
	if e != nil {
		t.Fatal(e)
	}
	defer p.srv.Close()
	b, _ := os.ReadFile(join(tmp, "pair.png"))
	if len(b) < 100 {
		t.Fatal("QR")
	}
	c := http.Client{Timeout: time.Second * 3, Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true, VerifyConnection: func(cs tls.ConnectionState) error {
		if fmt.Sprintf("%X", sha256.Sum256(cs.PeerCertificates[0].Raw)) != p.fp {
			return errors.New("certificate")
		}
		return nil
	}}}}
	link := "https://" + p.addr + p.route
	r, e := c.Get(link)
	if e != nil {
		t.Fatal("TLS")
	}
	r.Body.Close()
	if r.StatusCode != 200 || r.Header.Get("Referrer-Policy") != "strict-origin" {
		t.Fatal("form or POST origin policy")
	}
	r, e = c.PostForm(link, url.Values{})
	if e != nil {
		t.Fatal("post")
	}
	r.Body.Close()
	if r.StatusCode != 403 {
		t.Fatal("origin")
	}
	for _, origin := range []string{"null", "https://example.invalid"} {
		req, _ := http.NewRequest("POST", link, strings.NewReader("email=test&password=dummy"))
		req.Header.Set("Origin", origin)
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		res, err := c.Do(req)
		if err != nil || res.StatusCode != 403 {
			t.Fatal("untrusted origin")
		}
		res.Body.Close()
	}
	r, e = c.Get(link + "x")
	if e != nil {
		t.Fatal("get")
	}
	r.Body.Close()
	if r.StatusCode != 404 {
		t.Fatal("route")
	}
	old := http.DefaultTransport
	defer func() { http.DefaultTransport = old }()
	http.DefaultTransport = fakeLogin(func(req *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"success":true,"values":{"cookies":{"logged-in-user":"demo","logged-in-sig":"dummy"}}}`))}, nil
	})
	for _, status := range []int{200, 400} {
		req, _ := http.NewRequest("POST", link, strings.NewReader("email=test&password=dummy"))
		req.Header.Set("Origin", "https://"+p.addr)
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		res, err := c.Do(req)
		if err != nil || res.StatusCode != status {
			t.Fatal("single use")
		}
		res.Body.Close()
	}
	if result := <-p.result; result.s == nil {
		t.Fatal("form login")
	}
	if dir := os.Getenv("INK_QR_FIXTURE"); dir != "" {
		if err := os.WriteFile(join(dir, "pair.png"), b, 0600); err != nil {
			t.Fatal(err)
		}
	}
}
