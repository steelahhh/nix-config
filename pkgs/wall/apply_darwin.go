//go:build darwin

package main

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

func screenWidth() int {
	out, err := exec.Command("system_profiler", "SPDisplaysDataType", "-json").Output()
	if err != nil {
		return 2560
	}
	var profile struct {
		GPUs []struct {
			Displays []struct {
				Pixels string `json:"_spdisplays_pixels"`
			} `json:"spdisplays_ndrvs"`
		} `json:"SPDisplaysDataType"`
	}
	if err := json.Unmarshal(out, &profile); err != nil {
		return 2560
	}
	width := 0
	for _, gpu := range profile.GPUs {
		for _, display := range gpu.Displays {
			w, err := strconv.Atoi(strings.TrimSpace(strings.SplitN(display.Pixels, "x", 2)[0]))
			if err == nil && w > width {
				width = w
			}
		}
	}
	if width == 0 {
		return 2560
	}
	return width
}

func fallbackWallpaper() string { return "" }

func apply(path string, animate bool) error {
	script := fmt.Sprintf(`tell application "System Events" to set picture of every desktop to POSIX file %q`, path)
	out, err := exec.Command("osascript", "-e", script).CombinedOutput()
	if err != nil {
		return fmt.Errorf("osascript: %v: %s", err, out)
	}
	return nil
}
