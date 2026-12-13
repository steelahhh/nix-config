package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
)

const historyLimit = 50

type Photo struct {
	ID     string `json:"id"`
	Author string `json:"author"`
	Link   string `json:"link"`
}

func (p Photo) path() string { return filepath.Join(stateDir(), p.ID+".jpg") }

type State struct {
	Key         string   `json:"key,omitempty"`
	Collections []string `json:"collections"`
	History     []Photo  `json:"history"`
	Index       int      `json:"index"`
}

func newState() *State {
	return &State{Collections: []string{}, History: []Photo{}, Index: -1}
}

func stateDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	if runtime.GOOS == "darwin" {
		return filepath.Join(home, "Library", "Application Support", "es", "wall")
	}
	if xdg := os.Getenv("XDG_STATE_HOME"); xdg != "" {
		return filepath.Join(xdg, "wall")
	}
	return filepath.Join(home, ".local", "state", "wall")
}

func loadState() (*State, error) {
	data, err := os.ReadFile(filepath.Join(stateDir(), "state.json"))
	if errors.Is(err, os.ErrNotExist) {
		return newState(), nil
	}
	if err != nil {
		return nil, err
	}
	var s State
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, err
	}
	if s.Collections == nil {
		s.Collections = []string{}
	}
	if s.History == nil {
		s.History = []Photo{}
	}
	return &s, nil
}

func (s *State) save() error {
	data, err := json.Marshal(s)
	if err != nil {
		return err
	}
	return writeFileAtomic(filepath.Join(stateDir(), "state.json"), data)
}

func (s *State) current() *Photo {
	if s.Index >= 0 && s.Index < len(s.History) {
		return &s.History[s.Index]
	}
	return nil
}

func (s *State) forward() *Photo {
	if s.Index+1 >= len(s.History) {
		return nil
	}
	s.Index++
	return &s.History[s.Index]
}

func (s *State) back() *Photo {
	if s.Index <= 0 {
		return nil
	}
	s.Index--
	return &s.History[s.Index]
}

func (s *State) push(p Photo) []Photo {
	s.History = append(s.History, p)
	var dropped []Photo
	if excess := len(s.History) - historyLimit; excess > 0 {
		dropped = append(dropped, s.History[:excess]...)
		s.History = s.History[excess:]
	}
	s.Index = len(s.History) - 1
	return dropped
}
