package main

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"github.com/nwaples/rardecode/v2"
	"io"
	"os"
	"path"
	"strings"
)

func (g Game) rar() bool       { return strings.EqualFold(path.Ext(g.File), ".rar") }
func (g Game) archive() string { return join(sd, ".ink", g.id()+".rar") }
func (g Game) installed() string {
	if g.rar() {
		return read(g.archive() + ".rom")
	}
	return g.File
}
func (g Game) present() bool {
	n := g.installed()
	return safe(n) && exists(join(sd, "ROMS", g.System, n))
}

var choose = errors.New("Multiple ROMs / select manually")
var conflict = errors.New("File conflict / RAR kept")
var invalidRAR = errors.New("Invalid or unsupported RAR")

type interruptReader struct {
	ctx context.Context
	r   io.Reader
}

func (c interruptReader) Read(b []byte) (int, error) {
	if e := c.ctx.Err(); e != nil {
		return 0, e
	}
	return c.r.Read(b)
}
func extract(ctx context.Context, g Game, phase func(string)) (err error) {
	defer func() {
		if recover() != nil {
			err = invalidRAR
		}
	}()
	phase("Extracting")
	src := g.archive()
	st, e := os.Lstat(src)
	if e != nil || !st.Mode().IsRegular() || g.Size > 0 && st.Size() != g.Size {
		return invalidRAR
	}
	f, e := os.Open(src)
	if e != nil {
		return e
	}
	defer f.Close()
	if g.SHA256 != "" {
		if !strings.EqualFold(hash(interruptReader{ctx, f}), g.SHA256) {
			return invalidRAR
		}
		if _, e = f.Seek(0, 0); e != nil {
			return e
		}
	}
	r, e := rardecode.NewReader(interruptReader{ctx, f}, rardecode.MaxDictionarySize(64<<20))
	if e != nil {
		return invalidRAR
	}
	var name, sum string
	var size, total int64
	tmpfile := src + ".extract"
	defer os.Remove(tmpfile)
	for i := 0; ; i++ {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		h, e := r.Next()
		if e == io.EOF {
			break
		}
		if e != nil || i >= 256 || h.Encrypted || h.HeaderEncrypted || h.LinkType != 0 || h.UnKnownSize || h.UnPackedSize < 0 || h.UnPackedSize > (4<<30)-1 {
			return invalidRAR
		}
		total += h.UnPackedSize
		if total > 4<<30 {
			return invalidRAR
		}
		raw := strings.TrimSuffix(h.Name, "/")
		if strings.ContainsAny(raw, "\\:") || strings.HasPrefix(raw, "/") || path.Clean(raw) != raw || raw == ".." || strings.HasPrefix(raw, "../") {
			return invalidRAR
		}
		if h.IsDir {
			continue
		}
		if !h.Mode().IsRegular() {
			return invalidRAR
		}
		n := path.Base(raw)
		ext := strings.ToLower(path.Ext(n))
		if !gameExt.MatchString(n) || ext == ".rar" || ext == ".7z" || ext == ".zip" {
			continue
		}
		if name != "" {
			return choose
		}
		if !safe(n) || h.UnPackedSize == 0 {
			return invalidRAR
		}
		if !mounted() || !room(sd, h.UnPackedSize) {
			return paused
		}
		name = n
		size = h.UnPackedSize
		if e = os.Remove(tmpfile); e != nil && !os.IsNotExist(e) {
			return e
		}
		out, e := os.OpenFile(tmpfile, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
		if e != nil {
			return e
		}
		digest := sha256.New()
		written, e := io.Copy(io.MultiWriter(out, digest), io.LimitReader(interruptReader{ctx, r}, size+1))
		if e == nil {
			e = out.Sync()
		}
		ce := out.Close()
		if e != nil || ce != nil || written != size {
			return invalidRAR
		}
		sum = fmt.Sprintf("%x", digest.Sum(nil))
	}
	if name == "" {
		return errors.New("No supported ROM / RAR kept")
	}
	phase("Verifying")
	if !mounted() {
		return paused
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if code(g.System) == "N64" || strings.EqualFold(g.System, "N64") {
		ext := strings.ToLower(path.Ext(name))
		if ext != ".z64" && ext != ".v64" && ext != ".n64" {
			return invalidRAR
		}
		t, e := os.Open(tmpfile)
		if e != nil {
			return e
		}
		var b [4]byte
		_, e = io.ReadFull(t, b[:])
		t.Close()
		if e != nil {
			return invalidRAR
		}
		switch string(b[:]) {
		case "\x80\x37\x12\x40", "\x37\x80\x40\x12", "\x40\x12\x37\x80":
		default:
			return invalidRAR
		}
	}
	verify := func(p string) bool {
		st, e := os.Lstat(p)
		if e != nil || !st.Mode().IsRegular() || st.Size() != size {
			return false
		}
		v, e := os.Open(p)
		if e != nil {
			return false
		}
		defer v.Close()
		return hash(interruptReader{ctx, v}) == sum
	}
	if !verify(tmpfile) {
		return errors.New("Verification failed / RAR kept")
	}
	dst := join(sd, "ROMS", g.System, name)
	if ctx.Err() != nil {
		return ctx.Err()
	}
	duplicate := false
	if e = installNew(tmpfile, dst); e != nil {
		if !exists(dst) {
			return e
		}
		if !verify(dst) {
			return conflict
		}
		duplicate = true
	}
	if !mounted() {
		return paused
	}
	if e = atomic(src+".rom", []byte(name)); e != nil {
		return e
	}
	f.Close()
	if e = os.Remove(src); e != nil {
		return errors.New("ROM saved / RAR retained")
	}
	if duplicate {
		return os.ErrExist
	}
	return nil
}
