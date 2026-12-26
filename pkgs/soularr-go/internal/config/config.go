package config

import (
	"fmt"
	"os"
	"strings"
	"time"
)

type Config struct {
	LidarrURL         string
	SlskdURL          string
	ListenAddr        string
	DownloadDir       string
	StatePath         string
	PollInterval      time.Duration
	SearchTimeout     time.Duration
	AlbumTimeout      time.Duration
	QueryInterval     time.Duration
	RetryBase         time.Duration
	RetryMax          time.Duration
	Concurrency       int
	MaximumPeerQueue  int64
	AcceptedCountries []string
	AcceptedFormats   []string
	AllowedExtensions []string
	IgnoredUsers      []string
	TitleBlacklist    []string
	SearchBlacklist   []string
	LidarrAPIKey      string
	SlskdAPIKey       string
}

func Load(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}
	cfg := defaultConfig()
	if err := parseTOML(data, &cfg); err != nil {
		return Config{}, err
	}
	lidarrAPIKey, ok := os.LookupEnv("LIDARR__AUTH__APIKEY")
	if !ok || strings.TrimSpace(lidarrAPIKey) == "" {
		return Config{}, fmt.Errorf("LIDARR__AUTH__APIKEY is required")
	}
	slskdAPIKey, ok := os.LookupEnv("SLSKD_API_KEY")
	if !ok || strings.TrimSpace(slskdAPIKey) == "" {
		return Config{}, fmt.Errorf("SLSKD_API_KEY is required")
	}
	cfg.LidarrAPIKey = lidarrAPIKey
	cfg.SlskdAPIKey = slskdAPIKey
	return cfg, nil
}

func defaultConfig() Config {
	return Config{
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
	}
}
