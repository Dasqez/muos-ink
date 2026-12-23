package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	p "path/filepath"
	"syscall"
	"time"
)

func main() {
	lock, e := os.OpenFile("/tmp/ink-index-v4.lock", os.O_CREATE|os.O_RDWR, 0600)
	if e != nil {
		return
	}
	defer lock.Close()
	if syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) != nil {
		if len(os.Args) > 1 && os.Args[1] == "manual" {
			put(join(run, "refresh"), nil, false)
		}
		return
	}
	syscall.Setpriority(syscall.PRIO_PROCESS, 0, 15)
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()
	if os.MkdirAll(run, 0700) != nil {
		return
	}
	status := func(s string) { put(join(app, "status.txt"), []byte("Ink Index 4.8.1\n"+s+"\n"), false) }
	if load() != nil {
		status("Invalid aliases.txt")
		return
	}
	failures := map[string]retry{}
	retryPath := join(app, "retry.json")
	if b, e := os.ReadFile(retryPath); e == nil {
		if json.Unmarshal(b, &failures) != nil || failures == nil {
			failures = map[string]retry{}
		}
	}
	save := func() {
		b, _ := json.Marshal(failures)
		if put(retryPath, b, false) != nil {
			status("Cannot save retry.json")
		}
	}
	var old library
	var rep report
	var queue []game
	var last, next, wait time.Time
	var cur game
	var cancel context.CancelFunc
	done := make(chan string, 1)
	tested := make(chan string, 1)
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	msg, sd, api := "ready", "WAITING", "NOT TESTED"
	checking := false
	pause := join(app, "pause")
	for {
		now := time.Now()
		refresh := consume(run, "refresh")
		if consume(run, "downloaded") || refresh {
			next = time.Time{}
			old = library{}
		}
		if consume(run, "retry") {
			retryAll(failures)
			save()
			next = time.Time{}
			wait = time.Time{}
			msg = "retry requested"
		}
		paused := exists(pause)
		if paused && cancel != nil {
			cancel()
		}
		if !now.Before(next) {
			l, e := scan()
			if e == nil {
				e = l.render(old)
			}
			if e != nil {
				if cancel != nil {
					cancel()
				}
				queue = nil
				rep = report{}
				old = library{}
				next = now.Add(15 * time.Second)
				if !exists(roms) {
					sd = "MISSING"
					status("Waiting for SD2 / ROMS")
				} else {
					sd = "READ ERROR"
					status("Check SD1 layout or SD2 read access")
				}
			} else {
				sd = "MOUNTED"
				before := len(failures)
				rep = summarize(l, failures)
				if before != len(failures) {
					save()
				}
				queue = rep.Queue
				old = l
				for _, item := range l.games {
					if e := item.frame(l.w); e != nil {
						msg = "Frame cache write failed"
					}
				}
				last = time.Now()
				next = last.Add(30 * time.Second)
				status(fmt.Sprintf("SD2 scanned, %d files checked, %d missing artwork\nLast result: %s", len(l.games), len(queue), msg))
			}
		}
		online := wifi()
		if consume(run, "test") && !checking {
			if !online {
				api = "NO WI-FI"
			} else {
				checking = true
				api = "TESTING"
				go func() { tested <- probe() }()
			}
		}
		if cancel == nil && len(queue) > 0 && now.Sub(last) >= 8*time.Second && !now.Before(wait) && !paused && online {
			for len(queue) > 0 {
				g := queue[0]
				queue = queue[1:]
				if failures[g.file].After > now.Unix() || !g.valid() || !g.missing() {
					continue
				}
				var child context.Context
				child, cancel = context.WithCancel(ctx)
				cur = g
				go func(g game) { done <- scrape(child, g) }(g)
				break
			}
		}
		state := "WAITING"
		switch {
		case sd != "MOUNTED":
			state = sd
		case paused:
			state = "PAUSED"
		case cancel != nil:
			state = "DOWNLOADING"
		case rep.Total.Eligible == 0:
			state = "NO GAMES"
		case rep.Total.Complete == rep.Total.Eligible:
			state = "COMPLETE"
		case !online:
			state = "OFFLINE"
		case len(queue) == 0 || now.Before(wait):
			state = "RETRY WAIT"
		}
		name := "-"
		if cancel != nil {
			name = clean(p.Base(cur.file))
		}
		info := fmt.Sprintf("live\t%d\t%s\t%s\t%t\t%s\t%s\t%s\t%s\t%t\t%d\n", time.Now().Unix(), state, sd, online, api, msg, cur.sys, name, exists(join(scraper, "bin", "Skyscraper.aarch64")), last.Unix())
		put(join(run, "state"), []byte(info+rep.data()), false)
		select {
		case <-ctx.Done():
			if cancel != nil {
				cancel()
				<-done
			}
			return
		case api = <-tested:
			checking = false
		case msg = <-done:
			cancel()
			cancel = nil
			wait = time.Now().Add(4 * time.Second)
			if msg != "skip" && msg != "offline" {
				if msg == "ok" {
					delete(failures, cur.file)
				} else {
					failures[cur.file] = failures[cur.file].fail(time.Now())
					if record(join(app, "errors.tsv"), cur, msg, time.Now()) != nil {
						msg = "SD1 write error"
					}
					if msg == "fetch failed" || msg == "engine missing" {
						wait = time.Now().Add(time.Minute)
					}
				}
				save()
				// Update artwork counts from this scan without resetting the stable-file timer.
				if sd == "MOUNTED" {
					rep.update(cur, failures)
					if e := cur.frame(old.w); e != nil {
						msg = "Frame cache write failed"
					}
				}
			}
			cur = game{}
		case <-tick.C:
		}
	}
}
