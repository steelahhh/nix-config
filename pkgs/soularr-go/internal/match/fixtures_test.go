package match

import (
	"strconv"
	"testing"

	"soularr-go/internal/model"
)

func fixtureAlbum(artist, title string, titles ...string) model.Album {
	album := model.Album{
		ID:       42,
		ArtistID: 7,
		Title:    title,
		Artist: model.Artist{
			ID:         7,
			ArtistName: artist,
		},
		Media: []model.Medium{{MediumNumber: 1, MediumFormat: "CD"}},
	}
	album.Statistics.TotalTrackCount = len(titles)
	album.Statistics.TrackCount = len(titles)
	for index, trackTitle := range titles {
		number := index + 1
		album.Tracks = append(album.Tracks, model.Track{
			ID:                  number,
			AlbumID:             album.ID,
			ArtistID:            album.ArtistID,
			Title:               trackTitle,
			TrackNumber:         strconv.Itoa(number),
			AbsoluteTrackNumber: number,
			MediumNumber:        1,
		})
	}
	return album
}

func fixtureMultiDiscAlbum() model.Album {
	album := fixtureAlbum("Fixture Artist", "Double Album", "One", "Two", "Three", "Four")
	album.Media = []model.Medium{
		{MediumNumber: 1, MediumFormat: "CD"},
		{MediumNumber: 2, MediumFormat: "CD"},
	}
	for index := range album.Tracks {
		album.Tracks[index].MediumNumber = index/2 + 1
		album.Tracks[index].TrackNumber = strconv.Itoa(index%2 + 1)
		album.Tracks[index].AbsoluteTrackNumber = index + 1
	}
	return album
}

func fixtureResponse(username, folder, extension string, names ...string) Response {
	response := Response{
		Username:    username,
		Country:     "Norway",
		QueueLength: 2,
		UploadSpeed: 1024 * 1024,
	}
	for _, name := range names {
		remotePath := name + "." + extension
		if folder != "" {
			remotePath = folder + "/" + remotePath
		}
		file := File{
			RemoteFilename: remotePath,
			Size:           10 * 1024 * 1024,
			Extension:      extension,
			SampleRate:     44100,
		}
		if extension == "mp3" {
			file.BitRate = 320
		} else {
			file.BitDepth = 16
		}
		response.Files = append(response.Files, file)
	}
	return response
}

func fixtureRejection(candidate model.Candidate, code string) bool {
	for _, rejection := range candidate.Rejections {
		if rejection.Code == code {
			return true
		}
	}
	return false
}

func requireSingleCandidate(t *testing.T, candidates []model.Candidate) model.Candidate {
	t.Helper()
	if len(candidates) != 1 {
		t.Fatalf("got %d candidates, want 1: %#v", len(candidates), candidates)
	}
	return candidates[0]
}

func TestEvaluateEnterShikariFixture(t *testing.T) {
	album := fixtureAlbum("Enter Shikari", "The Sparkle Files", "Skyfalls", "Nothing Is True", "The Hope", "Healonsay")
	response := fixtureResponse("enter-fan", "Enter Shikari/The Sparkle Files", "flac",
		"01 - Skyfalls", "02 - Nothing Is True", "03 - The Hope", "04 - Healonsay")
	candidate := requireSingleCandidate(t, Evaluate(album, []Response{response}, Policy{}, false))
	if !candidate.Acceptable || candidate.NeedsReview {
		t.Fatalf("expected acceptable candidate: %#v", candidate)
	}
	if len(candidate.Files) != len(album.Tracks) {
		t.Fatalf("got %d files, want %d", len(candidate.Files), len(album.Tracks))
	}
	if _, ok := Best([]model.Candidate{candidate}); !ok {
		t.Fatal("Best did not select the valid fixture")
	}
}

func TestEvaluateBigFlowersAndCheapJewelsFixture(t *testing.T) {
	album := fixtureAlbum("Big Flowers", "The Shape of Things", "First Light", "Second Light")
	response := fixtureResponse("cheapjewels", "big flowers/the shape of things", "flac",
		"01 - First Light", "02 - Second Light")
	candidate := requireSingleCandidate(t, Evaluate(album, []Response{response}, Policy{}, false))
	if !candidate.Acceptable {
		t.Fatalf("expected Big Flowers candidate to be acceptable: %#v", candidate)
	}
	if candidate.Username != "cheapjewels" {
		t.Fatalf("got username %q, want cheapjewels", candidate.Username)
	}
}

func TestEvaluateMultiDiscFixture(t *testing.T) {
	album := fixtureMultiDiscAlbum()
	response := fixtureResponse("disc-peer", "Fixture Artist/Double Album", "flac",
		"CD1/01 - One", "CD1/02 - Two", "CD2/01 - Three", "CD2/02 - Four")
	candidate := requireSingleCandidate(t, Evaluate(album, []Response{response}, Policy{}, false))
	if !candidate.Acceptable {
		t.Fatalf("expected complete multi-disc release: %#v", candidate)
	}
	if len(candidate.Files) != 4 {
		t.Fatalf("got %d files, want 4", len(candidate.Files))
	}

	incomplete := fixtureResponse("disc-peer", "Fixture Artist/Double Album", "flac",
		"CD1/01 - One", "CD1/02 - Two")
	candidate = requireSingleCandidate(t, Evaluate(album, []Response{incomplete}, Policy{}, false))
	if candidate.Acceptable || !fixtureRejection(candidate, "incomplete_release") {
		t.Fatalf("expected incomplete multi-disc rejection: %#v", candidate)
	}
}

func TestEvaluatePunctuationAndDiacriticFixture(t *testing.T) {
	album := fixtureAlbum("Björk", "Homogenic", "Jóga", "Bachelorette")
	response := fixtureResponse("normalized", "bjork/homogenic!", "flac", "01 - Joga", "02 - Bachelorette")
	candidate := requireSingleCandidate(t, Evaluate(album, []Response{response}, Policy{}, false))
	if !candidate.Acceptable {
		t.Fatalf("expected normalized identity to match: %#v", candidate)
	}
}

func TestEvaluateWrongIdentityFixtures(t *testing.T) {
	album := fixtureAlbum("Enter Shikari", "The Sparkle Files", "Skyfalls", "Nothing Is True")
	wrongArtist := fixtureResponse("wrong-artist", "Other Artist/The Sparkle Files", "flac",
		"01 - Skyfalls", "02 - Nothing Is True")
	wrongAlbum := fixtureResponse("wrong-album", "Enter Shikari/Other Album", "flac",
		"01 - Skyfalls", "02 - Nothing Is True")
	candidates := Evaluate(album, []Response{wrongArtist, wrongAlbum}, Policy{}, false)
	if len(candidates) != 2 {
		t.Fatalf("got %d candidates, want 2", len(candidates))
	}
	foundArtist := false
	foundAlbum := false
	for _, candidate := range candidates {
		foundArtist = foundArtist || fixtureRejection(candidate, "artist_mismatch")
		foundAlbum = foundAlbum || fixtureRejection(candidate, "album_mismatch")
		if candidate.Acceptable {
			t.Fatalf("wrong identity was acceptable: %#v", candidate)
		}
	}
	if !foundArtist || !foundAlbum {
		t.Fatalf("missing identity rejection: %#v", candidates)
	}
	if _, ok := Best(candidates); ok {
		t.Fatal("Best selected a wrong-identity candidate")
	}
}

func TestEvaluateIncompleteAndNonAudioFixtures(t *testing.T) {
	album := fixtureAlbum("Enter Shikari", "The Sparkle Files", "Skyfalls", "Nothing Is True", "The Hope")
	incomplete := fixtureResponse("incomplete", "Enter Shikari/The Sparkle Files", "flac",
		"01 - Skyfalls", "02 - Nothing Is True")
	candidate := requireSingleCandidate(t, Evaluate(album, []Response{incomplete}, Policy{}, false))
	if !fixtureRejection(candidate, "incomplete_release") || candidate.Acceptable {
		t.Fatalf("expected incomplete rejection: %#v", candidate)
	}

	nonAudio := fixtureResponse("documents", "Enter Shikari/The Sparkle Files", "pdf", "01 - Skyfalls", "02 - Nothing Is True", "03 - The Hope")
	candidate = requireSingleCandidate(t, Evaluate(album, []Response{nonAudio}, Policy{}, false))
	if !fixtureRejection(candidate, "non_audio") || candidate.Acceptable {
		t.Fatalf("expected non-audio rejection: %#v", candidate)
	}
}

func TestEvaluateLowQualityValidFixture(t *testing.T) {
	album := fixtureAlbum("Enter Shikari", "The Sparkle Files", "Skyfalls", "Nothing Is True")
	names := []string{"01 - Skyfalls", "02 - Nothing Is True"}
	low := fixtureResponse("low-quality", "Enter Shikari/The Sparkle Files", "mp3", names...)
	for index := range low.Files {
		low.Files[index].BitRate = 128
		low.Files[index].Size = 3 * 1024 * 1024
	}
	candidate := requireSingleCandidate(t, Evaluate(album, []Response{low}, Policy{}, false))
	if !candidate.Acceptable {
		t.Fatalf("low-quality valid release was rejected: %#v", candidate)
	}

	high := fixtureResponse("high-quality", "Enter Shikari/The Sparkle Files", "flac", names...)
	for index := range high.Files {
		high.Files[index].BitDepth = 24
		high.Files[index].SampleRate = 192000
		high.Files[index].Size = 50 * 1024 * 1024
	}
	highCandidate := requireSingleCandidate(t, Evaluate(album, []Response{high}, Policy{}, false))
	if highCandidate.Score <= candidate.Score {
		t.Fatalf("quality did not affect ranking: high=%d low=%d", highCandidate.Score, candidate.Score)
	}
	best, ok := Best([]model.Candidate{candidate, highCandidate})
	if !ok || best.Username != "high-quality" {
		t.Fatalf("Best did not prefer the higher-quality valid release: %#v", best)
	}
}

func TestEvaluatePeerPreferencesAffectScoreWithoutVeto(t *testing.T) {
	album := fixtureAlbum("Enter Shikari", "The Sparkle Files", "Skyfalls", "Nothing Is True")
	names := []string{"01 - Skyfalls", "02 - Nothing Is True"}
	slow := fixtureResponse("slow-peer", "Enter Shikari/The Sparkle Files", "flac", names...)
	slow.QueueLength = 10
	slow.UploadSpeed = 100 * 1024
	fast := fixtureResponse("fast-peer", "Enter Shikari/The Sparkle Files", "flac", names...)
	fast.QueueLength = 0
	fast.UploadSpeed = 10 * 1024 * 1024
	policy := Policy{MaximumPeerQueue: 20}
	slowCandidate := requireSingleCandidate(t, Evaluate(album, []Response{slow}, policy, false))
	fastCandidate := requireSingleCandidate(t, Evaluate(album, []Response{fast}, policy, false))
	if !slowCandidate.Acceptable || !fastCandidate.Acceptable {
		t.Fatalf("peer preference vetoed a valid release: %#v %#v", slowCandidate, fastCandidate)
	}
	if fastCandidate.Score <= slowCandidate.Score {
		t.Fatalf("peer preferences did not affect ranking: fast=%d slow=%d", fastCandidate.Score, slowCandidate.Score)
	}
}

func TestEvaluateArtistOnlyEvidence(t *testing.T) {
	album := fixtureAlbum("Enter Shikari", "The Sparkle Files", "Skyfalls", "Nothing Is True")
	artistOnly := fixtureResponse("artist-only", "Enter Shikari", "flac", "Skyfalls", "Nothing Is True")
	candidate := requireSingleCandidate(t, Evaluate(album, []Response{artistOnly}, Policy{}, false))
	if !fixtureRejection(candidate, "artist_only_not_allowed") {
		t.Fatalf("expected disabled artist-only rejection: %#v", candidate)
	}
	candidate = requireSingleCandidate(t, Evaluate(album, []Response{artistOnly}, Policy{}, true))
	if !candidate.Acceptable {
		t.Fatalf("expected strong artist-only match: %#v", candidate)
	}

	weak := fixtureResponse("artist-only", "Enter Shikari", "flac", "Unrelated One", "Unrelated Two")
	candidate = requireSingleCandidate(t, Evaluate(album, []Response{weak}, Policy{}, true))
	if candidate.Acceptable || !fixtureRejection(candidate, "artist_only_insufficient") {
		t.Fatalf("expected weak artist-only rejection: %#v", candidate)
	}
}

func TestEvaluateLiveAndRemixEditionsRequireReview(t *testing.T) {
	album := fixtureAlbum("Enter Shikari", "The Sparkle Files", "Skyfalls", "Nothing Is True")
	tests := []struct{ name, folder string }{
		{name: "parenthetical live", folder: "Enter Shikari/The Sparkle Files (Live)"},
		{name: "remixes folder", folder: "Enter Shikari/The Sparkle Files Remixes"},
		{name: "trailing live folder", folder: "Enter Shikari/The Sparkle Files/Live"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			response := fixtureResponse("peer", test.folder, "flac", "01 - Skyfalls", "02 - Nothing Is True")
			candidate := requireSingleCandidate(t, Evaluate(album, []Response{response}, Policy{}, false))
			if !candidate.Acceptable || !candidate.NeedsReview {
				t.Fatalf("expected review for %s: %#v", test.folder, candidate)
			}
		})
	}
}

func TestEvaluateWantedLiveEditionAccepted(t *testing.T) {
	album := fixtureAlbum("Enter Shikari", "Live At Alexandra Palace", "Skyfalls", "Nothing Is True")
	response := fixtureResponse("peer", "Enter Shikari/Live At Alexandra Palace", "flac", "01 - Skyfalls", "02 - Nothing Is True")
	candidate := requireSingleCandidate(t, Evaluate(album, []Response{response}, Policy{}, false))
	if !candidate.Acceptable || candidate.NeedsReview {
		t.Fatalf("expected wanted live album to stay acceptable: %#v", candidate)
	}
}

func TestEvaluateEditionFoldersPassFormatGate(t *testing.T) {
	album := fixtureAlbum("Enter Shikari", "The Sparkle Files", "Skyfalls", "Nothing Is True")
	policy := Policy{AcceptedFormats: []string{"CD", "Digital Media", "Vinyl"}}
	tests := []struct{ name, folder string }{
		{name: "deluxe", folder: "Enter Shikari/The Sparkle Files (Deluxe Edition)"},
		{name: "remaster", folder: "Enter Shikari/The Sparkle Files (2011 Remaster)"},
		{name: "soundtrack", folder: "The Sparkle Files Soundtrack"},
		{name: "web", folder: "Enter Shikari/The Sparkle Files WEB FLAC"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			response := fixtureResponse("peer", test.folder, "flac", "01 - Skyfalls", "02 - Nothing Is True")
			candidate := requireSingleCandidate(t, Evaluate(album, []Response{response}, policy, false))
			if fixtureRejection(candidate, "format_not_accepted") {
				t.Fatalf("unexpected format rejection for %s: %#v", test.folder, candidate)
			}
		})
	}
}

func TestEvaluatePolicyFilters(t *testing.T) {
	album := fixtureAlbum("Enter Shikari", "The Sparkle Files", "Skyfalls", "Nothing Is True")
	names := []string{"01 - Skyfalls", "02 - Nothing Is True"}
	tests := []struct {
		name     string
		policy   Policy
		response Response
		code     string
	}{
		{name: "ignored user", policy: Policy{IgnoredUsers: []string{"ignored"}}, response: fixtureResponse("ignored", "Enter Shikari/The Sparkle Files", "flac", names...), code: "ignored_user"},
		{name: "country", policy: Policy{AcceptedCountries: []string{"Sweden"}}, response: fixtureResponse("peer", "Enter Shikari/The Sparkle Files", "flac", names...), code: "country_not_accepted"},
		{name: "title blacklist", policy: Policy{TitleBlacklist: []string{"sparkle"}}, response: fixtureResponse("peer", "Enter Shikari/The Sparkle Files", "flac", names...), code: "title_blacklist"},
		{name: "search blacklist", policy: Policy{SearchBlacklist: []string{"bootleg"}}, response: fixtureResponse("peer", "Enter Shikari/The Sparkle Files Bootleg", "flac", names...), code: "search_blacklist"},
		{name: "peer queue", policy: Policy{MaximumPeerQueue: 1}, response: fixtureResponse("peer", "Enter Shikari/The Sparkle Files", "flac", names...), code: "peer_queue_exceeded"},
		{name: "extension", policy: Policy{AllowedExtensions: []string{"flac"}}, response: fixtureResponse("peer", "Enter Shikari/The Sparkle Files", "mp3", names...), code: "extension_not_allowed"},
		{name: "release format", policy: Policy{AcceptedFormats: []string{"Vinyl"}}, response: fixtureResponse("peer", "Enter Shikari/The Sparkle Files", "flac", names...), code: "format_not_accepted"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			candidate := requireSingleCandidate(t, Evaluate(album, []Response{test.response}, test.policy, false))
			if !fixtureRejection(candidate, test.code) || candidate.Acceptable {
				t.Fatalf("missing %s rejection: %#v", test.code, candidate)
			}
		})
	}
}

func TestEvaluateLockedFiles(t *testing.T) {
	album := fixtureAlbum("Enter Shikari", "The Sparkle Files", "Skyfalls", "Nothing Is True")
	response := fixtureResponse("locked", "Enter Shikari/The Sparkle Files", "flac", "01 - Skyfalls", "02 - Nothing Is True")
	response.Files = nil
	response.LockedFiles = fixtureResponse("locked", "Enter Shikari/The Sparkle Files", "flac", "01 - Skyfalls", "02 - Nothing Is True").Files
	candidate := requireSingleCandidate(t, Evaluate(album, []Response{response}, Policy{}, false))
	if candidate.Acceptable || !fixtureRejection(candidate, "locked_file") {
		t.Fatalf("expected locked-file rejection: %#v", candidate)
	}
}

func TestEvaluateDeterministicIDs(t *testing.T) {
	album := fixtureAlbum("Enter Shikari", "The Sparkle Files", "Skyfalls", "Nothing Is True")
	first := fixtureResponse("Peer", "Enter Shikari/The Sparkle Files", "flac", "01 - Skyfalls", "02 - Nothing Is True")
	second := fixtureResponse("peer", "enter shikari/the sparkle files", "flac", "02 - Nothing Is True", "01 - Skyfalls")
	left := Evaluate(album, []Response{first}, Policy{}, false)
	right := Evaluate(album, []Response{second}, Policy{}, false)
	if len(left) != 1 || len(right) != 1 || left[0].ID != right[0].ID {
		t.Fatalf("candidate IDs are not deterministic: %#v %#v", left, right)
	}
}

func TestNormalizationAndTrackParsing(t *testing.T) {
	if got := normalizeText("  Björk—AC/DC & Jóga!  "); got != "bjork ac dc and joga" {
		t.Fatalf("unexpected normalization %q", got)
	}
	file := File{RemoteFilename: "Fixture Artist/Double Album/CD2/02 - Four.flac"}
	parsed := parseTrackName(file, 2)
	if parsed.disc != 2 || parsed.number != 2 || parsed.title != "Four" {
		t.Fatalf("unexpected track parse: %#v", parsed)
	}
}
