package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

type Asset struct{ Name, Digest, Browser_download_url, Version, Repo string }
type Release struct {
	Tag_name, Body string
	Assets         []Asset
}

var invalid = errors.New("Untrusted package or invalid path")
var repos = []string{"Dasqez/muos-ink", "saitamasahil/scrappy"}

func newer(a, b string) bool {
	var x, y, z, i, j, k int
	if n, _ := fmt.Sscanf(strings.TrimLeft(a, "vV"), "%d.%d.%d", &x, &y, &z); n != 3 {
		return false
	}
	fmt.Sscanf(strings.TrimLeft(b, "vV"), "%d.%d.%d", &i, &j, &k)
	return x > i || x == i && (y > j || y == j && z > k)
}
func check() error {
	var lines strings.Builder
	assets := map[string]Asset{}
	for i, repo := range repos {
		b, e := fetch("https://api.github.com/repos/"+repo+"/releases/latest", 2<<20)
		if e != nil {
			return e
		}
		var r Release
		if json.Unmarshal(b, &r) != nil {
			return invalid
		}
		local := first(strings.TrimSpace(read(join(data, fmt.Sprint("installed", i)))), []string{"4.8.1", "8.0.8"}[i])
		for _, a := range r.Assets {
			key := ""
			switch {
			case i == 0 && strings.HasPrefix(a.Name, "Ink-Tools-") && strings.HasSuffix(a.Name, ".zip"):
				key = "Tools"
			case i == 0 && a.Name == "Sage-Ink.muxthm":
				key = "Sage"
			case i == 0 && a.Name == "Monochrome-Paper.muxthm":
				key = "Paper"
			case i == 1 && strings.HasSuffix(a.Name, ".muxapp") && !strings.Contains(a.Name, "update"):
				key = "Scrappy"
			}
			if key == "" {
				continue
			}
			a.Version = r.Tag_name
			a.Repo = repo
			status := "Current / local " + local
			if key == "Sage" || key == "Paper" {
				status = "Theme files"
			} else if newer(a.Version, local) {
				status = "Update from " + local
			}
			lines.WriteString(line(key, map[string]string{"Sage": "Sage Ink", "Paper": "Monochrome Paper", "Tools": "Ink Tools", "Scrappy": "Scrappy"}[key], a.Version, status+"   "+r.Body))
			assets[key] = a
		}
	}
	b, e := fetch("https://muos.dev/release/current", 2<<20)
	fw := "Unavailable"
	if e == nil {
		if m := regexp.MustCompile("/release/current/([0-9]{4}_[0-9]+)").FindSubmatch(b); len(m) > 1 {
			fw = strings.ReplaceAll(string(m[1]), "_", ".")
		}
	}
	lines.WriteString(line("OS", "muOS / official", fw, "Manual only / check device and backup before flashing"))
	if e = save(join(data, "assets.json"), assets); e != nil {
		return e
	}
	return atomic(join(data, "versions"), []byte(lines.String()))
}
func target(key, n string) string {
	if !filepath.IsLocal(n) || strings.ContainsAny(n, "\\:") || strings.Contains(n, "..") || strings.Contains(n, "//") {
		return ""
	}
	if key == "Sage" || key == "Paper" {
		name := map[string]string{"Sage": "Sage Ink", "Paper": "Monochrome Paper"}[key]
		return "theme/" + name + "/" + n
	}
	if key == "Scrappy" && strings.HasPrefix(n, "Scrappy/") && !strings.HasSuffix(n, ".ini") {
		return "application/" + n
	}
	if key == "Tools" {
		for _, app := range []string{"Index", "Monitor", "Library", "Downloads", "Updater"} {
			if strings.HasPrefix(n, "MUOS/application/Ink "+app+"/") {
				return strings.TrimPrefix(n, "MUOS/")
			}
		}
		for _, event := range []string{"startup", "awake", "network_connect"} {
			p := "hook/" + event + "/ink-v4.sh"
			if n == "Optional-Autostart/MUOS/"+p && exists(join(base, p)) {
				return p
			}
		}
	}
	return ""
}

type change struct {
	Path string
	Old  bool
}

func replace(root *os.Root, src, dst string) error {
	if e := root.MkdirAll(filepath.Dir(dst), 0755); e != nil {
		return e
	}
	if runtime.GOOS == "windows" {
		return os.Rename(join(root.Name(), src), join(root.Name(), dst))
	}
	return root.Rename(src, dst)
}
func rollback(root *os.Root) error {
	var list []change
	b, e := root.ReadFile("InkData/backup.json")
	if e != nil {
		return e
	}
	if json.Unmarshal(b, &list) != nil {
		return invalid
	}
	for _, c := range list {
		if c.Old {
			p := "InkData/old/" + c.Path
			if _, e = root.Stat(p); e == nil {
				if e = replace(root, p, c.Path); e != nil {
					return e
				}
			}
		} else if e = root.Remove(c.Path); e != nil && !os.IsNotExist(e) {
			return e
		}
	}
	return root.Remove("InkData/backup.json")
}
func deploy(key string, b []byte) error {
	z, e := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if e != nil {
		return e
	}
	root, e := os.OpenRoot(base)
	if e != nil {
		return e
	}
	defer root.Close()
	if !room(base, 256<<20) {
		return errors.New("Low space on SD1")
	}
	var list []change
	stage := func(p string, r io.Reader) error {
		if !filepath.IsLocal(p) {
			return invalid
		}
		dst := "InkData/new/" + p
		if e := root.MkdirAll(filepath.Dir(dst), 0755); e != nil {
			return e
		}
		f, e := root.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0755)
		if e != nil {
			return e
		}
		_, e = io.Copy(f, r)
		c := f.Close()
		if e != nil {
			return e
		}
		if c != nil {
			return c
		}
		s, e := root.Lstat(p)
		if e != nil && !os.IsNotExist(e) {
			return e
		}
		if s != nil && !s.Mode().IsRegular() {
			return invalid
		}
		list = append(list, change{p, e == nil})
		return nil
	}
	if exists(join(data, "pending")) {
		return errors.New("Restore incomplete install first")
	}
	if e = root.RemoveAll("InkData/new"); e != nil {
		return e
	}
	defer root.RemoveAll("InkData/new")
	{
		var total uint64
		for _, f := range z.File {
			if f.FileInfo().IsDir() {
				continue
			}
			p := target(key, f.Name)
			if p == "" {
				continue
			}
			if !f.Mode().IsRegular() || f.UncompressedSize64 > 96<<20 {
				return invalid
			}
			total += f.UncompressedSize64
			if total > 256<<20 {
				return invalid
			}
			r, e := f.Open()
			if e != nil {
				return e
			}
			e = stage(p, r)
			r.Close()
			if e != nil {
				return e
			}
		}
	}
	if len(list) == 0 {
		return invalid
	}
	if e = root.RemoveAll("InkData/old"); e != nil {
		return e
	}
	if e = save(join(data, "backup.json"), list); e != nil {
		return e
	}
	if e = atomic(join(data, "pending"), nil); e != nil {
		return e
	}
	for _, c := range list {
		if c.Old {
			e = replace(root, c.Path, "InkData/old/"+c.Path)
		}
		if e == nil {
			e = replace(root, "InkData/new/"+c.Path, c.Path)
		}
		if e != nil {
			return e
		}
	}
	return root.Remove("InkData/pending")
}
func update(op, key string) string {
	if op == "check" {
		if e := check(); e != nil {
			return reason(e)
		}
		return "Checked / A to install selected package"
	}
	if op == "restore" {
		root, e := os.OpenRoot(base)
		if e != nil {
			return reason(e)
		}
		defer root.Close()
		if e = rollback(root); e != nil {
			return "No usable backup / " + reason(e)
		}
		root.Remove("InkData/pending")
		root.Remove("InkData/installed0")
		root.Remove("InkData/installed1")
		return "Restored / reboot now"
	}
	if key == "OS" {
		return "Manual only / muos.dev/release/current"
	}
	var m map[string]Asset
	json.Unmarshal([]byte(read(join(data, "assets.json"))), &m)
	a := m[key]
	i := 0
	if key == "Scrappy" {
		i = 1
	}
	p := join(data, fmt.Sprint("installed", i))
	if key == "Tools" || key == "Scrappy" {
		if !newer(a.Version, first(strings.TrimSpace(read(p)), []string{"4.8.1", "8.0.8"}[i])) {
			return "Already current or newer"
		}
	}
	if !strings.HasPrefix(a.Browser_download_url, "https://github.com/"+repos[i]+"/releases/download/") || !strings.HasPrefix(a.Digest, "sha256:") {
		return "Missing verified release"
	}
	b, e := fetch(a.Browser_download_url, 90<<20)
	if e != nil {
		return reason(e)
	}
	if "sha256:"+hash(bytes.NewReader(b)) != a.Digest {
		return "Checksum mismatch"
	}
	if e = deploy(key, b); e != nil {
		return reason(e)
	}
	if key == "Tools" || key == "Scrappy" {
		atomic(p, []byte(a.Version))
	}
	return "Installed / reboot now"
}
