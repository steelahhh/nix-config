package main

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

func testPhoto(id string) Photo { return Photo{ID: id, Author: "a", Link: "l"} }

func TestPushSelectsNewest(t *testing.T) {
	s := newState()
	s.push(testPhoto("1"))
	s.push(testPhoto("2"))
	if got := s.current(); got == nil || *got != testPhoto("2") {
		t.Fatalf("current = %v, want photo 2", got)
	}
	if s.forward() != nil {
		t.Fatal("forward at newest should be nil")
	}
}

func TestBackThenForward(t *testing.T) {
	s := newState()
	s.push(testPhoto("1"))
	s.push(testPhoto("2"))
	if got := s.back(); got == nil || *got != testPhoto("1") {
		t.Fatalf("back = %v, want photo 1", got)
	}
	if s.back() != nil {
		t.Fatal("back at oldest should be nil")
	}
	if got := s.forward(); got == nil || *got != testPhoto("2") {
		t.Fatalf("forward = %v, want photo 2", got)
	}
}

func TestPushDropsOldestPastLimit(t *testing.T) {
	s := newState()
	for i := 0; i < historyLimit; i++ {
		s.push(testPhoto(strconv.Itoa(i)))
	}
	dropped := s.push(testPhoto("new"))
	if len(dropped) != 1 || dropped[0] != testPhoto("0") {
		t.Fatalf("dropped = %v, want [photo 0]", dropped)
	}
	if len(s.History) != historyLimit {
		t.Fatalf("history length = %d, want %d", len(s.History), historyLimit)
	}
	if got := s.current(); got == nil || *got != testPhoto("new") {
		t.Fatalf("current = %v, want photo new", got)
	}
}

func TestStateRoundTrip(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_STATE_HOME", "")
	s := newState()
	s.Key = "k"
	s.Collections = append(s.Collections, "c1")
	s.push(testPhoto("1"))
	if err := s.save(); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(filepath.Join(stateDir(), "state.json"))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("state permissions = %o, want 600", info.Mode().Perm())
	}
	loaded, err := loadState()
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Key != "k" || len(loaded.Collections) != 1 || loaded.Collections[0] != "c1" {
		t.Fatalf("round trip mismatch: %+v", loaded)
	}
	if got := loaded.current(); got == nil || *got != testPhoto("1") {
		t.Fatalf("current after load = %v, want photo 1", got)
	}
}
