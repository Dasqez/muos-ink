package main

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"fmt"
	qr "github.com/skip2/go-qrcode"
	"io"
	"log"
	"math/big"
	"net"
	"net/http"
	"os"
	"strings"
	syncatomic "sync/atomic"
	"time"
)

const formPage = `<!doctype html><html lang="en"><meta charset=utf-8><meta name="viewport" content="width=device-width, initial-scale=1"><title>Ink Library</title>
<style>body{background:#181a19;color:#ece9d9;font:17px monospace;max-width:28em;margin:6vh auto;padding:18px}h1{font: bold 32px Georgia;border-bottom:2px solid;padding-bottom:12px}input,button{box-sizing:border-box;width:100%;margin:8px 0 18px;font:inherit;min-height:48px;padding:8px;border:2px solid;border-radius:0;color:inherit;background:transparent}button{color:#181a19;background:#9da7a2;font-weight:bold}@media(prefers-color-scheme:light){body{background:#f6f3e9;color:#181a19}}</style>
INK LIBRARY / LOCAL PAIRING<h1>Archive.org</h1><p>First compare the certificate SHA-256 fingerprint with your console. Stop if it differs or is unavailable.</p><p>Your console forwards these details to Archive.org. Session only. Up to 8 hours in RAM, or save with a PIN on the console for up to 30 days.</p><form method=post autocomplete=off><label>Email<input type=email name=email required></label><label>Password<input type=password name=password required></label><button>Sign in on console</button></form></html>`

type resultAuth struct {
	s    *session
	note string
}
type pair struct {
	srv         *http.Server
	end         time.Time
	result      chan resultAuth
	fp          string
	once        syncatomic.Bool
	addr, route string
}

func (p *pair) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	// Keep the POST Origin while excluding the one-time pairing path from Referer.
	w.Header().Set("Referrer-Policy", "strict-origin")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; frame-ancestors 'none'; form-action 'self'; base-uri 'none'")
	if r.TLS == nil || r.Host != p.addr || r.URL.Path != p.route || r.URL.RawQuery != "" || time.Now().After(p.end) {
		http.NotFound(w, r)
		return
	}
	if r.Method == "GET" {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		io.WriteString(w, formPage)
		return
	}
	if r.Method != "POST" || r.Header.Get("Origin") != "https://"+p.addr || !strings.HasPrefix(r.Header.Get("Content-Type"), "application/x-www-form-urlencoded") {
		http.Error(w, "Invalid request", 403)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	if r.ParseForm() != nil || r.PostForm.Get("email") == "" || r.PostForm.Get("password") == "" || !p.once.CompareAndSwap(false, true) {
		http.Error(w, "Scan a fresh code", 400)
		return
	}
	s, note := signIn(r.Context(), r.PostForm.Get("email"), r.PostForm.Get("password"), nil)
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprint(w, note, ". Check your console. Close this tab.")
	p.result <- resultAuth{s, note}
}
func lan() net.IP {
	addrs, _ := net.InterfaceAddrs()
	for _, a := range addrs {
		if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil && n.IP.IsPrivate() {
			return n.IP
		}
	}
	return nil
}
func startPair(ip net.IP) (*pair, error) {
	if ip == nil {
		return nil, fmt.Errorf("Connect to Wi-Fi")
	}
	key, e := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if e != nil {
		return nil, e
	}
	now := time.Now()
	cert := &x509.Certificate{SerialNumber: big.NewInt(now.UnixNano()), NotBefore: now.Add(-time.Hour), NotAfter: now.Add(time.Hour), IPAddresses: []net.IP{ip}, KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
	der, e := x509.CreateCertificate(rand.Reader, cert, cert, &key.PublicKey, key)
	if e != nil {
		return nil, e
	}
	l, e := net.ListenTCP("tcp4", &net.TCPAddr{IP: ip})
	if e != nil {
		return nil, e
	}
	nonce := make([]byte, 20)
	rand.Read(nonce)
	p := &pair{end: now.Add(3 * time.Minute), result: make(chan resultAuth, 1), addr: l.Addr().String(), route: "/" + hex.EncodeToString(nonce), fp: fmt.Sprintf("%X", sha256.Sum256(der))}
	b, e := qr.Encode("https://"+p.addr+p.route, qr.Medium, -4)
	if e == nil {
		e = atomic(join(tmp, "pair.png"), b)
	}
	if e != nil {
		l.Close()
		return nil, e
	}
	p.srv = &http.Server{Handler: p, ReadTimeout: 12 * time.Second, WriteTimeout: 35 * time.Second, IdleTimeout: 5 * time.Second, MaxHeaderBytes: 8192, ErrorLog: log.New(io.Discard, "", 0)}
	cfg := &tls.Config{MinVersion: tls.VersionTLS12, Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: key}}}
	go p.srv.Serve(tls.NewListener(l, cfg))
	return p, nil
}

type accessUI struct {
	saved         bool
	fails         int
	retry, ramEnd time.Time
	pins          <-chan []byte
	p             *pair
	note, last    string
}

func (a *accessUI) stop() {
	if a.p != nil {
		srv := a.p.srv
		a.p = nil
		go func() {
			ctx, c := context.WithTimeout(context.Background(), time.Second)
			defer c()
			srv.Shutdown(ctx)
			srv.Close()
		}()
	}
	os.Remove(join(tmp, "pair.png"))
}
func (a *accessUI) command(op string) {
	a.stop()
	switch op {
	case "logout":
		a.forget()
	case "pair":
		if a.saved || account.Load() != nil {
			a.note = "Sign out before pairing"
			return
		}
		p, e := startPair(lan())
		if e != nil {
			a.note = "Pairing failed / check Wi-Fi"
			return
		}
		a.p = p
		a.note = "Scan QR / check certificate"
	default:
		if account.Load() == nil && !a.saved {
			a.note = "Pairing closed"
		}
	}
}
func (a *accessUI) tick(now time.Time, jobs []Job) bool {
	changed := false
	select {
	case b, ok := <-a.pins:
		if ok {
			changed = a.pin(b, now, jobs)
		} else {
			a.pins = nil
		}
	default:
	}
	if p := a.p; p != nil {
		if now.After(p.end) {
			a.stop()
			a.note = "Pairing timed out"
		} else {
			select {
			case r := <-p.result:
				a.stop()
				a.note = r.note
				if r.s != nil {
					a.ramEnd = now.Add(8 * time.Hour)
					account.Store(r.s)
					changed = unlock(jobs)
				}
			default:
			}
		}
	}
	if s := account.Load(); s != nil && (!s.until.After(now) || (!a.saved && !a.ramEnd.IsZero() && !now.Before(a.ramEnd))) {
		a.expire()
	}
	state, mode := a.status(now)
	if a.pins == nil && a.p == nil && (mode == "memory" || mode == "locked") {
		mode = "error"
		a.note = "PIN service unavailable"
	}
	fp := ""
	if a.p != nil {
		fp = a.p.fp
		state = fmt.Sprintf("QR / %ds", int(a.p.end.Sub(now).Seconds()))
	}
	out := state + "\t" + a.note + "\t" + fp + "\t" + mode
	if out != a.last && atomic(join(tmp, "auth"), []byte(out)) == nil {
		a.last = out
	}
	return changed
}
