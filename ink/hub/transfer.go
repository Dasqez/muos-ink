package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

var join = filepath.Join
var base = "/mnt/mmc/MUOS"
var data = join(base, "InkData")
var tmp = "/tmp/ink41"
var sd = "/mnt/sdcard"
var client = &http.Client{Transport: &http.Transport{ResponseHeaderTimeout: 20 * time.Second, TLSHandshakeTimeout: 15 * time.Second, DisableCompression: true}, CheckRedirect: func(r *http.Request, v []*http.Request) error {
	r.Header.Del("Cookie")
	if len(v) > 8 || v[0].URL.Scheme == "https" && r.URL.Scheme != "https" {
		return errors.New("unsafe redirect")
	}
	return nil
}}

func read(p string) string { b, _ := os.ReadFile(p); return string(b) }
func exists(p string) bool { _, e := os.Stat(p); return e == nil }
func atomic(p string, b []byte) error {
	f, e := os.CreateTemp(filepath.Dir(p), ".ink-")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, e = f.Write(b)
	if e == nil {
		e = f.Sync()
	}
	c := f.Close()
	if e != nil {
		return e
	}
	if c != nil {
		return c
	}
	return os.Rename(f.Name(), p)
}
func save(p string, x any) error {
	b, e := json.Marshal(x)
	if e != nil {
		return e
	}
	return atomic(p, b)
}
func hash(r io.Reader) string {
	h := sha256.New()
	if _, e := io.Copy(h, r); e != nil {
		return ""
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}
func valid(s string) bool {
	u, e := url.Parse(s)
	return e == nil && u.User == nil && u.Hostname() != "" && (u.Scheme == "https" || u.Scheme == "http")
}
func safe(s string) bool {
	return len(s) > 0 && len(s) < 220 && strings.Trim(s, " .") == s && !strings.ContainsAny(s, "/\\:*?\"<>|\x00\r\n\t")
}

var gameExt = regexp.MustCompile("(?i)\\.(gb|gbc|gba|nes|sfc|smc|nds|gen|md|sms|gg|chd|iso|cso|pbp|rar|zip|7z|n64|z64|v64|p8|p8.png|ngp|ngc|a26|a78|pce|ws|wsc|32x)$")

type Game struct {
	Name, URL, System, File, Region, Cover, Preview, SHA256 string
	Size                                                    int64
}

func (g Game) id() string {
	return hash(strings.NewReader(strings.ToLower(g.System + "/" + g.File)))[:20]
}
func (g Game) ok() bool {
	return safe(g.System) && safe(g.File) && gameExt.MatchString(g.File) && valid(g.URL) && g.Size >= 0 && g.Size < 1<<40
}
func (g Game) dest() string { return join(sd, "ROMS", g.System, g.File) }
func stat(p string) int64 {
	if s, e := os.Stat(p); e == nil {
		return s.Size()
	}
	return 0
}

var denied = errors.New("HTTP 401 / source requires login")
var paused = errors.New("Waiting for SD2 or free space")

func transfer(ctx context.Context, g Game, report func(int64, int64)) error {
	return runTransfer(ctx, g, report, func(string) {})
}
func runTransfer(ctx context.Context, g Game, report func(int64, int64), phase func(string)) error {
	if !g.ok() {
		return errors.New("Invalid game")
	}
	dir := filepath.Dir(g.dest())
	dest := g.dest()
	if g.rar() {
		dest = g.archive()
	}
	if !mounted() {
		return paused
	}
	if g.rar() && !exists(dest) && g.present() {
		return os.ErrExist
	}
	if !exists(dest) && !room(sd, g.Size) {
		if !mounted() || !room(sd, max(0, g.Size-stat(join(sd, ".ink", g.id()+".part")))) {
			return paused
		}
	}

	stage := join(sd, ".ink")
	for _, d := range []string{join(sd, "ROMS"), dir, stage} {
		if e := os.Mkdir(d, 0755); e != nil && !os.IsExist(e) {
			return e
		}
		if s, e := os.Lstat(d); e != nil || !s.IsDir() {
			return errors.New("Invalid directory")
		}
	}
	if exists(dest) {
		if g.rar() {
			return extract(ctx, g, phase)
		}
		return os.ErrExist
	}
	p := join(stage, g.id()+".part")
	meta := p + ".tag"
	off := stat(p)
	tag := strings.SplitN(read(meta), "\n", 2)
	key := hash(strings.NewReader(g.URL + g.SHA256))
	req, e := http.NewRequestWithContext(ctx, "GET", g.URL, nil)
	if e != nil {
		return e
	}
	if off > 0 && len(tag) == 2 && tag[0] == key && tag[1] != "" && (g.Size == 0 || off < g.Size) {
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-", off))
		req.Header.Set("If-Range", tag[1])
	} else {
		off = 0
	}
	ctx2, cancel := context.WithCancel(ctx)
	defer cancel()
	req = req.WithContext(ctx2)
	stop := time.AfterFunc(45*time.Second, cancel)
	defer stop.Stop()
	sent := attach(req)
	r, e := client.Do(req)
	if e != nil {
		return e
	}
	defer r.Body.Close()
	et := r.Header.Get("ETag")
	if et == "" || strings.HasPrefix(et, "W/") {
		et = r.Header.Get("Last-Modified")
	}
	total := r.ContentLength
	flag := os.O_CREATE | os.O_WRONLY | os.O_TRUNC
	switch r.StatusCode {
	case 401, 403:
		if archiveDownload(g.URL) && r.Request.URL.Host == "archive.org" {
			if sent != nil {
				return blocked
			}
			if r.StatusCode == 401 {
				return loginNeeded
			}
		}
		if r.StatusCode == 403 {
			return forbidden
		}
		return denied
	case 200:
		off = 0
	case 206:
		var a, b, t int64
		if _, e = fmt.Sscanf(r.Header.Get("Content-Range"), "bytes %d-%d/%d", &a, &b, &t); e != nil || off == 0 || a != off || b != t-1 || t <= off || et != tag[1] || total >= 0 && total != t-off {
			os.Remove(meta)
			return errors.New("Range changed")
		}
		total = t
		flag = os.O_WRONLY | os.O_APPEND
	default:
		if r.StatusCode == 416 {
			os.Remove(meta)
		}
		return fmt.Errorf("HTTP %d", r.StatusCode)
	}
	if strings.Contains(r.Header.Get("Content-Type"), "text/html") {
		return errors.New("HTML instead of game")
	}
	if g.Size > 0 {
		if total >= 0 && total != g.Size {
			return errors.New("Size mismatch")
		}
		total = g.Size
	}
	if !room(sd, max(0, total-off)) {
		return paused
	}
	f, e := os.OpenFile(p, flag, 0644)
	if e != nil {
		return e
	}
	defer f.Close()
	if e = atomic(meta, []byte(key+"\n"+et)); e != nil {
		return e
	}
	buf := make([]byte, 128*1024)
	last := time.Time{}
	for {
		n, err := r.Body.Read(buf)
		stop.Reset(45 * time.Second)
		if n > 0 {
			if total >= 0 && off+int64(n) > total {
				return errors.New("Excess data")
			}
			if !room(sd, int64(n)) {
				return paused
			}
			if _, e = f.Write(buf[:n]); e != nil {
				return e
			}
			off += int64(n)
			if time.Since(last) > 350*time.Millisecond {
				report(off, total)
				last = time.Now()
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
	}
	if off == 0 || total >= 0 && off != total {
		return io.ErrUnexpectedEOF
	}
	if e = f.Sync(); e != nil {
		return e
	}
	if e = f.Close(); e != nil {
		return e
	}
	if g.SHA256 != "" {
		v, e := os.Open(p)
		if e != nil {
			return e
		}
		sum := hash(v)
		v.Close()
		if !strings.EqualFold(sum, g.SHA256) {
			os.Remove(meta)
			return errors.New("Checksum mismatch")
		}
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}

	if e = installNew(p, dest); e == nil {
		os.Remove(meta)
		report(off, off)
		if g.rar() {
			return extract(ctx, g, phase)
		}
	}
	if e != nil {
		return fmt.Errorf("SD2 install: %w", e)
	}
	return nil
}
func fetch(link string, limit int64) ([]byte, error) {
	if !valid(link) {
		return nil, errors.New("Bad URL")
	}
	ctx, c := context.WithTimeout(context.Background(), 90*time.Second)
	defer c()
	req, _ := http.NewRequestWithContext(ctx, "GET", link, nil)
	r, e := client.Do(req)
	if e != nil {
		return nil, e
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return nil, fmt.Errorf("HTTP %d", r.StatusCode)
	}
	b, e := io.ReadAll(io.LimitReader(r.Body, limit+1))
	if int64(len(b)) > limit {
		return nil, errors.New("File too large")
	}
	return b, e
}
