package main

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	p "path/filepath"
	"sort"
	"strings"
	"time"
)

var join = p.Join
var roms = "/mnt/sdcard/ROMS"
var cat = "/mnt/mmc/MUOS/info/catalogue"
var app = "/mnt/mmc/MUOS/application/Ink Index"
var scraper = "/mnt/mmc/MUOS/application/Scrappy/.scrappy"
var alias = map[string]string{}

type platform struct{ key, name string }

var systems = map[string]platform{
	"GB": {"gb", "Nintendo Game Boy"}, "GBC": {"gbc", "Nintendo Game Boy Color"}, "GBA": {"gba", "Nintendo Game Boy Advance"},
	"NES": {"nes", "Nintendo NES - Famicom"}, "SNES": {"snes", "Nintendo SNES - SFC"}, "N64": {"n64", "Nintendo N64"},
	"NDS": {"nds", "Nintendo DS"}, "PS1": {"psx", "Sony Playstation"}, "PSP": {"psp", "Sony Playstation Portable"},
	"MCD": {"segacd", "Sega Mega CD - Sega CD"}, "MD": {"megadrive", "Sega Mega Drive - Genesis"}, "DC": {"dreamcast", "Sega Dreamcast"}, "MAME": {"arcade", "Arcade"},
	"NEOGEO": {"neogeo", "SNK Neo Geo"}, "PICO8": {"pico8", "PICO-8"}, "PORTS": {"ports", "External - Ports"}}

func load() error {
	b, e := os.ReadFile(join(app, "aliases.txt"))
	if e != nil {
		return e
	}
	for _, line := range strings.Split(string(b), "\n") {
		a, k, ok := strings.Cut(strings.TrimSpace(line), "|")
		if ok {
			if _, ok := systems[k]; ok {
				alias[strings.ToLower(a)] = k
			}
		}
	}
	if len(alias) == 0 {
		return fmt.Errorf("no aliases")
	}
	return nil
}
func exists(f string) bool { _, e := os.Stat(f); return e == nil }
func put(f string, b []byte, keep bool) error {
	if keep && exists(f) {
		return nil
	}
	if old, e := os.ReadFile(f); e == nil && bytes.Equal(old, b) {
		return nil
	}
	if e := os.MkdirAll(p.Dir(f), 0755); e != nil {
		return e
	}
	tmp, e := os.CreateTemp(p.Dir(f), ".ink-*")
	if e != nil {
		return e
	}
	defer os.Remove(tmp.Name())
	_, e = tmp.Write(b)
	ec := tmp.Close()
	if e != nil {
		return e
	}
	if ec != nil {
		return ec
	}
	if keep && exists(f) {
		return nil
	}
	return os.Rename(tmp.Name(), f)
}

type game struct {
	file, sys   string
	size, mtime int64
}

func (g game) valid() bool {
	fi, e := os.Stat(g.file)
	return e == nil && fi.Size() == g.size && fi.ModTime().UnixNano() == g.mtime
}
func (g game) dest(kind string) string {
	base := p.Base(g.file)
	return join(cat, systems[g.sys].name, kind, strings.TrimSuffix(base, p.Ext(base))+".png")
}
func (g game) missing() bool { return !exists(g.dest("box")) || !exists(g.dest("preview")) }

type folder struct {
	name, sys string
	count     int
}
type library struct {
	dirs  []folder
	games []game
	w     string
}

func scan() (library, error) {
	var l library
	b, e := os.ReadFile(join(cat, "Folder.ini"))
	if e != nil {
		return l, e
	}
	for _, w := range []string{"640", "720"} {
		if strings.Contains(string(b), "FOLDER=InkV3_"+w) {
			l.w = w
		}
	}
	if l.w == "" {
		return l, fmt.Errorf("Ink layout missing")
	}
	ds, e := os.ReadDir(roms)
	if e != nil {
		return l, e
	}
	for _, d := range ds {
		if !d.IsDir() || strings.HasPrefix(d.Name(), ".") {
			continue
		}
		k := alias[strings.ToLower(d.Name())]
		if k == "" {
			compact := strings.NewReplacer(" ", "", "-", "", "_", "", "(", "", ")", "", "[", "", "]", "").Replace(strings.ToLower(d.Name()))
			switch compact {
			case "segamegacd", "segamegacdsegacd", "segacd", "megacd", "megacdsegacd", "segacdmegacd", "segacdsegamegacd":
				k = "MCD"
			}
		}
		f := folder{d.Name(), k, 0}
		if k != "" {
			e = p.WalkDir(join(roms, f.name), func(file string, de fs.DirEntry, err error) error {
				if err != nil {
					return err
				}
				if strings.HasPrefix(de.Name(), ".") {
					if de.IsDir() {
						return fs.SkipDir
					}
					return nil
				}
				if !de.Type().IsRegular() {
					return nil
				}
				ext := strings.ToLower(p.Ext(file))
				if ext == "" || (!strings.Contains(" .gb .gbc .gba .nes .fds .sfc .smc .z64 .v64 .n64 .nds .iso .cso .chd .pbp .cue .m3u .md .gen .smd .gdi .cdi .zip .7z .neo .p8 .sh .unf .unif .dsi .32x .sms .gg .ngp .ngc .a26 .a78 .pce .ws .wsc ", " "+ext+" ") && !strings.HasSuffix(strings.ToLower(file), ".p8.png")) {
					return nil
				}
				i, err := de.Info()
				if err != nil {
					return err
				}
				if i.Size() == 0 {
					return nil
				}
				f.count++
				if ext != ".sh" {
					l.games = append(l.games, game{file, k, i.Size(), i.ModTime().UnixNano()})
				}
				return nil
			})
			if e != nil {
				return l, e
			}
		}
		l.dirs = append(l.dirs, f)
	}
	sort.Slice(l.dirs, func(i, j int) bool { return strings.ToLower(l.dirs[i].name) < strings.ToLower(l.dirs[j].name) })
	if !exists(roms) {
		return l, fmt.Errorf("SD2 missing")
	}
	return l, nil
}
func (l library) render(old library) error {
	root := join(cat, "Folder")
	for i, f := range l.dirs {
		if f.sys == "" {
			if err := fallback(root, l.w, f.name); err != nil {
				return err
			}
			continue
		}
		next := ""
		if len(l.dirs) > 1 {
			next = l.dirs[(i+1)%len(l.dirs)].sys
		}
		w := l.w
		if exists(join(root, "InkV3_"+w, f.name+".png")) && exists(join(root, "box", f.name+".png")) && old.w == w && len(old.dirs) == len(l.dirs) && old.dirs[i] == f && old.dirs[(i+1)%len(l.dirs)].sys == l.dirs[(i+1)%len(l.dirs)].sys {
			continue
		}
		hi, lo := fmt.Sprintf("%s/High%d.png", w, f.count/100), fmt.Sprintf("%s/Low%d.png", w, f.count%100)
		if f.count > 9999 {
			hi = "blank.png"
			lo = w + "/overflow.png"
		}
		nx := "blank.png"
		if next != "" {
			nx = w + "/" + next + ".png"
		}
		for key, src := range map[string]string{"InkHigh_" + w: hi, "InkLow_" + w: lo, "InkNext_" + w: nx, "box": "blank.png", "InkV3_" + w: join(root, "InkV3_"+w, f.sys+".png")} {
			target := join(root, key, f.name+".png")
			keep := key == "box" || strings.HasPrefix(key, "InkV3_")
			if keep && exists(target) {
				continue
			}
			if !p.IsAbs(src) {
				src = join(app, src)
			}
			b, e := os.ReadFile(src)
			if e != nil {
				return e
			}
			if e = put(target, b, keep); e != nil {
				return e
			}
		}
	}
	return nil
}

type retry struct {
	After int64
	Tries int
}

func (r retry) fail(now time.Time) retry {
	r.Tries++
	r.After = now.Add(time.Minute * time.Duration(5<<min(r.Tries-1, 8))).Unix()
	return r
}
