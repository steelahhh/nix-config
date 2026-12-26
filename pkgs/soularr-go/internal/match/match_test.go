package match

import (
	"testing"

	"soularr-go/internal/model"
)

func TestMergeDeduplicatesAndBestPrefersUsableCandidate(t *testing.T) {
	accepted := model.Candidate{
		ID:         "accepted",
		Username:   "peer",
		Folder:     "Artist/Album",
		Score:      500,
		Acceptable: true,
		Files:      []model.FileRef{{Username: "peer", RemotePath: "Artist/Album/01 - One.flac", Size: 10}},
		Reasons:    []string{"accepted"},
	}
	duplicate := accepted
	duplicate.Score = 400
	duplicate.Files = []model.FileRef{{Username: "peer", RemotePath: "Artist/Album/02 - Two.flac", Size: 20}}
	review := model.Candidate{ID: "review", Score: 900, Acceptable: true, NeedsReview: true}
	rejected := model.Candidate{ID: "rejected", Score: 1000, Rejections: []model.Rejection{{Code: "incomplete_release"}}}

	merged := Merge([]model.Candidate{accepted, review}, []model.Candidate{duplicate, rejected})
	if len(merged) != 3 {
		t.Fatalf("got %d merged candidates, want 3", len(merged))
	}
	var mergedAccepted model.Candidate
	for _, candidate := range merged {
		if candidate.ID == "accepted" {
			mergedAccepted = candidate
		}
	}
	if len(mergedAccepted.Files) != 2 {
		t.Fatalf("duplicate candidate files were not merged: %#v", mergedAccepted)
	}
	best, ok := Best(merged)
	if !ok || best.ID != "accepted" {
		t.Fatalf("Best returned %#v, %v", best, ok)
	}
}

func TestBestReturnsReviewForApproval(t *testing.T) {
	candidates := []model.Candidate{
		{ID: "review", Score: 100, Acceptable: true, NeedsReview: true},
		{ID: "rejected", Score: 200, Rejections: []model.Rejection{{Code: "artist_mismatch"}}},
	}
	best, ok := Best(candidates)
	if !ok || best.ID != "review" || !best.NeedsReview {
		t.Fatalf("Best did not return the review candidate: %#v, %v", best, ok)
	}
}

func TestBestRejectsWhenNoAcceptableCandidateExists(t *testing.T) {
	candidates := []model.Candidate{
		{ID: "rejected", Score: 200, Rejections: []model.Rejection{{Code: "artist_mismatch"}}},
	}
	if _, ok := Best(candidates); ok {
		t.Fatal("Best selected a rejected candidate")
	}
}
