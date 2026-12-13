package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var httpClient = &http.Client{Timeout: 60 * time.Second}

func fetchRandom(key string, collections []string, width int) (Photo, error) {
	query := "orientation=landscape"
	if len(collections) > 0 {
		query += "&collections=" + strings.Join(collections, ",")
	}
	var random struct {
		ID   string `json:"id"`
		Urls struct {
			Raw string `json:"raw"`
		} `json:"urls"`
		User struct {
			Name string `json:"name"`
		} `json:"user"`
		Links struct {
			HTML             string `json:"html"`
			DownloadLocation string `json:"download_location"`
		} `json:"links"`
	}
	body, err := httpGet("https://api.unsplash.com/photos/random?"+query, key)
	if err != nil {
		return Photo{}, err
	}
	if err := json.Unmarshal(body, &random); err != nil {
		return Photo{}, err
	}
	// Unsplash API guidelines: report every photo that gets used.
	_, _ = httpGet(random.Links.DownloadLocation, key)

	image, err := httpGet(fmt.Sprintf("%s&w=%d&fm=jpg&q=85", random.Urls.Raw, width), "")
	if err != nil {
		return Photo{}, err
	}
	photo := Photo{ID: random.ID, Author: random.User.Name, Link: random.Links.HTML}
	if err := writeFileAtomic(photo.path(), image); err != nil {
		return Photo{}, err
	}
	return photo, nil
}

func httpGet(url, key string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	if key != "" {
		req.Header.Set("Authorization", "Client-ID "+key)
		req.Header.Set("Accept-Version", "v1")
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("Unsplash returned %d: %s", resp.StatusCode, body)
	}
	return body, nil
}

func writeFileAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
