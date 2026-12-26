package match

import "testing"

func TestEvaluateGluedTrackNumbers(t *testing.T) {
	album := fixtureAlbum("Enter Shikari", "The Sparkle Files", "Skyfalls", "Nothing Is True")
	response := fixtureResponse("glued", "Enter Shikari/The Sparkle Files", "flac",
		"01Skyfalls", "02Nothing Is True")
	candidate := requireSingleCandidate(t, Evaluate(album, []Response{response}, Policy{}, false))
	if !candidate.Acceptable || candidate.NeedsReview {
		t.Fatalf("expected glued-number release to be acceptable: %#v", candidate)
	}
	parsed := parseTrackName(File{RemoteFilename: "Enter Shikari/The Sparkle Files/01Skyfalls.flac"}, 0)
	if !parsed.hasNumber || parsed.number != 1 || parsed.title != "Skyfalls" {
		t.Fatalf("unexpected glued-number parse: %#v", parsed)
	}
}
