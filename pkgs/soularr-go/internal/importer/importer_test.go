package importer

import (
	"context"
	"path/filepath"
	"testing"

	"soularr-go/internal/api"
	"soularr-go/internal/model"
)

type stubLidarr struct {
	album             model.Album
	resources         []api.ManualImportResource
	resourcesByFolder map[string][]api.ManualImportResource
	manualFolders     []string
	manualCalls       int
	importCalls       int
	files             []api.ManualImportFile
	commandStatus     string
	commandException  string
}

func (s *stubLidarr) MissingAlbums(context.Context) ([]model.Album, error) {
	return []model.Album{s.album}, nil
}

func (s *stubLidarr) Tracks(context.Context, int) ([]model.Track, error) {
	return s.album.Tracks, nil
}

func (s *stubLidarr) Album(context.Context, int) (model.Album, error) {
	return s.album, nil
}

func (s *stubLidarr) ManualImport(_ context.Context, folder string, _ int) ([]api.ManualImportResource, error) {
	s.manualCalls++
	s.manualFolders = append(s.manualFolders, folder)
	if s.resourcesByFolder != nil {
		return s.resourcesByFolder[folder], nil
	}
	return s.resources, nil
}

func (s *stubLidarr) StartManualImport(_ context.Context, files []api.ManualImportFile) (api.CommandResource, error) {
	s.importCalls++
	s.files = files
	status := s.commandStatus
	if status == "" {
		status = "completed"
	}
	if len(files) > 0 && status == "completed" {
		s.album.Statistics.TrackFileCount = len(s.album.Tracks)
		s.album.Statistics.TrackCount = len(s.album.Tracks)
		s.album.Statistics.TotalTrackCount = len(s.album.Tracks)
	}
	return api.CommandResource{ID: s.importCalls, Name: "ManualImport", Status: status, Exception: s.commandException}, nil
}

func (s *stubLidarr) Command(_ context.Context, id int) (api.CommandResource, error) {
	status := s.commandStatus
	if status == "" {
		status = "completed"
	}
	return api.CommandResource{ID: id, Name: "ManualImport", Status: status, Exception: s.commandException}, nil
}

func TestImportUsesVerifiedManualImportPayload(t *testing.T) {
	album := importerFixtureAlbum()
	local := "/downloads/soularr-go/1-album/01 - One.flac"
	client := &stubLidarr{album: album}
	client.resources = []api.ManualImportResource{{
		ID:             11,
		Path:           local,
		Name:           "01 - One.flac",
		Size:           10,
		Artist:         model.Artist{ID: album.ArtistID},
		Album:          model.Album{ID: album.ID},
		AlbumReleaseID: 8,
		Tracks:         []model.Track{album.Tracks[0]},
		TrackIDs:       []int{album.Tracks[0].ID},
	}}
	candidate := model.Candidate{Files: []model.FileRef{{Username: "peer", RemotePath: "Artist/Album/01 - One.flac", LocalPath: local, Size: 10}}}
	if err := New(client, "/downloads").Import(context.Background(), album, candidate, "soularr-go/1-album"); err != nil {
		t.Fatalf("Import returned error: %v", err)
	}
	if client.importCalls != 1 || len(client.files) != 1 {
		t.Fatalf("import calls = %d, files = %d", client.importCalls, len(client.files))
	}
	file := client.files[0]
	if file.ArtistID != album.ArtistID || file.AlbumID != album.ID || file.AlbumReleaseID != 8 {
		t.Fatalf("import IDs were not explicit: %#v", file)
	}
	if file.DisableReleaseSwitching {
		t.Fatalf("import changed the album release policy: %#v", file)
	}
	if len(file.TrackIDs) != 1 || file.TrackIDs[0] != album.Tracks[0].ID {
		t.Fatalf("track mapping was not preserved: %#v", file.TrackIDs)
	}
}

func TestImportSkipsAlreadyImportedAlbum(t *testing.T) {
	album := importerFixtureAlbum()
	album.Statistics.TrackFileCount = len(album.Tracks)
	client := &stubLidarr{album: album}
	if err := New(client, "/downloads").Import(context.Background(), album, model.Candidate{}, "soularr-go/1-album"); err != nil {
		t.Fatalf("Import returned error: %v", err)
	}
	if client.manualCalls != 0 || client.importCalls != 0 {
		t.Fatalf("duplicate import was attempted: manual=%d import=%d", client.manualCalls, client.importCalls)
	}
}

func TestImportDoesNotSkipPartialAlbum(t *testing.T) {
	album := importerFixtureAlbum()
	album.Statistics.TrackFileCount = 1
	client := &stubLidarr{album: album}
	if err := New(client, "/downloads").Import(context.Background(), album, model.Candidate{}, "soularr-go/1-album"); err == nil {
		t.Fatal("partial album was treated as complete")
	}
	if client.manualCalls != 1 {
		t.Fatalf("partial album did not reach manual import: calls = %d", client.manualCalls)
	}
}

func TestImportRejectsWrongAlbumResource(t *testing.T) {
	album := importerFixtureAlbum()
	local := "/downloads/soularr-go/1-album/01 - One.flac"
	client := &stubLidarr{album: album}
	client.resources = []api.ManualImportResource{{
		ID:     11,
		Path:   local,
		Name:   "01 - One.flac",
		Album:  model.Album{ID: album.ID + 1},
		Artist: model.Artist{ID: album.ArtistID},
	}}
	candidate := model.Candidate{Files: []model.FileRef{{Username: "peer", RemotePath: "Artist/Album/01 - One.flac", LocalPath: local, Size: 10}}}
	if err := New(client, "/downloads").Import(context.Background(), album, candidate, "soularr-go/1-album"); err == nil {
		t.Fatal("expected wrong-album rejection")
	}
	if client.importCalls != 0 {
		t.Fatal("wrong-album resource was imported")
	}
}

func TestImportUsesDistinctResourcesForMultiDiscFiles(t *testing.T) {
	album := importerFixtureAlbum()
	first := "/downloads/soularr-go/1-album/CD1/01 - Intro.flac"
	second := "/downloads/soularr-go/1-album/CD2/01 - Intro.flac"
	client := &stubLidarr{album: album}
	client.resources = []api.ManualImportResource{
		{ID: 11, Path: first, Name: "01 - Intro", Artist: model.Artist{ID: album.ArtistID}, Album: model.Album{ID: album.ID}, AlbumReleaseID: 8, TrackIDs: []int{1}},
		{ID: 12, Path: second, Name: "01 - Intro", Artist: model.Artist{ID: album.ArtistID}, Album: model.Album{ID: album.ID}, AlbumReleaseID: 8, TrackIDs: []int{2}},
	}
	candidate := model.Candidate{Files: []model.FileRef{
		{Username: "peer", RemotePath: "Artist/Album/CD1/01 - Intro.flac", LocalPath: first, Size: 10},
		{Username: "peer", RemotePath: "Artist/Album/CD2/01 - Intro.flac", LocalPath: second, Size: 10},
	}}
	if err := New(client, "/downloads").Import(context.Background(), album, candidate, "soularr-go/1-album"); err != nil {
		t.Fatalf("Import returned error: %v", err)
	}
	if len(client.files) != 2 || client.files[0].Path == client.files[1].Path {
		t.Fatalf("multi-disc resources were not kept distinct: %#v", client.files)
	}
}

func TestImportRejectsUnmappedTracks(t *testing.T) {
	album := importerFixtureAlbum()
	local := "/downloads/soularr-go/1-album/01 - One.flac"
	client := &stubLidarr{album: album}
	client.resources = []api.ManualImportResource{{
		ID: 11, Path: local, Name: "01 - One.flac",
		Artist: model.Artist{ID: album.ArtistID}, Album: model.Album{ID: album.ID}, AlbumReleaseID: 8,
	}}
	candidate := model.Candidate{Files: []model.FileRef{{Username: "peer", RemotePath: "Artist/Album/01 - One.flac", LocalPath: local, Size: 10}}}
	if err := New(client, "/downloads").Import(context.Background(), album, candidate, "soularr-go/1-album"); err == nil {
		t.Fatal("import guessed track IDs for an unmapped resource")
	}
	if client.importCalls != 0 {
		t.Fatal("unmapped resource was imported")
	}
}

func TestImportRejectsAmbiguousBasenameResources(t *testing.T) {
	album := importerFixtureAlbum()
	client := &stubLidarr{album: album}
	client.resources = []api.ManualImportResource{
		{ID: 11, Path: "/downloads/CD1/01 - Intro.flac", Name: "01 - Intro"},
		{ID: 12, Path: "/downloads/CD2/01 - Intro.flac", Name: "01 - Intro"},
	}
	candidate := model.Candidate{Files: []model.FileRef{
		{Username: "peer", RemotePath: "Artist/Album/CD1/01 - Intro.flac", Size: 10},
		{Username: "peer", RemotePath: "Artist/Album/CD2/01 - Intro.flac", Size: 10},
	}}
	if err := New(client, "/downloads").Import(context.Background(), album, candidate, "soularr-go/1-album"); err == nil {
		t.Fatal("expected ambiguous multi-disc resources to be rejected")
	}
	if client.importCalls != 0 {
		t.Fatal("ambiguous resources were imported")
	}
}

func TestImportAllowsTitleOnlyRejectionWithExplicitMapping(t *testing.T) {
	album := importerFixtureAlbum()
	local := "/downloads/soularr-go/1-album/01 - One.flac"
	client := &stubLidarr{album: album}
	client.resources = []api.ManualImportResource{{
		ID: 11, Path: local, Name: "01 - One.flac",
		Artist: model.Artist{ID: album.ArtistID}, Album: model.Album{ID: album.ID}, AlbumReleaseID: 8,
		TrackIDs:   []int{album.Tracks[0].ID},
		Rejections: []api.ManualImportRejection{{Type: "permanent", Reason: "Worst track match: 57.1% vs 60% [track title]"}},
	}}
	candidate := model.Candidate{Files: []model.FileRef{{Username: "peer", RemotePath: "Artist/Album/01 - One.flac", LocalPath: local, Size: 10}}}
	if err := New(client, "/downloads").Import(context.Background(), album, candidate, "soularr-go/1-album"); err != nil {
		t.Fatalf("title-only rejection blocked an explicit mapping: %v", err)
	}
}

func TestImportRejectsNonTitleRejection(t *testing.T) {
	album := importerFixtureAlbum()
	local := "/downloads/soularr-go/1-album/01 - One.flac"
	client := &stubLidarr{album: album}
	client.resources = []api.ManualImportResource{{
		ID: 11, Path: local, Name: "01 - One.flac",
		Artist: model.Artist{ID: album.ArtistID}, Album: model.Album{ID: album.ID}, AlbumReleaseID: 8,
		TrackIDs:   []int{album.Tracks[0].ID},
		Rejections: []api.ManualImportRejection{{Type: "permanent", Reason: "Album match is not close enough [artist, album, country]"}},
	}}
	candidate := model.Candidate{Files: []model.FileRef{{Username: "peer", RemotePath: "Artist/Album/01 - One.flac", LocalPath: local, Size: 10}}}
	if err := New(client, "/downloads").Import(context.Background(), album, candidate, "soularr-go/1-album"); err == nil {
		t.Fatal("non-title rejection was ignored")
	}
	if client.importCalls != 0 {
		t.Fatal("rejected resource was submitted")
	}
}

func TestImportRejectsMismatchedTitleOverrideMapping(t *testing.T) {
	album := importerFixtureAlbum()
	local := "/downloads/soularr-go/1-album/02 - Two.flac"
	client := &stubLidarr{album: album}
	client.resources = []api.ManualImportResource{{
		ID: 11, Path: local, Name: "02 - Two.flac",
		Artist: model.Artist{ID: album.ArtistID}, Album: model.Album{ID: album.ID}, AlbumReleaseID: 8,
		TrackIDs:   []int{album.Tracks[0].ID},
		Rejections: []api.ManualImportRejection{{Type: "permanent", Reason: "Worst track match: 57.1% vs 60% [track title]"}},
	}}
	candidate := model.Candidate{Files: []model.FileRef{{Username: "peer", RemotePath: "Artist/Album/02 - Two.flac", LocalPath: local, Size: 10}}}
	if err := New(client, "/downloads").Import(context.Background(), album, candidate, "soularr-go/1-album"); err == nil {
		t.Fatal("mismatched track-number mapping was accepted")
	}
	if client.importCalls != 0 {
		t.Fatal("mismatched mapping was submitted")
	}
}

func TestImportReportsCommandFailure(t *testing.T) {
	album := importerFixtureAlbum()
	local := "/downloads/soularr-go/1-album/01 - One.flac"
	client := &stubLidarr{album: album, commandStatus: "failed", commandException: "copy failed"}
	client.resources = []api.ManualImportResource{{
		ID: 11, Path: local, Name: "01 - One.flac",
		Artist: model.Artist{ID: album.ArtistID}, Album: model.Album{ID: album.ID}, AlbumReleaseID: 8,
		TrackIDs: []int{album.Tracks[0].ID},
	}}
	candidate := model.Candidate{Files: []model.FileRef{{Username: "peer", RemotePath: "Artist/Album/01 - One.flac", LocalPath: local, Size: 10}}}
	if err := New(client, "/downloads").Import(context.Background(), album, candidate, "soularr-go/1-album"); err == nil {
		t.Fatal("failed command was reported as imported")
	}
}

func TestImportScansOnlySelectedReleaseFolders(t *testing.T) {
	album := importerFixtureAlbum()
	first := "/downloads/soularr-go/1-album/release-one/01 - One.flac"
	second := "/downloads/soularr-go/1-album/release-two/02 - Two.flac"
	firstResource := api.ManualImportResource{
		ID: 11, Path: first, Name: "01 - One.flac",
		Artist: model.Artist{ID: album.ArtistID}, Album: model.Album{ID: album.ID}, AlbumReleaseID: 8,
		Tracks: []model.Track{album.Tracks[0]}, TrackIDs: []int{album.Tracks[0].ID},
	}
	secondResource := api.ManualImportResource{
		ID: 12, Path: second, Name: "02 - Two.flac",
		Artist: model.Artist{ID: album.ArtistID}, Album: model.Album{ID: album.ID}, AlbumReleaseID: 9,
		Tracks: []model.Track{album.Tracks[1]}, TrackIDs: []int{album.Tracks[1].ID},
	}
	client := &stubLidarr{album: album, resourcesByFolder: map[string][]api.ManualImportResource{
		filepath.Dir(first):  {firstResource},
		filepath.Dir(second): {secondResource},
	}}
	candidate := model.Candidate{Files: []model.FileRef{
		{RemotePath: "Artist/Album/release-one/01 - One.flac", LocalPath: first},
		{RemotePath: "Artist/Album/release-two/02 - Two.flac", LocalPath: second},
	}}
	if err := New(client, "/downloads").Import(context.Background(), album, candidate, "soularr-go/1-album"); err != nil {
		t.Fatalf("Import returned error: %v", err)
	}
	if client.manualCalls != 2 || len(client.manualFolders) != 2 {
		t.Fatalf("manual import calls = %d, folders = %#v", client.manualCalls, client.manualFolders)
	}
	for _, folder := range client.manualFolders {
		if folder == "/downloads/soularr-go/1-album" {
			t.Fatalf("import scanned the album root: %#v", client.manualFolders)
		}
	}
	if len(client.files) != 2 || client.files[0].Path != first || client.files[1].Path != second {
		t.Fatalf("wrong release resources were submitted: %#v", client.files)
	}
}

func TestImportAcceptsReleaseSpecificTrackIDs(t *testing.T) {
	album := importerFixtureAlbum()
	local := "/downloads/soularr-go/1-album/release/01 - One.flac"
	releaseTrack := model.Track{ID: 101, AlbumID: album.ID, ArtistID: album.ArtistID, Title: "One", TrackNumber: "A1", AbsoluteTrackNumber: 1, MediumNumber: 1}
	client := &stubLidarr{album: album}
	client.resources = []api.ManualImportResource{{
		ID: 11, Path: local, Name: "01 - One.flac",
		Artist: model.Artist{ID: album.ArtistID}, Album: model.Album{ID: album.ID}, AlbumReleaseID: 8,
		Tracks: []model.Track{releaseTrack},
	}}
	candidate := model.Candidate{Files: []model.FileRef{{RemotePath: "Artist/Album/release/01 - One.flac", LocalPath: local}}}
	if err := New(client, "/downloads").Import(context.Background(), album, candidate, "soularr-go/1-album"); err != nil {
		t.Fatalf("Import rejected a valid release-specific track: %v", err)
	}
	if len(client.files) != 1 || len(client.files[0].TrackIDs) != 1 || client.files[0].TrackIDs[0] != releaseTrack.ID {
		t.Fatalf("release-specific track ID was not preserved: %#v", client.files)
	}
}

func TestImportRejectsDuplicateAlbumTrackAcrossReleases(t *testing.T) {
	album := importerFixtureAlbum()
	first := "/downloads/soularr-go/1-album/release-one/01 - One.flac"
	second := "/downloads/soularr-go/1-album/release-two/01 - One.flac"
	resource := func(id int, path string, releaseID, trackID int) api.ManualImportResource {
		return api.ManualImportResource{
			ID: id, Path: path, Name: "01 - One.flac",
			Artist: model.Artist{ID: album.ArtistID}, Album: model.Album{ID: album.ID}, AlbumReleaseID: releaseID,
			Tracks: []model.Track{{ID: trackID, AlbumID: album.ID, ArtistID: album.ArtistID, Title: "One", TrackNumber: "A1", AbsoluteTrackNumber: 1, MediumNumber: 1}},
		}
	}
	client := &stubLidarr{album: album, resourcesByFolder: map[string][]api.ManualImportResource{
		filepath.Dir(first):  {resource(11, first, 8, 101)},
		filepath.Dir(second): {resource(12, second, 9, 102)},
	}}
	candidate := model.Candidate{Files: []model.FileRef{
		{RemotePath: "Artist/Album/release-one/01 - One.flac", LocalPath: first},
		{RemotePath: "Artist/Album/release-two/01 - One.flac", LocalPath: second},
	}}
	if err := New(client, "/downloads").Import(context.Background(), album, candidate, "soularr-go/1-album"); err == nil {
		t.Fatal("duplicate album track assignment was accepted")
	}
	if client.importCalls != 0 {
		t.Fatal("duplicate track assignment was submitted")
	}
}

func importerFixtureAlbum() model.Album {
	album := model.Album{
		ID:       1,
		ArtistID: 7,
		Title:    "Album",
		Artist:   model.Artist{ID: 7, ArtistName: "Artist"},
		Tracks: []model.Track{
			{ID: 1, AlbumID: 1, ArtistID: 7, Title: "One", TrackNumber: "1", AbsoluteTrackNumber: 1, MediumNumber: 1},
			{ID: 2, AlbumID: 1, ArtistID: 7, Title: "Two", TrackNumber: "2", AbsoluteTrackNumber: 2, MediumNumber: 1},
		},
	}
	album.Statistics.TrackCount = len(album.Tracks)
	album.Statistics.TotalTrackCount = len(album.Tracks)
	return album
}

var _ api.LidarrAPI = (*stubLidarr)(nil)
