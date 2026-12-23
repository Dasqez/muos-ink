package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestReservedRename(t *testing.T) {
	dir := t.TempDir()
	a, b := join(dir, "a.part"), join(dir, "uCity.gbc")
	if reservedRename(a, b) == nil || exists(b) {
		t.Fatal("left placeholder")
	}
	os.WriteFile(a, []byte("original"), 0600)
	if e := reservedRename(a, b); e != nil || read(b) != "original" || exists(a) {
		t.Fatal(e)
	}
	os.WriteFile(a, []byte("next"), 0600)
	if e := reservedRename(a, b); !errors.Is(e, os.ErrExist) || read(b) != "original" || read(a) != "next" {
		t.Fatal(e)
	}
}
func TestSourceDenied(t *testing.T) {
	setup(t)
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(401) }))
	defer s.Close()
	g := Game{System: "GBA", File: "example.gba", URL: s.URL}
	err := transfer(context.Background(), g, func(int64, int64) {})
	if !errors.Is(err, denied) || exists(g.dest()) {
		t.Fatal(err)
	}
}
