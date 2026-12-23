package main

type flags struct{ box, preview, bad bool }

func delta(a, b bool) int {
	if a == b {
		return 0
	}
	if b {
		return 1
	}
	return -1
}
func (r *report) update(g game, fail map[string]retry) {
	old, ok := r.Media[g.file]
	if !ok {
		return
	}
	_, bad := fail[g.file]
	n := flags{exists(g.dest("box")), exists(g.dest("preview")), bad}
	for _, s := range []*stats{&r.Total, r.By[g.sys]} {
		s.Box += delta(old.box, n.box)
		s.Preview += delta(old.preview, n.preview)
		s.Complete += delta(old.box && old.preview, n.box && n.preview)
		s.Failed += delta(old.bad, n.bad)
	}
	r.Media[g.file] = n
}
