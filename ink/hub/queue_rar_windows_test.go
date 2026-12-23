package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestRARQueueProcess(t *testing.T) {
	if root := os.Getenv("INK_TEST_ROOT"); root != "" {
		base = root
		sd = join(root, "sd")
		tmp = join(root, "tmp")
		data = join(root, "InkData")
		run()
		return
	}
	setup(t)
	tmp = join(base, "tmp")
	sd = join(base, "sd")
	os.MkdirAll(sd, 0700)
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/a.rar" {
			w.Write(fixture("Test.z64"))
			return
		}
		fmt.Fprint(w, "{\"games\":[{\"system\":\"N64\",\"name\":\"Example\",\"file\":\"a.rar\",\"url\":\"a.rar\",\"size_bytes\":0}]}")
	}))
	defer s.Close()
	atomic(join(data, "sources.txt"), []byte(s.URL+"/catalog.json"))
	start := func() func() {
		c := exec.Command(os.Args[0], "-test.run=^TestRARQueueProcess$")
		c.Env = append(os.Environ(), "INK_TEST_ROOT="+base)
		if e := c.Start(); e != nil {
			t.Fatal(e)
		}
		return func() { c.Process.Kill(); c.Wait() }
	}
	wait := func(ok func() bool) {
		for i := 0; i < 100; i++ {
			if ok() {
				return
			}
			time.Sleep(60 * time.Millisecond)
		}
		t.Fatal(read(join(tmp, "hub")))
	}
	stop := start()
	defer func() { stop() }()
	var gs []Game
	wait(func() bool { return json.Unmarshal([]byte(read(join(data, "games.json"))), &gs) == nil && len(gs) == 1 })
	add := func() {
		if e := atomic(join(tmp, "cmd-test"), []byte("add "+gs[0].id())); e != nil {
			t.Fatal(e)
		}
	}
	add()
	wait(func() bool {
		return exists(join(tmp, "downloaded")) && strings.Contains(read(join(data, "jobs.json")), "Done")
	})
	if !gs[0].present() || exists(gs[0].archive()) {
		t.Fatal("missing payload")
	}
	stop()
	stop = start()
	add()
	wait(func() bool { return !exists(join(tmp, "cmd-test")) })
	if strings.Count(read(join(tmp, "hub")), "Done") != 1 {
		t.Fatal("duplicate after restart")
	}
}
