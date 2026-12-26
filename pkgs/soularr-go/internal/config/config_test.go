package config

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestLoadParsesTOML(t *testing.T) {
	path := writeTestConfig(t, `
[soularr]
listen_addr = "127.0.0.1:9999"
lidarr_url = "http://lidarr.test:8686"
slskd_url = "http://slskd.test:5030"
download_dir = "/downloads"
state_path = "/state/state.json"
poll_interval = "2m"
search_timeout = "7s"
album_timeout = "2h"
query_interval = "3s"
retry_base = "10s"
retry_max = "2h"
concurrency = 4
maximum_peer_queue = 75
accepted_countries = [
  "Norway", # comment inside an array
  "Sweden",
]
accepted_formats = ["CD", "Digital Media"]
allowed_extensions = [".flac", ".mp3"]
ignored_users = ["bad user"]
title_blacklist = ["bad # title", "other"]
search_blacklist = []
`)
	t.Setenv("LIDARR__AUTH__APIKEY", "test-lidarr-key")
	t.Setenv("SLSKD_API_KEY", "test-slskd-key")
	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	want := Config{
		ListenAddr:        "127.0.0.1:9999",
		LidarrURL:         "http://lidarr.test:8686",
		SlskdURL:          "http://slskd.test:5030",
		DownloadDir:       "/downloads",
		StatePath:         "/state/state.json",
		PollInterval:      2 * time.Minute,
		SearchTimeout:     7 * time.Second,
		AlbumTimeout:      2 * time.Hour,
		QueryInterval:     3 * time.Second,
		RetryBase:         10 * time.Second,
		RetryMax:          2 * time.Hour,
		Concurrency:       4,
		MaximumPeerQueue:  75,
		AcceptedCountries: []string{"Norway", "Sweden"},
		AcceptedFormats:   []string{"CD", "Digital Media"},
		AllowedExtensions: []string{".flac", ".mp3"},
		IgnoredUsers:      []string{"bad user"},
		TitleBlacklist:    []string{"bad # title", "other"},
		SearchBlacklist:   []string{},
		LidarrAPIKey:      "test-lidarr-key",
		SlskdAPIKey:       "test-slskd-key",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("config mismatch\n got: %#v\nwant: %#v", got, want)
	}
}

func TestLoadParsesQuotedDottedKeys(t *testing.T) {
	for _, key := range []string{`"soularr.listen_addr"`, `"soularr"."listen_addr"`} {
		t.Run(key, func(t *testing.T) {
			path := writeTestConfig(t, key+" = \"127.0.0.1:9999\"\n")
			t.Setenv("LIDARR__AUTH__APIKEY", "test-lidarr-key")
			t.Setenv("SLSKD_API_KEY", "test-slskd-key")
			got, err := Load(path)
			if err != nil {
				t.Fatal(err)
			}
			if got.ListenAddr != "127.0.0.1:9999" {
				t.Fatalf("ListenAddr = %q", got.ListenAddr)
			}
		})
	}
}

func TestLoadDefaults(t *testing.T) {
	path := writeTestConfig(t, "# use defaults\n")
	t.Setenv("LIDARR__AUTH__APIKEY", "test-lidarr-key")
	t.Setenv("SLSKD_API_KEY", "test-slskd-key")
	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	want := Config{
		ListenAddr:        "0.0.0.0:8265",
		LidarrURL:         "http://127.0.0.1:8686",
		SlskdURL:          "http://127.0.0.1:5030",
		DownloadDir:       "/srv/downloads/slskd",
		StatePath:         "/var/lib/soularr-go/state.json",
		PollInterval:      300 * time.Second,
		SearchTimeout:     5 * time.Second,
		AlbumTimeout:      time.Hour,
		QueryInterval:     5 * time.Second,
		RetryBase:         5 * time.Minute,
		RetryMax:          24 * time.Hour,
		Concurrency:       2,
		MaximumPeerQueue:  50,
		AcceptedCountries: []string{"Europe", "Japan", "United Kingdom", "United States", "[Worldwide]", "Australia", "Canada"},
		AcceptedFormats:   []string{"CD", "Digital Media", "Vinyl"},
		AllowedExtensions: []string{".flac", ".mp3", ".ogg", ".m4a", ".wav", ".lrc", ".nfo", ".txt"},
		IgnoredUsers:      []string{},
		TitleBlacklist:    []string{},
		SearchBlacklist:   []string{},
		LidarrAPIKey:      "test-lidarr-key",
		SlskdAPIKey:       "test-slskd-key",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("default config mismatch\n got: %#v\nwant: %#v", got, want)
	}
}

func TestLoadRequiresEnvironmentCredentials(t *testing.T) {
	path := writeTestConfig(t, "")
	t.Setenv("LIDARR__AUTH__APIKEY", "")
	t.Setenv("SLSKD_API_KEY", "test-slskd-key")
	if _, err := Load(path); err == nil {
		t.Fatal("Load succeeded without LIDARR__AUTH__APIKEY")
	}
	t.Setenv("LIDARR__AUTH__APIKEY", "test-lidarr-key")
	t.Setenv("SLSKD_API_KEY", "")
	if _, err := Load(path); err == nil {
		t.Fatal("Load succeeded without SLSKD_API_KEY")
	}
}

func TestLoadRejectsUnknownKeys(t *testing.T) {
	path := writeTestConfig(t, "unknown_setting = true\n")
	t.Setenv("LIDARR__AUTH__APIKEY", "test-lidarr-key")
	t.Setenv("SLSKD_API_KEY", "test-slskd-key")
	if _, err := Load(path); err == nil {
		t.Fatal("Load accepted an unknown TOML key")
	}
}

func TestLoadRejectsAmbiguousValues(t *testing.T) {
	tests := []string{
		"poll_interval = 300\n",
		"search_timeout = 5000\n",
		"concurrency = 0x10\n",
		"concurrency = 01\n",
		"concurrency = 1__0\n",
	}
	for _, content := range tests {
		t.Run(content, func(t *testing.T) {
			path := writeTestConfig(t, content)
			t.Setenv("LIDARR__AUTH__APIKEY", "test-lidarr-key")
			t.Setenv("SLSKD_API_KEY", "test-slskd-key")
			if _, err := Load(path); err == nil {
				t.Fatalf("Load accepted %q", content)
			}
		})
	}
}

func writeTestConfig(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}
