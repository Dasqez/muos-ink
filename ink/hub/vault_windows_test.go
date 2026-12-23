package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
	"time"
)

func TestVaultReboot(t *testing.T) {
	setup(t)
	defer account.Store(nil)
	now := time.Now()
	s := &session{"demo-user", "dummy-secret", now.Add(24 * time.Hour)}
	account.Store(s)
	a := accessUI{pins: make(chan []byte)}
	a.pin([]byte("S123"), now, nil)
	if exists(vaultPath()) {
		t.Fatal("invalid length")
	}
	a.pin([]byte("S12348376"), now, nil)
	b, e := os.ReadFile(vaultPath())
	if e != nil || !a.saved {
		t.Fatal("save")
	}
	for _, v := range []string{s.user, s.sig, "12348376"} {
		if bytes.Contains(b, []byte(v)) {
			t.Fatal("disclosure")
		}
	}
	account.Store(nil)
	ch := make(chan []byte, 1)
	a = accessUI{saved: exists(vaultPath()), pins: ch}
	jobs := []Job{{Game: Game{URL: "https://archive.org/download/demo/a"}, State: "Locked"}}
	for i := 0; i < 3; i++ {
		ch <- []byte("U00000000")
		if a.tick(now, jobs) || account.Load() != nil {
			t.Fatal("wrong pin")
		}
	}
	if !strings.Contains(read(join(tmp, "auth")), "wait") {
		t.Fatal("cooldown")
	}
	ch <- []byte("U12348376")
	if a.tick(now, jobs) {
		t.Fatal("cooldown bypass")
	}
	ch <- []byte("U12348376")
	if !a.tick(now.Add(time.Minute), jobs) || account.Load() == nil || account.Load().sig != s.sig || jobs[0].State != "Queued" {
		t.Fatal("restore")
	}
	if strings.Contains(read(join(tmp, "auth")), s.sig) {
		t.Fatal("status leak")
	}
	a.tick(now.Add(25*time.Hour), jobs)
	if account.Load() != nil || exists(vaultPath()) {
		t.Fatal("expiry")
	}
	if storeSession(s, []byte("12348376")) != nil {
		t.Fatal("resave")
	}
	c, _ := os.ReadFile(vaultPath())
	if bytes.Equal(b, c) {
		t.Fatal("reused ciphertext")
	}
	c[len(c)-1] ^= 1
	if atomic(vaultPath(), c) != nil {
		t.Fatal("fixture")
	}
	if v, _ := loadSession([]byte("12348376")); v != nil {
		t.Fatal("tampering")
	}
	a.command("logout")
	if exists(vaultPath()) || a.saved {
		t.Fatal("forget")
	}
}
func TestVaultWriteErrorAndRam(t *testing.T) {
	setup(t)
	defer account.Store(nil)
	now := time.Now()
	account.Store(&session{"demo", "dummy", now.Add(24 * time.Hour)})
	a := accessUI{ramEnd: now.Add(8 * time.Hour)}
	data = join(data, "missing")
	a.pin([]byte("S12348376"), now, nil)
	if a.saved || account.Load() == nil || !strings.Contains(a.note, "failed") {
		t.Fatal("write error")
	}
	a.tick(now.Add(9*time.Hour), nil)
	if account.Load() != nil {
		t.Fatal("ram expiry")
	}
}
