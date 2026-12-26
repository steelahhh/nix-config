package importer

import (
	"context"
	"fmt"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"soularr-go/internal/api"
	"soularr-go/internal/model"
)

const (
	manualImportTimeout       = 10 * time.Minute
	manualImportSettleTimeout = 30 * time.Second
)

var leadingTrackNumberPattern = regexp.MustCompile(`^\s*(\d{1,3})`)

type Importer struct {
	lidarr      api.LidarrAPI
	downloadDir string
}

func New(lidarr api.LidarrAPI, downloadDir string) *Importer {
	return &Importer{lidarr: lidarr, downloadDir: downloadDir}
}

func (i *Importer) Import(ctx context.Context, album model.Album, candidate model.Candidate, destination string) error {
	current, err := i.lidarr.Album(ctx, album.ID)
	if err != nil {
		return err
	}
	if current.Statistics.Complete() {
		return nil
	}
	selected, err := i.selectedFiles(candidate, destination)
	if err != nil {
		return err
	}
	if len(selected) == 0 {
		folder, err := i.folder(destination)
		if err != nil {
			return err
		}
		if _, err := i.lidarr.ManualImport(ctx, folder, album.ArtistID); err != nil {
			return err
		}
		return fmt.Errorf("no audio files selected for import")
	}
	resources, err := i.manualImportResources(ctx, selected, album.ArtistID)
	if err != nil {
		return err
	}
	usedIDs := make(map[int]bool)
	usedPaths := make(map[string]bool)
	usedTrackIDs := make(map[int]bool)
	usedAlbumTrackIDs := make(map[int]bool)
	files := make([]api.ManualImportFile, 0, len(selected))
	for _, file := range selected {
		resource, ok := findResource(resources, file, usedIDs, usedPaths)
		if !ok {
			return fmt.Errorf("lidarr did not return an unambiguous manual-import resource for %s", file.RemotePath)
		}
		if !i.containsDownloadPath(resource.Path) {
			return fmt.Errorf("manual-import resource %s is outside the download directory", resource.Path)
		}
		if resource.Artist.ID != album.ArtistID || resource.Album.ID != album.ID {
			return fmt.Errorf("manual-import resource belongs to artist %d album %d", resource.Artist.ID, resource.Album.ID)
		}
		if resource.AlbumReleaseID == 0 {
			return fmt.Errorf("manual-import resource %s has no album release", resource.Path)
		}
		if (resource.ID != 0 && usedIDs[resource.ID]) || usedPaths[resource.Path] {
			return fmt.Errorf("duplicate manual-import resource %s", resource.Path)
		}
		if resource.ID != 0 {
			usedIDs[resource.ID] = true
		}
		usedPaths[resource.Path] = true
		resourceTrackIDs, err := trackIDs(resource, album)
		if err != nil {
			return err
		}
		if err := validateManualImportRejections(resource, file.RemotePath, resourceTrackIDs, album.Tracks); err != nil {
			return err
		}
		for _, id := range resourceTrackIDs {
			if usedTrackIDs[id] {
				return fmt.Errorf("manual-import track %d is assigned more than once", id)
			}
			usedTrackIDs[id] = true
			albumTrackID := expectedTrackID(resource, id, album)
			if albumTrackID != 0 {
				if usedAlbumTrackIDs[albumTrackID] {
					return fmt.Errorf("manual-import album track %d is assigned more than once", albumTrackID)
				}
				usedAlbumTrackIDs[albumTrackID] = true
			}
		}
		files = append(files, api.ManualImportFile{
			Path:                    resource.Path,
			ArtistID:                album.ArtistID,
			AlbumID:                 album.ID,
			AlbumReleaseID:          resource.AlbumReleaseID,
			TrackIDs:                resourceTrackIDs,
			Quality:                 resource.Quality,
			ReleaseGroup:            resource.ReleaseGroup,
			IndexerFlags:            resource.IndexerFlags,
			DownloadID:              resource.DownloadID,
			DisableReleaseSwitching: false,
		})
	}
	command, err := i.lidarr.StartManualImport(ctx, files)
	if err != nil {
		return err
	}
	if command.ID <= 0 {
		return fmt.Errorf("lidarr returned an invalid manual-import command id")
	}
	return i.waitImported(ctx, album.ID, command.ID)
}

func validateManualImportRejections(resource api.ManualImportResource, remotePath string, ids []int, expected []model.Track) error {
	titleOnly := false
	for _, rejection := range resource.Rejections {
		if rejection.Type == "permanent" && strings.Contains(rejection.Reason, "Worst track match:") && strings.Contains(rejection.Reason, "[track title]") {
			titleOnly = true
			continue
		}
		return fmt.Errorf("lidarr rejected manual-import resource %s: %s", resource.Path, rejection.Reason)
	}
	if !titleOnly {
		return nil
	}
	matches := leadingTrackNumberPattern.FindStringSubmatch(path.Base(strings.ReplaceAll(remotePath, "\\", "/")))
	if len(matches) != 2 {
		return nil
	}
	number, err := strconv.Atoi(matches[1])
	if err != nil || number == 0 {
		return nil
	}
	for _, id := range ids {
		for _, track := range expected {
			if track.ID == id && trackNumberMatches(track, number) {
				return nil
			}
		}
		for _, track := range resource.Tracks {
			if track.ID == id && trackNumberMatches(track, number) && matchesAnyExpectedTrack(track, expected) {
				return nil
			}
		}
	}
	return fmt.Errorf("lidarr track mapping for %s does not match file track number %d", resource.Path, number)
}

func (i *Importer) folder(destination string) (string, error) {
	if destination == "" || filepath.IsAbs(destination) {
		return "", fmt.Errorf("invalid download destination %q", destination)
	}
	clean := filepath.Clean(destination)
	if clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("unsafe download destination %q", destination)
	}
	folder := filepath.Join(i.downloadDir, clean)
	rel, err := filepath.Rel(i.downloadDir, folder)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("download destination escapes download directory")
	}
	return folder, nil
}

func (i *Importer) selectedFiles(candidate model.Candidate, destination string) ([]model.FileRef, error) {
	selected := make([]model.FileRef, 0, len(candidate.Files))
	localPaths := make(map[string]bool)
	for _, file := range candidate.Files {
		if !isAudio(file.RemotePath) {
			continue
		}
		if file.LocalPath == "" {
			folderDestination := file.Destination
			if folderDestination == "" {
				folderDestination = destination
			}
			folder, err := i.folder(folderDestination)
			if err != nil {
				return nil, err
			}
			file.LocalPath = filepath.Join(folder, path.Base(strings.ReplaceAll(file.RemotePath, "\\", "/")))
		}
		if !i.containsDownloadPath(file.LocalPath) {
			return nil, fmt.Errorf("local path %s is outside the download directory", file.LocalPath)
		}
		file.LocalPath = filepath.Clean(file.LocalPath)
		if localPaths[file.LocalPath] {
			return nil, fmt.Errorf("duplicate local path %s", file.LocalPath)
		}
		localPaths[file.LocalPath] = true
		selected = append(selected, file)
	}
	return selected, nil
}

func (i *Importer) manualImportResources(ctx context.Context, files []model.FileRef, artistID int) ([]api.ManualImportResource, error) {
	folderSet := make(map[string]bool)
	for _, file := range files {
		folderSet[filepath.Dir(file.LocalPath)] = true
	}
	folders := make([]string, 0, len(folderSet))
	for folder := range folderSet {
		folders = append(folders, folder)
	}
	sort.Strings(folders)
	var resources []api.ManualImportResource
	for _, folder := range folders {
		folderResources, err := i.lidarr.ManualImport(ctx, folder, artistID)
		if err != nil {
			return nil, err
		}
		resources, err = mergeManualImportResources(resources, folderResources)
		if err != nil {
			return nil, err
		}
	}
	return resources, nil
}

func (i *Importer) containsDownloadPath(filePath string) bool {
	if !filepath.IsAbs(filePath) {
		return false
	}
	rel, err := filepath.Rel(i.downloadDir, filePath)
	if err != nil || rel == "." || rel == ".." || filepath.IsAbs(rel) {
		return false
	}
	return !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func mergeManualImportResources(current, additional []api.ManualImportResource) ([]api.ManualImportResource, error) {
	byPath := make(map[string]int, len(current)+len(additional))
	for index, resource := range current {
		if resource.Path == "" {
			return nil, fmt.Errorf("lidarr returned a manual-import resource without a path")
		}
		byPath[normalizedPath(resource.Path)] = index
	}
	for _, resource := range additional {
		if resource.Path == "" {
			return nil, fmt.Errorf("lidarr returned a manual-import resource without a path")
		}
		key := normalizedPath(resource.Path)
		if index, ok := byPath[key]; ok {
			if current[index].ID != resource.ID {
				return nil, fmt.Errorf("lidarr returned conflicting resources for %s", resource.Path)
			}
			continue
		}
		byPath[key] = len(current)
		current = append(current, resource)
	}
	return current, nil
}

func findResource(resources []api.ManualImportResource, file model.FileRef, usedIDs map[int]bool, usedPaths map[string]bool) (api.ManualImportResource, bool) {
	local := file.LocalPath
	if local == "" {
		local = path.Base(strings.ReplaceAll(file.RemotePath, "\\", "/"))
	}
	for _, resource := range resources {
		if (resource.ID != 0 && usedIDs[resource.ID]) || usedPaths[resource.Path] {
			continue
		}
		if normalizedPath(resource.Path) == normalizedPath(local) || normalizedPath(resource.Path) == normalizedPath(file.RemotePath) {
			return resource, true
		}
	}
	var match *api.ManualImportResource
	for index := range resources {
		resource := &resources[index]
		if (resource.ID != 0 && usedIDs[resource.ID]) || usedPaths[resource.Path] {
			continue
		}
		if !sameFileName(resource.Name, path.Base(local)) && !sameFileName(path.Base(normalizedPath(resource.Path)), path.Base(local)) {
			continue
		}
		if match != nil {
			return api.ManualImportResource{}, false
		}
		match = resource
	}
	if match != nil {
		return *match, true
	}
	return api.ManualImportResource{}, false
}

func normalizedPath(value string) string {
	return path.Clean(strings.ReplaceAll(value, "\\", "/"))
}

func sameFileName(left, right string) bool {
	if left == right {
		return true
	}
	return strings.TrimSuffix(left, path.Ext(left)) == strings.TrimSuffix(right, path.Ext(right))
}

func trackIDs(resource api.ManualImportResource, album model.Album) ([]int, error) {
	ids := append([]int(nil), resource.TrackIDs...)
	if len(ids) == 0 {
		for _, track := range resource.Tracks {
			if track.ID != 0 {
				ids = append(ids, track.ID)
			}
		}
	}
	if len(ids) == 0 || len(album.Tracks) == 0 {
		return nil, fmt.Errorf("lidarr resource %s has no usable track mapping", resource.Path)
	}
	expected := make(map[int]model.Track, len(album.Tracks))
	for _, track := range album.Tracks {
		if track.ID != 0 {
			expected[track.ID] = track
		}
	}
	releaseTracks := make(map[int]model.Track, len(resource.Tracks))
	for _, track := range resource.Tracks {
		if track.ID != 0 {
			releaseTracks[track.ID] = track
		}
	}
	seen := make(map[int]bool, len(ids))
	for _, id := range ids {
		track, ok := releaseTracks[id]
		if !ok {
			track, ok = expected[id]
		}
		if id == 0 || !ok || seen[id] || !trackBelongsToAlbum(track, album) {
			return nil, fmt.Errorf("lidarr resource %s has invalid track IDs", resource.Path)
		}
		if _, monitored := expected[id]; !monitored && !matchesAnyExpectedTrack(track, album.Tracks) {
			return nil, fmt.Errorf("lidarr resource %s has invalid track IDs", resource.Path)
		}
		seen[id] = true
	}
	return ids, nil
}

func expectedTrackID(resource api.ManualImportResource, id int, album model.Album) int {
	track, ok := releaseTrack(resource, id)
	if !ok {
		for _, candidate := range album.Tracks {
			if candidate.ID == id {
				track = candidate
				ok = true
				break
			}
		}
	}
	if !ok {
		return 0
	}
	for _, candidate := range album.Tracks {
		if track.ID == candidate.ID || trackMatchesExpected(track, candidate) {
			return candidate.ID
		}
	}
	return 0
}

func releaseTrack(resource api.ManualImportResource, id int) (model.Track, bool) {
	for _, track := range resource.Tracks {
		if track.ID == id {
			return track, true
		}
	}
	return model.Track{}, false
}

func trackBelongsToAlbum(track model.Track, album model.Album) bool {
	return (track.AlbumID == 0 || track.AlbumID == album.ID) &&
		(track.ArtistID == 0 || track.ArtistID == album.ArtistID)
}

func matchesAnyExpectedTrack(track model.Track, expected []model.Track) bool {
	for _, candidate := range expected {
		if trackMatchesExpected(track, candidate) {
			return true
		}
	}
	return false
}

func trackMatchesExpected(track, candidate model.Track) bool {
	if track.ID != 0 && track.ID == candidate.ID {
		return true
	}
	numberMatches := false
	if track.AbsoluteTrackNumber > 0 && candidate.AbsoluteTrackNumber > 0 {
		numberMatches = track.AbsoluteTrackNumber == candidate.AbsoluteTrackNumber
	} else if track.MediumNumber == candidate.MediumNumber && track.TrackNumber == candidate.TrackNumber {
		numberMatches = track.TrackNumber != ""
	}
	return numberMatches && compatibleTrackTitles(track.Title, candidate.Title)
}

func trackNumberMatches(track model.Track, number int) bool {
	if track.AbsoluteTrackNumber == number {
		return true
	}
	matches := leadingTrackNumberPattern.FindStringSubmatch(track.TrackNumber)
	if len(matches) != 2 {
		return false
	}
	trackNumber, err := strconv.Atoi(matches[1])
	return err == nil && trackNumber == number
}

func compatibleTrackTitles(left, right string) bool {
	left = importTitle(left)
	right = importTitle(right)
	if left == "" || right == "" {
		return false
	}
	if left == right {
		return true
	}
	shorter, longer := left, right
	if len(shorter) > len(longer) {
		shorter, longer = longer, shorter
	}
	return len([]rune(shorter)) >= 3 && strings.Contains(longer, shorter)
}

func importTitle(value string) string {
	var builder strings.Builder
	space := false
	for _, r := range strings.ToLower(value) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			if space && builder.Len() > 0 {
				builder.WriteByte(' ')
			}
			builder.WriteRune(r)
			space = false
		} else {
			space = true
		}
	}
	return builder.String()
}

func isAudio(filename string) bool {
	switch strings.ToLower(path.Ext(strings.ReplaceAll(filename, "\\", "/"))) {
	case ".flac", ".mp3", ".ogg", ".m4a", ".wav", ".aac", ".opus":
		return true
	default:
		return false
	}
}

func (i *Importer) waitImported(ctx context.Context, albumID, commandID int) error {
	deadline := time.Now().Add(manualImportTimeout)
	var commandCompletedAt time.Time
	for {
		album, err := i.lidarr.Album(ctx, albumID)
		if err != nil {
			return err
		}
		if album.Statistics.Complete() {
			return nil
		}
		command, err := i.lidarr.Command(ctx, commandID)
		if err != nil {
			return err
		}
		switch strings.ToLower(command.Status) {
		case "failed", "aborted", "cancelled", "orphaned":
			detail := command.Exception
			if detail == "" {
				detail = command.Message
			}
			if detail == "" {
				detail = command.Status
			}
			return fmt.Errorf("lidarr manual import command %d %s: %s", commandID, command.Status, detail)
		case "completed":
			if commandCompletedAt.IsZero() {
				commandCompletedAt = time.Now()
			}
		}
		if !commandCompletedAt.IsZero() && time.Since(commandCompletedAt) > manualImportSettleTimeout {
			return fmt.Errorf("lidarr import for album %d was not reflected after command %d completed", albumID, commandID)
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("lidarr import for album %d was not reflected", albumID)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second):
		}
	}
}
