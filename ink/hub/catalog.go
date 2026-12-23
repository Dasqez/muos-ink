package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"net/url"
	"os"
	"path"
	"strings"
)

type row struct {
	Size json.RawMessage
	Game
	Display, Folder, Filename, Platform_name, Display_name string
	Platform_id, ID, Size_bytes                            int64
}
type page struct {
	Items, Games, Platforms []row
	Has_more                bool
	Next_after              int64
	Success                 *bool
}

func pull(link, kind string) ([]row, error) {
	var result []row
	u, _ := url.Parse(link)
	after := int64(0)
	for {
		if kind != "" {
			q := u.Query()
			q.Set("action", "snapshot")
			q.Set("entity", kind)
			q.Set("after", fmt.Sprint(after))
			q.Set("limit", "1000")
			u.RawQuery = q.Encode()
		}
		b, e := fetch(u.String(), 16<<20)
		if e != nil {
			return nil, e
		}
		var p page
		if json.Unmarshal(b, &p) != nil && json.Unmarshal(b, &p.Items) != nil || p.Success != nil && !*p.Success {
			return nil, errors.New("Invalid catalogue")
		}
		if len(p.Games) > 0 {
			p.Items = p.Games
		}
		assign(p.Items, p.Platforms)
		result = append(result, p.Items...)
		if len(result) > 60000 {
			return nil, errors.New("Catalogue over 60k items")
		}
		if !p.Has_more {
			return result, nil
		}
		if kind == "" || p.Next_after <= after || len(p.Items) == 0 {
			return nil, errors.New("Invalid pagination")
		}
		after = p.Next_after
	}
}
func assign(games, platforms []row) {
	names := map[int64]string{}
	for _, p := range platforms {
		names[p.ID] = first(p.Folder, p.Platform_name, p.Name)
	}
	for i := range games {
		g := &games[i]
		g.System = first(g.System, g.Folder, names[g.Platform_id])
	}
}
func first(s ...string) string {
	for _, x := range s {
		if x != "" {
			return x
		}
	}
	return ""
}
func resolve(base, s string) string {
	if s == "" || valid(s) {
		return s
	}
	u, e := url.Parse(base)
	if e != nil {
		return ""
	}
	v, e := u.Parse(s)
	if e != nil {
		return ""
	}
	return v.String()
}
func code(s string) string {
	for _, l := range strings.Split(read(join(base, "application", "Ink Index", "aliases.txt")), "\n") {
		a, b, _ := strings.Cut(strings.TrimSpace(l), "|")
		if strings.EqualFold(a, s) {
			return b
		}
	}
	return ""
}
func catalog() ([]Game, error) { return catalogMode(false) }
func catalogMode(offline bool) ([]Game, error) {
	var result []Game
	seen := map[string]bool{}
	folders := map[string]string{}
	if mounted() {
		ds, _ := os.ReadDir(join(sd, "ROMS"))
		for _, d := range ds {
			if d.IsDir() {
				folders[code(d.Name())] = d.Name()
			}
		}
	}
	for _, l := range strings.Split(read(join(data, "sources.txt")), "\n") {
		l = strings.TrimSpace(strings.TrimPrefix(l, "\ufeff"))
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		var rows []row
		var e error
		if l == "rgsx" || l == "rgsx "+endpoint {
			if offline {
				rows = cachedRows()
			} else {
				rows, e = publicRows()
			}
		} else if l == "demo" {
			rows = []row{{Game: Game{Name: "uCity", System: "GBC", File: "uCity.gbc", Region: "World", URL: "https://github.com/AntonioND/ucity/releases/download/v1.3/ucity.gbc", Preview: "https://raw.githubusercontent.com/AntonioND/ucity/master/screenshot.png", Size: 131072, SHA256: "9422ee2ca7b7ea1d46b58b2a429fff3f354dfd3e732dee1e7ae6220f148ce6e0"}}}
		} else if offline {
			continue
		} else if strings.HasPrefix(l, "rgsx ") {
			l = strings.TrimSpace(l[5:])
			if !valid(l) {
				return nil, errors.New("Invalid source")
			}
			p, err := pull(l, "platforms")
			if err != nil {
				return nil, err
			}
			rows, e = pull(l, "games")
			assign(rows, p)
		} else if valid(l) {
			rows, e = pull(l, "")
		} else {
			return nil, errors.New("Invalid source")
		}
		if e != nil {
			return nil, e
		}
		known := map[string]string{}
		for _, r := range rows {
			g := r.Game
			g.URL = resolve(l, g.URL)
			g.Cover = resolve(l, g.Cover)
			g.Preview = resolve(l, g.Preview)
			if !valid(g.URL) {
				continue
			}
			u, _ := url.Parse(g.URL)
			g.File = first(g.File, r.Filename)
			if g.File == "" {
				if gameExt.MatchString(r.Name) {
					g.File = r.Name
				} else {
					g.File = path.Base(u.Path)
				}
			}
			g.Name = first(r.Display_name, r.Display, g.Name, g.File)
			var numeric int64
			json.Unmarshal(r.Size, &numeric)
			g.Size = max(g.Size, r.Size_bytes, numeric)
			if _, ok := known[g.System]; !ok {
				known[g.System] = code(g.System)
			}
			if k := known[g.System]; k != "" && folders[k] != "" {
				g.System = folders[k]
			}
			if g.ok() && !seen[g.id()] {
				result = append(result, g)
				seen[g.id()] = true
			}
		}
	}
	if len(result) == 0 {
		return nil, errors.New("No compatible games")
	}
	return result, nil
}
func art(g Game) {
	for i, s := range []string{g.Cover, g.Preview} {
		p := join(data, fmt.Sprintf("%s-%d.img", g.id(), i))
		if !valid(s) || exists(p) {
			continue
		}
		b, e := fetch(s, 3<<20)
		if e != nil {
			continue
		}
		c, _, e := image.DecodeConfig(bytes.NewReader(b))
		if e == nil && c.Width <= 2048 && c.Height <= 2048 {
			atomic(p, b)
		}
	}
}
func line(v ...any) string {
	a := []string{}
	for _, x := range v {
		a = append(a, strings.Join(strings.Fields(fmt.Sprint(x)), " "))
	}
	return strings.Join(a, "\t") + "\n"
}
func publish(gs []Game) {
	var buf strings.Builder
	present := map[string]bool{}
	receipts, _ := os.ReadDir(join(sd, ".ink"))
	recorded := map[string]bool{}
	for _, d := range receipts {
		recorded[d.Name()] = true
	}
	codes := map[string]string{}
	for _, g := range gs {
		if _, ok := codes[g.System]; !ok {
			codes[g.System] = code(g.System)
			entries, _ := os.ReadDir(join(sd, "ROMS", g.System))
			for _, d := range entries {
				if !d.IsDir() {
					present[strings.ToLower(g.System+"/"+d.Name())] = true
				}
			}
		}
		id := g.id()
		n := g.File
		if g.rar() {
			n = ""
			if recorded[id+".rar.rom"] {
				n = g.installed()
			}
		}
		installed := present[strings.ToLower(g.System+"/"+n)]
		localFile := ""
		if installed && safe(n) {
			localFile = strings.TrimSuffix(n, path.Ext(n)) + ".png"
		}
		buf.WriteString(line(id, g.System, g.Name, g.Size, g.Region, installed, codes[g.System], localFile))
	}
	atomic(join(tmp, "games"), []byte(buf.String()))
	atomic(join(tmp, "revision"), []byte(fmt.Sprint(nowNano())))
}
