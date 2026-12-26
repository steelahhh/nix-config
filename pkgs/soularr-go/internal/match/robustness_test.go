package match

import (
	"testing"

	"soularr-go/internal/model"
)

func TestMakeTrackOptionAcceptsEightyPercentTitleOnlyMatch(t *testing.T) {
	file := releaseFile{parsed: parsedTrackName{title: "Titl"}}
	track := expectedTrack{id: 1, title: "Title", medium: 1, number: 1, absolute: 1, hasNumber: true, hasAbsolute: true}
	option, ok := makeTrackOption(file, track, 0, 0)
	if !ok || option.titleScore != 0.80 {
		t.Fatalf("80%% title-only match was rejected: option=%#v ok=%v", option, ok)
	}
}

func TestEvaluateGluedTrackNumberAndTitle(t *testing.T) {
	album := fixtureAlbum("Fixture Artist", "Album", "Title", "Another")
	response := fixtureResponse("glued-peer", "Fixture Artist/Album", "flac", "01Title", "02Another")
	candidate := requireSingleCandidate(t, Evaluate(album, []Response{response}, Policy{}, false))
	if !candidate.Acceptable {
		t.Fatalf("glued track names were rejected: %#v", candidate)
	}
}

func TestEvaluateReturnsReviewCandidateForApproval(t *testing.T) {
	album := fixtureAlbum("Enter Shikari", "The Sparkle Files", "Skyfalls", "Nothing Is True")
	response := fixtureResponse("unknown-identity", "", "flac", "Skyfalls", "Nothing Is True")
	candidate := requireSingleCandidate(t, Evaluate(album, []Response{response}, Policy{}, false))
	if !candidate.Acceptable || !candidate.NeedsReview {
		t.Fatalf("expected an approvable review candidate: %#v", candidate)
	}
	best, ok := Best([]model.Candidate{candidate})
	if !ok || best.ID != candidate.ID || !best.NeedsReview {
		t.Fatalf("Best did not preserve the review candidate: %#v, %v", best, ok)
	}
}

func TestEvaluateCompleteUnlockedReleaseIgnoresLockedExtras(t *testing.T) {
	album := fixtureAlbum("Enter Shikari", "The Sparkle Files", "Skyfalls", "Nothing Is True")
	response := fixtureResponse("mixed-lock", "Enter Shikari/The Sparkle Files", "flac", "01 - Skyfalls", "02 - Nothing Is True")
	locked := fixtureResponse("mixed-lock", "Enter Shikari/The Sparkle Files", "flac", "03 - Extra")
	response.LockedFiles = locked.Files
	candidate := requireSingleCandidate(t, Evaluate(album, []Response{response}, Policy{}, false))
	if !candidate.Acceptable || fixtureRejection(candidate, "locked_file") {
		t.Fatalf("locked extras vetoed a complete unlocked release: %#v", candidate)
	}
	if len(candidate.Files) != 2 {
		t.Fatalf("locked files were included in download candidates: %#v", candidate.Files)
	}
}

func TestEvaluateNumberOnlyFilesAndNumericDiscFolders(t *testing.T) {
	album := fixtureMultiDiscAlbum()
	response := fixtureResponse("number-only", "Fixture Artist/Double Album", "flac",
		"1/01", "1/02", "2/01", "2/02")
	candidate := requireSingleCandidate(t, Evaluate(album, []Response{response}, Policy{}, false))
	if !candidate.Acceptable {
		t.Fatalf("expected number-only multi-disc release to match: %#v", candidate)
	}
}

func TestEvaluateAcceptedMultiDiscFormat(t *testing.T) {
	album := fixtureMultiDiscAlbum()
	for index := range album.Media {
		album.Media[index].MediumFormat = "2xCD"
	}
	response := fixtureResponse("multi-format", "Fixture Artist/Double Album", "flac",
		"1-01 - One", "1-02 - Two", "2-01 - Three", "2-02 - Four")
	candidate := requireSingleCandidate(t, Evaluate(album, []Response{response}, Policy{AcceptedFormats: []string{"CD"}}, false))
	if !candidate.Acceptable || fixtureRejection(candidate, "format_not_accepted") {
		t.Fatalf("expected 2xCD to satisfy CD policy: %#v", candidate)
	}
}

func TestEvaluateAcceptedFormatFromDiscFolder(t *testing.T) {
	album := fixtureMultiDiscAlbum()
	album.Media = nil
	response := fixtureResponse("cd-format", "Fixture Artist/Double Album", "flac",
		"CD1/01", "CD1/02", "CD2/01", "CD2/02")
	candidate := requireSingleCandidate(t, Evaluate(album, []Response{response}, Policy{AcceptedFormats: []string{"CD"}}, false))
	if !candidate.Acceptable || fixtureRejection(candidate, "format_not_accepted") {
		t.Fatalf("expected CD format evidence to be accepted: %#v", candidate)
	}
}

func TestEvaluateUnrelatedSingleFolderIsRejected(t *testing.T) {
	album := fixtureAlbum("Enter Shikari", "The Sparkle Files", "Skyfalls", "Nothing Is True")
	response := fixtureResponse("wrong-folder", "Other Artist", "flac", "Skyfalls", "Nothing Is True")
	candidate := requireSingleCandidate(t, Evaluate(album, []Response{response}, Policy{}, false))
	if candidate.Acceptable || !fixtureRejection(candidate, "identity_mismatch") {
		t.Fatalf("expected unrelated folder rejection: %#v", candidate)
	}
}

func TestEvaluateTributeArtistIsConflict(t *testing.T) {
	album := fixtureAlbum("Enter Shikari", "The Sparkle Files", "Skyfalls", "Nothing Is True")
	response := fixtureResponse("tribute", "Enter Shikari Tribute Band/The Sparkle Files", "flac",
		"01 - Skyfalls", "02 - Nothing Is True")
	candidate := requireSingleCandidate(t, Evaluate(album, []Response{response}, Policy{}, false))
	if candidate.Acceptable || !fixtureRejection(candidate, "artist_mismatch") {
		t.Fatalf("expected tribute artist conflict: %#v", candidate)
	}
}

func TestEvaluateWrongArtistInPrefixedFilenames(t *testing.T) {
	album := fixtureAlbum("Enter Shikari", "The Sparkle Files", "Skyfalls", "Nothing Is True")
	response := fixtureResponse("wrong-prefix", "The Sparkle Files", "flac",
		"Other Artist - 01 - Skyfalls", "Other Artist - 02 - Nothing Is True")
	candidate := requireSingleCandidate(t, Evaluate(album, []Response{response}, Policy{}, false))
	if candidate.Acceptable || !fixtureRejection(candidate, "artist_mismatch") {
		t.Fatalf("expected conflicting prefixed artist rejection: %#v", candidate)
	}
}

func TestEvaluateNumericSuffixRootFiles(t *testing.T) {
	album := fixtureAlbum("Enter Shikari", "The Sparkle Files", "Skyfalls", "Nothing Is True")
	response := fixtureResponse("numeric-suffix", "", "flac",
		"Enter Shikari - The Sparkle Files - 01",
		"Enter Shikari - The Sparkle Files - 02")
	candidate := requireSingleCandidate(t, Evaluate(album, []Response{response}, Policy{}, false))
	if !candidate.Acceptable {
		t.Fatalf("expected numeric-suffix root files to match: %#v", candidate)
	}
}

func TestEvaluateUnderscorePrefixedRootFiles(t *testing.T) {
	album := fixtureAlbum("Enter Shikari", "The Sparkle Files", "Skyfalls", "Nothing Is True")
	response := fixtureResponse("underscore-root", "", "flac",
		"Enter_Shikari_The_Sparkle_Files_01_Skyfalls",
		"Enter_Shikari_The_Sparkle_Files_02_Nothing_Is_True")
	candidate := requireSingleCandidate(t, Evaluate(album, []Response{response}, Policy{}, false))
	if !candidate.Acceptable {
		t.Fatalf("expected underscore-prefixed root files to match: %#v", candidate)
	}
}

func TestEvaluatePrefixedRootFiles(t *testing.T) {
	album := fixtureAlbum("Enter Shikari", "The Sparkle Files", "Skyfalls", "Nothing Is True")
	response := fixtureResponse("root", "", "flac",
		"Enter Shikari - The Sparkle Files - 01 - Skyfalls",
		"Enter Shikari - The Sparkle Files - 02 - Nothing Is True")
	candidate := requireSingleCandidate(t, Evaluate(album, []Response{response}, Policy{}, false))
	if !candidate.Acceptable {
		t.Fatalf("expected prefixed root files to match: %#v", candidate)
	}
}
