package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"path"
	"regexp"
	"strings"
	"time"
)

const endpoint = "https://retrogamesets.fr/rgsx/manager/rgsx_catalog_api.php"

var publicAPI = endpoint
var systems = map[string]string{"gb": "GB", "gbc": "GBC", "gba": "GBA", "nes": "NES", "snes": "SNES", "n64": "N64", "nds": "NDS", "psx": "PS1", "psp": "PSP", "megadrive": "MD", "megacd": "MCD", "dreamcast": "DC", "neogeo": "NEOGEO", "pico8": "PICO8", "mame": "MAME"}
var regionTag = regexp.MustCompile("(?i)\\((USA|Europe|Japan|World|Asia|Australia|Canada|France|Germany|Spain|Italy|Korea|China)(?:,|\\))")

func cleanRGSX(r *row) bool {
	if !valid(r.URL) {
		return false
	}
	u, _ := url.Parse(r.URL)
	if strings.HasSuffix(strings.ToLower(u.Path), ".torrent") {
		return false
	}
	raw := first(r.File, r.Filename, r.Name)
	if strings.ContainsAny(raw, "\\\r\n") || strings.HasPrefix(raw, "/") || path.Clean(raw) != raw || strings.HasPrefix(raw, "../") {
		return false
	}
	r.File = path.Base(raw)
	if !gameExt.MatchString(r.File) {
		r.File = path.Base(u.Path)
	}
	if !gameExt.MatchString(r.File) || !safe(r.File) {
		return false
	}
	r.Display_name = path.Base(first(r.Display_name, r.Display, r.Name, r.File))
	if gameExt.MatchString(r.Display_name) {
		r.Display_name = strings.TrimSuffix(r.Display_name, path.Ext(r.Display_name))
	}
	if m := regionTag.FindStringSubmatch(r.File); len(m) > 1 && r.Region == "" {
		r.Region = m[1]
	}
	return true
}

type snapshot struct {
	Success                       bool
	Sequence, Visibility_revision int64
}
type cachedSet struct {
	Version snapshot
	Games   []Game
}

func cachedRows() []row {
	var files []string
	var out []row
	var version snapshot
	if json.Unmarshal([]byte(read(join(data, "rgsx-files.json"))), &files) != nil {
		return nil
	}
	for i, n := range files {
		if !safe(n) || !strings.HasPrefix(n, "rgsx-") || !strings.HasSuffix(n, ".json") {
			return nil
		}
		var c cachedSet
		if json.Unmarshal([]byte(read(join(data, n))), &c) != nil || !c.Version.Success || len(c.Games) == 0 {
			return nil
		}
		if i == 0 {
			version = c.Version
		}
		if version != c.Version {
			return nil
		}
		for _, g := range c.Games {
			if !g.ok() {
				return nil
			}
			out = append(out, row{Game: g})
		}
	}
	return out
}
func publicRows() ([]row, error) {
	b, e := fetch(publicAPI+"?action=manifest", 1<<20)
	if e != nil {
		return nil, e
	}
	var v snapshot
	if json.Unmarshal(b, &v) != nil || !v.Success || v.Sequence <= 0 {
		return nil, errors.New("RGSX manifest invalid")
	}
	platforms, e := pull(publicAPI, "platforms")
	if e != nil {
		return nil, e
	}
	var out []row
	var files []string
	used := map[string]bool{}
	for _, p := range platforms {
		code := systems[strings.ToLower(p.Folder)]
		name := strings.ToLower(p.Platform_name)
		if code == "" || used[code] || p.ID <= 0 || strings.Contains(name, "romhack") || strings.Contains(name, "torrent") || strings.Contains(name, "1fichier") {
			continue
		}
		nameOnDisk := fmt.Sprintf("rgsx-%s-%d.json", code, p.ID)
		cache := join(data, nameOnDisk)
		var c cachedSet
		if json.Unmarshal([]byte(read(cache)), &c) != nil || c.Version != v || len(c.Games) == 0 {
			time.Sleep(100 * time.Millisecond)
			rows, err := pull(fmt.Sprintf("%s?platform_id=%d", publicAPI, p.ID), "games")
			if err != nil {
				return nil, fmt.Errorf("RGSX %s / %s", code, reason(err))
			}
			c = cachedSet{Version: v}
			for _, r := range rows {
				if r.Platform_id != p.ID || !cleanRGSX(&r) {
					continue
				}
				r.System = code
				r.Name = r.Display_name
				r.Game.Size = r.Size_bytes
				if r.Game.ok() {
					c.Games = append(c.Games, r.Game)
				}
			}
			if len(c.Games) == 0 {
				continue
			}
			if save(cache, c) != nil {
				return nil, errors.New("RGSX cache write failed")
			}
		}
		used[code] = true
		files = append(files, nameOnDisk)
		for _, g := range c.Games {
			out = append(out, row{Game: g})
		}
	}
	if len(out) == 0 {
		return nil, errors.New("Empty RGSX catalogue")
	}
	if save(join(data, "rgsx-files.json"), files) != nil {
		return nil, errors.New("RGSX file index failed")
	}
	return out, nil
}
