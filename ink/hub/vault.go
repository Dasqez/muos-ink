package main

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"time"

	"golang.org/x/crypto/argon2"
)

const magic = "InkVault1/archive.org/"

func vaultPath() string { return join(data, "archive.vault") }

type savedSession struct {
	User, Signature string
	Until           int64
}

func vaultCipher(pin, salt []byte) (cipher.AEAD, error) {
	key := argon2.IDKey(pin, salt, 3, 64*1024, 1, 32)
	defer clear(key)
	block, e := aes.NewCipher(key)
	if e != nil {
		return nil, e
	}
	return cipher.NewGCMWithRandomNonce(block)
}
func storeSession(s *session, pin []byte) error {
	salt := make([]byte, 16)
	rand.Read(salt)
	a, e := vaultCipher(pin, salt)
	if e != nil {
		return e
	}
	plain, e := json.Marshal(savedSession{s.user, s.sig, s.until.Unix()})
	if e != nil {
		return e
	}
	defer clear(plain)
	header := append([]byte(magic), salt...)
	return atomic(vaultPath(), append(header, a.Seal(nil, nil, plain, header)...))
}
func loadSession(pin []byte) (*session, string) {
	f, e := os.Open(vaultPath())
	if e != nil {
		return nil, "Cannot read vault"
	}
	defer f.Close()
	b, e := io.ReadAll(io.LimitReader(f, 131073))
	n := len(magic) + 16
	if e != nil || len(b) < n+28 || len(b) > 131072 || !bytes.HasPrefix(b, []byte(magic)) {
		return nil, "Damaged vault / X to forget"
	}
	a, e := vaultCipher(pin, b[len(magic):n])
	if e != nil {
		return nil, "Vault unavailable"
	}
	plain, e := a.Open(nil, nil, b[n:], b[:n])
	if e != nil {
		return nil, "Wrong PIN or damaged vault"
	}
	defer clear(plain)
	var v savedSession
	if json.Unmarshal(plain, &v) != nil {
		return nil, "Invalid vault"
	}
	for _, x := range []string{v.User, v.Signature} {
		if x == "" || (&http.Cookie{Name: "value", Value: x}).Valid() != nil {
			return nil, "Invalid session"
		}
	}
	return &session{v.User, v.Signature, time.Unix(v.Until, 0)}, "Unlocked"
}

// Only the local UI sends PINs. No command file, argv or log carries them.
func pinSocket() (<-chan []byte, func()) {
	path := join(tmp, "vault.sock")
	os.Remove(path)
	c, e := net.ListenUnixgram("unixgram", &net.UnixAddr{Name: path, Net: "unixgram"})
	if e != nil {
		return nil, func() {}
	}
	if os.Chmod(path, 0600) != nil {
		c.Close()
		os.Remove(path)
		return nil, func() {}
	}
	ch := make(chan []byte, 1)
	go func() {
		defer close(ch)
		for {
			b := make([]byte, 16)
			n, _, e := c.ReadFromUnix(b)
			if e != nil {
				return
			}
			if n == 9 {
				select {
				case ch <- b[:n]:
					continue
				default:
				}
			}
			clear(b)
		}
	}()
	return ch, func() { c.Close(); os.Remove(path) }
}

func (a *accessUI) forget() {
	account.Store(nil)
	a.saved = false
	a.retry = time.Time{}
	a.fails = 0
	if e := os.Remove(vaultPath()); e != nil && !os.IsNotExist(e) {
		a.note = "Delete failed / check SD"
		a.saved = true
		return
	}
	a.note = "Signed out / vault cleared"
}
func (a *accessUI) pin(b []byte, now time.Time, jobs []Job) bool {
	defer clear(b)
	if len(b) != 9 || a.p != nil || now.Before(a.retry) {
		return false
	}
	for _, d := range b[1:] {
		if d < '0' || d > '9' {
			return false
		}
	}
	s := account.Load()
	if b[0] == 'S' && s != nil && !a.saved && s.until.After(now) {
		if storeSession(s, b[1:]) != nil {
			a.note = "Save failed / check SD"
			return false
		}
		a.saved = true
		a.note = "Session saved"
		return false
	}
	if b[0] != 'U' || s != nil || !a.saved {
		return false
	}
	s, a.note = loadSession(b[1:])
	if s == nil {
		a.fails++
		if a.fails >= 3 {
			a.retry = now.Add(time.Duration(5<<min(a.fails-3, 6)) * time.Second)
		}
		return false
	}
	if !s.until.After(now) {
		a.expire()
		return false
	}
	a.fails = 0
	account.Store(s)
	return unlock(jobs)
}
func (a *accessUI) expire() {
	a.forget()
	if !a.saved {
		a.note = "Session expired / new QR"
	}
}
func (a *accessUI) status(now time.Time) (string, string) {
	if s := account.Load(); s != nil {
		end := s.until
		mode := "memory"
		if a.saved {
			mode = "saved"
		} else if a.ramEnd.Before(end) && !a.ramEnd.IsZero() {
			end = a.ramEnd
		}
		left := end.Sub(now)
		state := fmt.Sprintf("Session / %d min left", int(left.Minutes())+1)
		if left >= 24*time.Hour {
			state = fmt.Sprintf("Session / %dd %dh left", int(left.Hours())/24, int(left.Hours())%24)
		}
		return state, mode
	}
	if a.saved {
		if now.Before(a.retry) {
			return fmt.Sprintf("Locked / wait %ds", int(a.retry.Sub(now).Seconds())+1), "wait"
		}
		return "Vault locked", "locked"
	}
	return "Signed out", "empty"
}
