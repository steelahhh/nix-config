package match_test

import (
	"encoding/json"
	"testing"

	"soularr-go/internal/match"
	"soularr-go/internal/model"
)

func TestExportedAPIAndSlskdJSON(t *testing.T) {
	var response match.Response
	data := []byte(`{"username":"peer","country":"Norway","queueLength":2,"uploadSpeed":1024,"files":[{"filename":"Artist/Album/01 - One.flac","size":1024,"extension":".flac","bitrate":320,"bitDepth":16,"sampleRate":44100,"isLocked":false}]}`)
	if err := json.Unmarshal(data, &response); err != nil {
		t.Fatal(err)
	}
	if response.Files[0].RemoteFilename == "" || response.Files[0].Bitrate != 320 {
		t.Fatalf("input JSON was not decoded: %#v", response.Files[0])
	}
	album := model.Album{
		ID:     1,
		Title:  "Album",
		Artist: model.Artist{ArtistName: "Artist"},
		Tracks: []model.Track{{ID: 1, Title: "One", TrackNumber: "1", AbsoluteTrackNumber: 1, MediumNumber: 1}},
	}
	candidates := match.Evaluate(album, []match.Response{response}, match.Policy{AllowedExtensions: []string{".flac"}}, false)
	if len(candidates) != 1 || !candidates[0].Acceptable {
		t.Fatalf("exported Evaluate rejected a valid response: %#v", candidates)
	}
	merged := match.Merge(candidates)
	best, ok := match.Best(merged)
	if !ok || best.ID != candidates[0].ID {
		t.Fatalf("exported Best returned %#v, %v", best, ok)
	}
}
