package model

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestAlbumRecordOmitsZeroNextRetry(t *testing.T) {
	data, err := json.Marshal(AlbumRecord{AlbumID: 1})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "nextRetry") {
		t.Fatalf("zero nextRetry was serialized: %s", data)
	}
}

func TestAlbumStatisticsComplete(t *testing.T) {
	tests := []struct {
		name     string
		stats    AlbumStatistics
		complete bool
	}{
		{name: "unknown", stats: AlbumStatistics{}, complete: false},
		{name: "partial", stats: AlbumStatistics{TrackFileCount: 1, TrackCount: 2, TotalTrackCount: 2}, complete: false},
		{name: "complete", stats: AlbumStatistics{TrackFileCount: 2, TrackCount: 2, TotalTrackCount: 2}, complete: true},
		{name: "extra files", stats: AlbumStatistics{TrackFileCount: 3, TrackCount: 2, TotalTrackCount: 2}, complete: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := test.stats.Complete(); got != test.complete {
				t.Fatalf("Complete() = %v, want %v", got, test.complete)
			}
		})
	}
}
