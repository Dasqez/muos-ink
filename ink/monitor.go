package main

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"os"
	p "path/filepath"
	"sort"
	"strings"
	"time"
)

const run = "/tmp/ink41"

type stats struct{ ROM, Eligible, Box, Preview, Complete, Failed int }
type report struct {
	Total stats
	By    map[string]*stats
	Queue []game
	Media map[string]flags
}

func summarize(l library, fail map[string]retry) report {
	r := report{By: map[string]*stats{}, Media: map[string]flags{}}
	for _, f := range l.dirs {
		if f.sys == "" {
			continue
		}
		if r.By[f.sys] == nil {
			r.By[f.sys] = &stats{}
		}
		r.By[f.sys].ROM += f.count
		r.Total.ROM += f.count
	}
	for _, g := range l.games {
		b, v := exists(g.dest("box")), exists(g.dest("preview"))
		if b && v {
			delete(fail, g.file)
		} else {
			r.Queue = append(r.Queue, g)
		}
		_, bad := fail[g.file]
		r.Media[g.file] = flags{b, v, bad}
		for _, s := range []*stats{&r.Total, r.By[g.sys]} {
			s.Eligible++
			if b {
				s.Box++
			}
			if v {
				s.Preview++
			}
			if b && v {
				s.Complete++
			}
			if bad {
				s.Failed++
			}
		}
	}
	return r
}
func (s stats) row() string {
	return fmt.Sprintf("%d\t%d\t%d\t%d\t%d\t%d", s.ROM, s.Eligible, s.Box, s.Preview, s.Complete, s.Failed)
}
func clean(s string) string {
	return strings.Map(func(r rune) rune {
		if r < 32 {
			return ' '
		}
		return r
	}, s)
}
func (r report) data() string {
	var b strings.Builder
	fmt.Fprintln(&b, "total\t"+r.Total.row())
	keys := []string{}
	for k := range r.By {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Fprintf(&b, "system\t%s\t%s\t%s\n", k, r.By[k].row(), systems[k].name)
	}
	return b.String()
}
func record(path string, g game, msg string, now time.Time) error {
	b, _ := os.ReadFile(path)
	lines := strings.Split(strings.TrimSpace(string(b)), "\n")
	if len(lines) > 99 {
		lines = lines[:99]
	}
	s := fmt.Sprintf("%s\t%s\t%s\t%s\n", now.Format("01-02 15:04"), g.sys, clean(msg), clean(p.Base(g.file)))
	return put(path, []byte(s+strings.TrimSpace(strings.Join(lines, "\n"))+"\n"), false)
}
func probe() string {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	d := tls.Dialer{Config: &tls.Config{MinVersion: tls.VersionTLS12}}
	c, e := d.DialContext(ctx, "tcp", "api.screenscraper.fr:443")
	if e == nil {
		c.Close()
		return "TLS OK"
	}
	if ctx.Err() != nil {
		return "TIMEOUT"
	}
	if _, ok := e.(*net.OpError); ok {
		return "UNREACHABLE"
	}
	return "TLS FAILED"
}
func consume(dir, key string) bool { return os.Remove(join(dir, key)) == nil }
func retryAll(f map[string]retry) {
	for k, v := range f {
		v.After = 0
		f[k] = v
	}
}
