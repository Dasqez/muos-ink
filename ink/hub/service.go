package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"
	"time"
)

type Job struct {
	Game
	State, Message string
	Attempts       int
	After          int64
}
type Progress struct{ n, total, speed int64 }

func nowNano() int64 { return time.Now().UnixNano() }
func reason(e error) string {
	var u *url.Error
	if errors.As(e, &u) {
		return "Network / TLS unavailable"
	}
	return e.Error()
}
func run() {
	os.MkdirAll(tmp, 0700)
	os.MkdirAll(data, 0700)
	src := join(data, "sources.txt")
	if !exists(src) {
		atomic(src, []byte("# One JSON URL or rgsx https://host/api per line\ndemo\nrgsx\n"))
	}
	queue := join(data, "jobs.json")
	db := join(data, "games.json")
	var jobs []Job
	var games []Game
	if exists(queue) && json.Unmarshal([]byte(read(queue)), &jobs) != nil {
		atomic(join(tmp, "hub"), []byte("Invalid jobs.json"))
		return
	}
	if json.Unmarshal([]byte(read(db)), &games) != nil || len(games) == 0 {
		games, _ = catalogMode(true)
	}
	lookup := map[string]Game{}
	export := func() {
		for _, g := range games {
			lookup[g.id()] = g
		}
		publish(games)
	}
	export()
	var active string
	var cancel context.CancelFunc
	var prog Progress
	phase := "Getting"
	phases := make(chan string, 2)
	done := make(chan error, 1)
	updates := make(chan Progress, 2)
	type result struct {
		gs []Game
		e  error
	}
	synced := make(chan result, 1)
	syncing := false
	next := time.Time{}
	msg := "Ready"
	catmsg := "Loading catalogue"
	upmsg := "Select CHECK for releases"
	actions := make(chan string, 1)
	busy := false
	pics := make(chan Game, 1)
	go func() {
		for g := range pics {
			art(g)
		}
	}()
	migrateLocks(jobs)
	pins, closePins := pinSocket()
	defer closePins()
	access := accessUI{note: "A to pair", pins: pins, saved: exists(vaultPath())}
	if access.saved {
		access.note = "Enter PIN to resume"
	}
	access.stop()
	dirty := true
	last := ""
	tick := time.NewTicker(350 * time.Millisecond)
	defer tick.Stop()
	for range tick.C {
		now := time.Now()
		if access.tick(now, jobs) {
			dirty = true
		}
		if now.After(next) && !syncing {
			syncing = true
			catmsg = "Syncing catalogue"
			go func() { g, e := catalog(); synced <- result{g, e} }()
		}
		select {
		case r := <-synced:
			syncing = false
			next = now.Add(24 * time.Hour)
			if r.e != nil {
				catmsg = reason(r.e) + " / cached"
				next = now.Add(15 * time.Minute)
			} else if save(db, r.gs) == nil {
				games = r.gs
				lookup = map[string]Game{}
				export()
				catmsg = fmt.Sprintf("%d games online", len(games))
			} else {
				catmsg = "SD1 write error"
			}
		default:
		}
		select {
		case upmsg = <-actions:
			busy = false
		default:
		}
		select {
		case phase = <-phases:
		case prog = <-updates:
		default:
		}
		select {
		case e := <-done:
			cancel()
			for i := range jobs {
				j := &jobs[i]
				if j.id() != active {
					continue
				}
				if e == nil || errors.Is(e, os.ErrExist) {
					j.State = "Done"
					j.Message = now.Format("02 Jan 15:04")
					if e != nil {
						j.Message = "Already installed"
					}
					atomic(join(tmp, "downloaded"), nil)
					export()
				} else if j.State == "Cancel" {
					os.Remove(join(sd, ".ink", active+".part"))
					j.State = "Cancelled"
				} else if j.State != "Paused" && (errors.Is(e, loginNeeded) || errors.Is(e, blocked)) {
					j.State = "Locked"
					j.Message = reason(e)
					access.note = j.Message
					if errors.Is(e, loginNeeded) && account.Load() != nil {
						j.State = "Queued"
					}
				} else if j.State != "Paused" && (errors.Is(e, denied) || errors.Is(e, forbidden)) {
					j.State = "Error"
					j.Message = reason(e)
				} else if j.State != "Paused" && j.rar() && mounted() && exists(j.archive()) && !errors.Is(e, paused) {
					j.State = "Error"
					j.Message = reason(e)
					if errors.Is(e, choose) {
						j.State = "Choose"
					}
					if errors.Is(e, conflict) {
						j.State = "Conflict"
					}
				} else if j.State != "Paused" {
					j.State = "Retry"
					j.Message = reason(e)
					j.After = now.Unix() + 15
					if !errors.Is(e, paused) {
						j.Attempts++
						j.After += int64(min(300, j.Attempts*20))
						if j.Attempts >= 8 {
							j.State = "Error"
						}
					}
				}
			}
			dirty = true
			active = ""
			prog = Progress{}
			select {
			case <-updates:
			default:
			}
		default:
		}
		entries, _ := os.ReadDir(tmp)
		for _, f := range entries {
			if !strings.HasPrefix(f.Name(), "cmd-") {
				continue
			}
			p := join(tmp, f.Name())
			a := strings.Fields(read(p))
			os.Remove(p)
			if len(a) < 1 {
				continue
			}
			id := ""
			if len(a) > 1 {
				id = a[1]
			}
			g, ok := lookup[id]
			op := a[0]
			switch op {
			case "pair", "logout", "unpair":
				access.command(op)
			case "sync":
				next = time.Time{}
			case "art":
				if ok {
					select {
					case pics <- g:
					default:
					}
				}
			case "check", "install", "restore":
				if busy || active != "" && op != "check" {
					upmsg = "Busy / pause transfers first"
					continue
				}
				busy = true
				upmsg = "Working / keep power on"
				go func() { actions <- update(op, id) }()
			case "add":
				if !ok {
					continue
				}
				found := false
				for i, j := range jobs {
					if j.id() == id {
						found = true
						if j.State == "Cancelled" || j.State == "Error" || j.State == "Done" && !g.present() {
							jobs[i] = Job{Game: g, State: "Queued"}
							dirty = true
						}
					}
				}
				if !found {
					jobs = append(jobs, Job{Game: g, State: "Queued"})
					dirty = true
				}
			case "pause", "resume", "cancel":
				for i := range jobs {
					j := &jobs[i]
					if j.id() != id || j.State == "Done" {
						continue
					}
					if op == "resume" {
						j.State = "Queued"
						j.Attempts = 0
						j.After = 0
						j.Message = ""
					} else {
						j.State = "Paused"
						if op == "cancel" {
							j.State = "Cancelled"
							if id == active {
								j.State = "Cancel"
							} else if mounted() {
								os.Remove(join(sd, ".ink", id+".part"))
							}
						}
						if id == active {
							cancel()
						}
					}
					dirty = true
				}
			}
		}
		if dirty {
			if save(queue, jobs) != nil {
				msg = "SD1 write error"
			} else {
				dirty = false
				msg = "Ready"
			}
		}
		if active == "" && !busy && !dirty {
			for i, j := range jobs {
				if j.State == "Cancel" {
					jobs[i].State = "Cancelled"
					dirty = true
				}
				if j.State != "Queued" && j.State != "Retry" || j.After > now.Unix() {
					continue
				}
				active = j.id()
				phase = "Getting"
				phases = make(chan string, 2)

				ctx, stopTransfer := context.WithCancel(context.Background())
				cancel = stopTransfer
				go func(g Game) {
					defer stopTransfer()
					start := time.Now()
					var initial int64 = -1
					done <- runTransfer(ctx, g, func(n, t int64) {
						if initial < 0 {
							initial = n
						}
						select {
						case updates <- Progress{n, t, int64(float64(n-initial) / max(.1, time.Since(start).Seconds()))}:
						default:
						}
					}, func(s string) { phases <- s })
				}(j.Game)
				break
			}
		}
		var b strings.Builder
		b.WriteString(line(msg, catmsg, upmsg, len(jobs)))
		for _, j := range jobs {
			n, t, v := int64(0), j.Size, int64(0)
			state := j.State
			info := j.Message
			if j.id() == active {
				n, t, v = prog.n, prog.total, prog.speed
				state = phase
				info = "Connecting"
				if phase != "Getting" {
					info = "RAR"
					n = 0
					t = 0
				} else if v > 0 {
					info = fmt.Sprintf("%d KB/s", v/1024)
					if t > 0 {
						info += fmt.Sprintf("  ETA %ds", (t-n)/v)
					}
				}
			}
			b.WriteString(line(j.id(), j.Name, state, n, t, info))
		}
		if s := b.String(); s != last {
			if atomic(join(tmp, "hub"), []byte(s)) == nil {
				last = s
			}
		}
	}
}
