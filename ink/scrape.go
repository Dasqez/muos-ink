package main

import (
	"bytes"
	"context"
	"image/png"
	"net"
	"os"
	"os/exec"
	p "path/filepath"
	"strings"
	"time"
)

func wifi() bool {
	ifs, e := net.Interfaces()
	if e != nil {
		return false
	}
	for _, i := range ifs {
		if i.Flags&net.FlagUp == 0 || (!strings.HasPrefix(i.Name, "wl") && !exists(join("/sys/class/net", i.Name, "wireless"))) {
			continue
		}
		addrs, _ := i.Addrs()
		for _, a := range addrs {
			ip, _, _ := net.ParseCIDR(a.String())
			if ip.IsGlobalUnicast() {
				return true
			}
		}
	}
	return false
}
func command(g game, dir string, fetch bool) []string {
	a := []string{"-p", systems[g.sys].key, "-c", "/dev/null", "-i", p.Dir(g.file), "-d", join(dir, "cache"), "-g", join(dir, "list"), "-o", join(dir, "media"), "-t", "1", "-f", "pegasus", "--flags", "unattend"}
	if fetch {
		a = append(a, "-s", "screenscraper")
	} else {
		a = append(a, "-a", join(scraper, "templates", "Cover 2D with Splash & Preview.xml"), "--refresh")
	}
	return append(a, g.file)
}
func installPNG(src, dst string) bool {
	if exists(dst) {
		return true
	}
	info, e := os.Stat(src)
	if e != nil || info.Size() > 12<<20 {
		return false
	}
	b, e := os.ReadFile(src)
	if e != nil {
		return false
	}
	c, e := png.DecodeConfig(bytes.NewReader(b))
	if e != nil || c.Width > 2048 || c.Height > 2048 {
		return false
	}
	if _, e = png.Decode(bytes.NewReader(b)); e != nil {
		return false
	}
	return put(dst, b, true) == nil
}
func collect(g game, dir string) bool {
	base := p.Base(g.file)
	name := strings.TrimSuffix(base, p.Ext(base)) + ".png"
	for kind, sub := range map[string]string{"box": "covers", "preview": "screenshots"} {
		for _, root := range []string{"media", join("media", systems[g.sys].key), join("list", systems[g.sys].key, "media")} {
			if installPNG(join(dir, root, sub, name), g.dest(kind)) {
				break
			}
		}
	}
	return !g.missing()
}
func scrape(ctx context.Context, g game) string {
	if !g.valid() || !g.missing() {
		return "skip"
	}
	bin := join(scraper, "bin")
	if !exists(join(bin, "Skyscraper.aarch64")) {
		return "engine missing"
	}
	dir, e := os.MkdirTemp(app, ".job-")
	if e != nil {
		return "SD1 write error"
	}
	defer os.RemoveAll(dir)
	for _, d := range []string{"cache", "list", "media"} {
		if os.Mkdir(join(dir, d), 0755) != nil {
			return "SD1 write error"
		}
	}
	for _, fetch := range []bool{true, false} {
		if !g.valid() || ctx.Err() != nil {
			return "skip"
		}
		if fetch && !wifi() {
			return "offline"
		}
		job, cancel := context.WithTimeout(ctx, 90*time.Second)
		cmd := exec.CommandContext(job, join(bin, "Skyscraper.aarch64"), command(g, dir, fetch)...)
		cmd.Dir = scraper
		cmd.Env = append(os.Environ(), "HOME="+join(scraper, "static"), "XDG_DATA_HOME="+join(scraper, "static"), "QT_QPA_PLATFORM=offscreen", "NO_COLOR=1", "LD_LIBRARY_PATH=/usr/lib:/usr/lib/aarch64-linux-gnu:"+join(bin, "libs.aarch64"), "QT_PLUGIN_PATH="+join(bin, "plugins"))
		e = cmd.Run()
		cancel()
		if ctx.Err() != nil {
			return "skip"
		}
		if e != nil {
			if fetch {
				return "fetch failed"
			}
			return "render failed"
		}
	}
	if !g.valid() {
		return "skip"
	}
	if collect(g, dir) {
		return "ok"
	}
	return "incomplete"
}
