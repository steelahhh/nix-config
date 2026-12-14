//go:build linux

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

func screenWidth() int {
	out, err := exec.Command("niri", "msg", "--json", "outputs").Output()
	if err != nil {
		return 2560
	}
	var outputs map[string]struct {
		Logical *struct {
			Width float64 `json:"width"`
			Scale float64 `json:"scale"`
		} `json:"logical"`
	}
	if err := json.Unmarshal(out, &outputs); err != nil {
		return 2560
	}
	width := 0
	for _, o := range outputs {
		if o.Logical == nil {
			continue
		}
		if w := int(o.Logical.Width * o.Logical.Scale); w > width {
			width = w
		}
	}
	if width == 0 {
		return 2560
	}
	return width
}

func fallbackWallpaper() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	path := filepath.Join(home, "Pictures", "Wallpapers", "wall1.jpg")
	if _, err := os.Stat(path); err != nil {
		return ""
	}
	return path
}

func apply(path string, animate bool) error {
	args := []string{"img", path, "--resize", "crop"}
	if animate {
		args = append(args,
			"--transition-type", "random",
			"--transition-fps", "60",
			"--transition-duration", "1.5",
			"--transition-bezier", "0.4,0.0,0.2,1",
		)
		return runAwww(args)
	}
	args = append(args, "--transition-type", "none")
	deadline := time.Now().Add(5 * time.Second)
	for {
		err := runAwww(args)
		if err == nil || time.Now().After(deadline) {
			return err
		}
		time.Sleep(200 * time.Millisecond)
	}
}

func runAwww(args []string) error {
	out, err := exec.Command("awww", args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("awww: %v: %s", err, out)
	}
	return nil
}
