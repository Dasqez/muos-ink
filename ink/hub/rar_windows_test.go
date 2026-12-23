package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func fixture(names ...string) []byte {
	var b bytes.Buffer
	b.WriteString("Rar!\x1a\x07\x00")
	le := binary.LittleEndian
	head := func(h []byte) {
		le.PutUint16(h[5:], uint16(len(h)))
		le.PutUint16(h, uint16(crc32.ChecksumIEEE(h[2:])))
		b.Write(h)
	}
	h := make([]byte, 13)
	h[2] = 0x73
	head(h)
	for _, n := range names {
		payload := []byte("\x80\x37\x12\x40TestOnly")
		h = make([]byte, 32)
		h[2] = 0x74
		le.PutUint16(h[3:], 0x8000)
		le.PutUint32(h[7:], uint32(len(payload)))
		le.PutUint32(h[11:], uint32(len(payload)))
		h[15] = 2
		le.PutUint32(h[16:], crc32.ChecksumIEEE(payload))
		h[24] = 20
		h[25] = 0x30
		le.PutUint16(h[26:], uint16(len(n)))
		h[28] = 32
		head(append(h, n...))
		b.Write(payload)
	}
	head([]byte{0, 0, 0x7b, 0, 0, 0, 0})
	return b.Bytes()
}
func TestRAR(t *testing.T) {
	for _, mode := range []string{"ok", "crc", "multiple", "identical", "conflict", "path", "cancel", "space", "empty", "gba", "v64", "n64"} {
		t.Run(mode, func(t *testing.T) {
			setup(t)
			system := "N64"
			ext := "z64"
			if mode == "gba" {
				system = "GBA"
				ext = "gba"
			} else if mode == "v64" || mode == "n64" {
				ext = mode
			}
			name := "Sample." + ext
			b := fixture("notes.txt", "games/"+name)
			switch mode {
			case "crc":
				b[len(b)-8] ^= 1
			case "multiple":
				b = fixture(name, "other.n64")
			case "path":
				b = fixture("../" + name)
			case "empty":
				b = fixture("info.txt")
			}
			calls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls++; w.Write(b) }))
			defer server.Close()
			g := Game{URL: server.URL, File: "demo.RAR", System: system, Size: int64(len(b))}
			dst := join(sd, "ROMS", system, name)
			payload := "\x80\x37\x12\x40TestOnly"
			if mode == "identical" || mode == "conflict" {
				os.MkdirAll(join(sd, "ROMS", system), 0755)
				if mode == "conflict" {
					payload = "keep"
				}
				atomic(dst, []byte(payload))
			}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			var stages []string
			e := runTransfer(ctx, g, func(int64, int64) {}, func(s string) {
				stages = append(stages, s)
				if mode == "cancel" {
					cancel()
				}
				if mode == "space" {
					space = false
				}
			})
			if mode == "cancel" || mode == "space" {
				if e == nil || !exists(g.archive()) || exists(dst) {
					t.Fatal(e)
				}
				space = true
				e = transfer(context.Background(), g, func(int64, int64) {})
			}
			if calls != 1 {
				t.Fatal(calls)
			}
			switch mode {
			case "crc", "multiple", "path", "conflict", "empty":
				if e == nil || !exists(g.archive()) || exists(g.archive()+".extract") || mode == "multiple" && !errors.Is(e, choose) || mode == "conflict" && (read(dst) != "keep" || !errors.Is(e, conflict)) || mode != "conflict" && exists(dst) {
					t.Fatal(e)
				}
			default:
				if mode == "identical" && !errors.Is(e, os.ErrExist) || mode != "identical" && e != nil || read(dst) != payload || exists(g.archive()) || !g.present() {
					t.Fatal(e, stages)
				}
				if mode == "ok" && strings.Join(stages, ",") != "Extracting,Verifying" {
					t.Fatal(stages)
				}
			}
		})
	}
}
