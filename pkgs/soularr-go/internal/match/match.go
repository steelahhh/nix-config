package match

import (
	"crypto/sha256"
	"encoding/hex"
	"sort"
	"strconv"
	"strings"

	"soularr-go/internal/model"
)

type peerInfo struct {
	username    string
	country     string
	queueLength int64
	uploadSpeed int64
}

type releaseFile struct {
	file          File
	username      string
	remotePath    string
	parentFolder  string
	releaseFolder string
	disc          int
	parsed        parsedTrackName
	extension     string
	audio         bool
}

type releaseGroup struct {
	key         string
	username    string
	folder      string
	files       []releaseFile
	lockedFiles []releaseFile
	peers       []peerInfo
}

func Evaluate(album model.Album, responses []Response, policy Policy, allowArtistOnly bool) []model.Candidate {
	groups := buildReleaseGroups(responses)
	expected := buildExpectedTracks(album)
	keys := make([]string, 0, len(groups))
	for key := range groups {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	candidates := make([]model.Candidate, 0, len(keys))
	for _, key := range keys {
		candidates = append(candidates, evaluateRelease(album, groups[key], expected, policy, allowArtistOnly))
	}
	sortCandidates(candidates)
	return candidates
}

func buildReleaseGroups(responses []Response) map[string]*releaseGroup {
	groups := make(map[string]*releaseGroup)
	for _, response := range responses {
		for _, locked := range []bool{false, true} {
			files := response.Files
			if locked {
				files = response.LockedFiles
			}
			for _, file := range files {
				remotePath := cleanRemotePath(remoteName(file))
				if remotePath == "" {
					continue
				}
				parent := parentFolder(remotePath)
				disc, releaseFolder, collapsed := discFromFolder(parent)
				if !collapsed {
					releaseFolder = parent
					disc = 0
				}
				key := normalizeText(response.Username) + "\x00" + normalizedPathKey(releaseFolder)
				group := groups[key]
				if group == nil {
					group = &releaseGroup{key: key}
					groups[key] = group
				}
				group.username = preferredString(group.username, strings.TrimSpace(response.Username))
				group.folder = preferredString(group.folder, releaseFolder)
				peer := peerInfo{
					username:    strings.TrimSpace(response.Username),
					country:     strings.TrimSpace(response.Country),
					queueLength: response.QueueLength,
					uploadSpeed: response.UploadSpeed,
				}
				group.peers = append(group.peers, peer)
				item := releaseFile{
					file:          file,
					username:      strings.TrimSpace(response.Username),
					remotePath:    remotePath,
					parentFolder:  parent,
					releaseFolder: releaseFolder,
					disc:          disc,
					extension:     fileExtension(file),
				}
				item.parsed = parseTrackName(file, disc)
				item.audio = audioFile(item)
				if locked || lockedFile(file) {
					group.lockedFiles = append(group.lockedFiles, item)
				} else {
					group.files = append(group.files, item)
				}
			}
		}
	}
	for _, group := range groups {
		group.files = deduplicateFiles(group.files)
		group.lockedFiles = deduplicateFiles(group.lockedFiles)
		group.peers = deduplicatePeers(group.peers)
	}
	return groups
}

func parentFolder(remotePath string) string {
	index := strings.LastIndex(remotePath, "/")
	if index < 0 {
		return ""
	}
	if index == 0 {
		return "/"
	}
	return remotePath[:index]
}

func preferredString(current, value string) string {
	if current == "" {
		return value
	}
	if value == "" {
		return current
	}
	if value < current {
		return value
	}
	return current
}

func audioFile(file releaseFile) bool {
	if knownAudioExtension(file.extension) {
		return true
	}
	if knownNonAudioExtension(file.extension) {
		return false
	}
	if bitRate(file.file) > 0 || file.file.BitDepth > 0 || file.file.SampleRate > 0 {
		return true
	}
	if file.extension == "" && (file.parsed.hasNumber || file.parsed.title != "") {
		return true
	}
	return false
}

func knownAudioExtension(extension string) bool {
	switch extension {
	case "flac", "mp3", "ogg", "oga", "opus", "m4a", "mp4", "aac", "wav", "wave", "wma", "alac", "aiff", "aif", "ape", "mpc", "wv", "dff", "dsf", "tak", "shn":
		return true
	}
	return false
}

func knownNonAudioExtension(extension string) bool {
	switch extension {
	case "txt", "nfo", "pdf", "jpg", "jpeg", "png", "gif", "bmp", "tif", "tiff", "webp", "cue", "log", "m3u", "m3u8", "sfv", "md5", "zip", "rar", "7z", "exe", "dll", "iso", "html", "htm", "xml", "json", "doc", "docx", "rtf", "lrc", "srt", "sub", "idx":
		return true
	}
	return false
}

func deduplicateFiles(files []releaseFile) []releaseFile {
	byPath := make(map[string]releaseFile, len(files))
	for _, file := range files {
		key := normalizeText(file.username) + "\x00" + normalizedPathKey(file.remotePath)
		current, ok := byPath[key]
		if !ok || betterFile(file, current) {
			byPath[key] = file
		}
	}
	result := make([]releaseFile, 0, len(byPath))
	for _, file := range byPath {
		result = append(result, file)
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].remotePath != result[j].remotePath {
			return result[i].remotePath < result[j].remotePath
		}
		if result[i].username != result[j].username {
			return result[i].username < result[j].username
		}
		return result[i].file.RemoteFilename < result[j].file.RemoteFilename
	})
	return result
}

func betterFile(left, right releaseFile) bool {
	if left.file.Size != right.file.Size {
		return left.file.Size > right.file.Size
	}
	if bitRate(left.file) != bitRate(right.file) {
		return bitRate(left.file) > bitRate(right.file)
	}
	if left.file.BitDepth != right.file.BitDepth {
		return left.file.BitDepth > right.file.BitDepth
	}
	if left.file.SampleRate != right.file.SampleRate {
		return left.file.SampleRate > right.file.SampleRate
	}
	if left.extension != right.extension {
		return left.extension < right.extension
	}
	if remoteName(left.file) != remoteName(right.file) {
		return remoteName(left.file) < remoteName(right.file)
	}
	return left.remotePath < right.remotePath
}

func deduplicatePeers(peers []peerInfo) []peerInfo {
	unique := make(map[peerInfo]struct{}, len(peers))
	for _, peer := range peers {
		unique[peer] = struct{}{}
	}
	result := make([]peerInfo, 0, len(unique))
	for peer := range unique {
		result = append(result, peer)
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].queueLength != result[j].queueLength {
			return result[i].queueLength < result[j].queueLength
		}
		if result[i].uploadSpeed != result[j].uploadSpeed {
			return result[i].uploadSpeed > result[j].uploadSpeed
		}
		if result[i].username != result[j].username {
			return result[i].username < result[j].username
		}
		return result[i].country < result[j].country
	})
	return result
}

func evaluateRelease(album model.Album, group *releaseGroup, expected []expectedTrack, policy Policy, allowArtistOnly bool) model.Candidate {
	assessment := assessTracks(expected, group.files)
	identity := assessIdentity(album, group)
	rejections := policyRejections(album, group, policy)
	reviewReasons := make([]string, 0)

	if identity.artistConflict && identity.albumConflict {
		rejections = addRejection(rejections, "conflicting_identity", "artist and album identity conflict")
	} else if identity.artistConflict {
		rejections = addRejection(rejections, "artist_mismatch", "release artist does not match "+album.Artist.ArtistName)
	} else if identity.albumConflict {
		rejections = addRejection(rejections, "album_mismatch", "release album does not match "+album.Title)
	}

	if len(group.files) > 0 && assessment.audioCount == 0 || len(group.files) == 0 && len(group.lockedFiles) > 0 && !hasLockedAudio(group.lockedFiles) {
		rejections = addRejection(rejections, "non_audio", "release contains no supported audio files")
	}
	lockedAudioNeeded := hasLockedAudio(group.lockedFiles) && (assessment.audioCount == 0 || expectedCount(expected) > 0 && assessment.matched < expectedCount(expected))
	if lockedAudioNeeded {
		rejections = addRejection(rejections, "locked_file", "locked audio files cannot be downloaded")
	}
	if expectedCount(expected) > 0 && assessment.matched < expectedCount(expected) {
		rejections = addRejection(rejections, "incomplete_release", "matched "+strconv.Itoa(assessment.matched)+" of "+strconv.Itoa(expectedCount(expected))+" expected tracks")
	}

	identityReview := false
	switch {
	case identity.artistConflict || identity.albumConflict:
	case identity.artistEvidence && identity.albumEvidence:
	case identity.albumEvidence:
	case identity.artistEvidence:
		if !allowArtistOnly {
			rejections = addRejection(rejections, "artist_only_not_allowed", "artist-only result fallback is disabled")
		} else if !assessment.full || !assessment.strong {
			if assessment.matched == 0 {
				rejections = addRejection(rejections, "artist_only_insufficient", "artist-only result lacks matching track evidence")
			} else {
				identityReview = true
				reviewReasons = append(reviewReasons, "artist-only result needs stronger track evidence")
			}
		}
	default:
		if identity.unrelated {
			rejections = addRejection(rejections, "identity_mismatch", "release identity does not match the requested album")
		} else if assessment.full && assessment.titleMatches > 0 {
			identityReview = true
			reviewReasons = append(reviewReasons, "track matches need artist or album identity evidence")
		} else {
			rejections = addRejection(rejections, "identity_mismatch", "release identity does not match the requested album")
		}
	}

	if expectedCount(expected) == 0 && assessment.audioCount > 0 {
		identityReview = true
		reviewReasons = append(reviewReasons, "expected track list is unavailable")
	}
	if assessment.ambiguous {
		identityReview = true
		reviewReasons = append(reviewReasons, "track numbers or titles are ambiguous")
	}
	if assessment.extra > 0 && assessment.full {
		identityReview = true
		reviewReasons = append(reviewReasons, "release contains unmatched audio tracks")
	}
	if editionVariant(album, group) {
		identityReview = true
		reviewReasons = append(reviewReasons, "release looks like a live or remix edition of the wanted album")
	}

	candidate := model.Candidate{
		ID:       candidateID(album, group),
		Username: group.username,
		Folder:   group.folder,
		Files:    makeFileRefs(group.files),
		Score:    scoreRelease(album, group, policy, identity, assessment),
	}
	candidate.Rejections = sortedRejections(rejections)
	candidate.NeedsReview = identityReview && len(candidate.Rejections) == 0
	candidate.Acceptable = len(candidate.Rejections) == 0
	candidate.Reasons = candidateReasons(album, group, identity, assessment, candidate, reviewReasons)
	return candidate
}

func hasLockedAudio(files []releaseFile) bool {
	for _, file := range files {
		if file.audio {
			return true
		}
	}
	return false
}

func candidateID(album model.Album, group *releaseGroup) string {
	key := strconv.Itoa(album.ID) + "\x00" + normalizeText(album.Artist.ArtistName) + "\x00" + normalizeText(album.Title) + "\x00" + group.key
	sum := sha256.Sum256([]byte(key))
	return hex.EncodeToString(sum[:])
}

func makeFileRefs(files []releaseFile) []model.FileRef {
	result := make([]model.FileRef, 0, len(files))
	for _, file := range files {
		result = append(result, model.FileRef{
			Username:   file.username,
			RemotePath: file.remotePath,
			Size:       file.file.Size,
		})
	}
	return result
}

func candidateReasons(album model.Album, group *releaseGroup, identity identityAssessment, assessment trackAssessment, candidate model.Candidate, reviewReasons []string) []string {
	reasons := make([]string, 0)
	if identity.artistEvidence {
		reasons = append(reasons, "artist identity matched")
	}
	if identity.albumEvidence {
		reasons = append(reasons, "album identity matched")
	}
	if expectedCount(assessment.expected) > 0 {
		reasons = append(reasons, "expected-track coverage "+strconv.Itoa(assessment.matched)+"/"+strconv.Itoa(expectedCount(assessment.expected)))
	} else {
		reasons = append(reasons, "expected-track coverage unavailable")
	}
	if candidate.NeedsReview {
		reasons = append(reasons, "review: "+strings.Join(reviewReasons, "; "))
	} else if candidate.Acceptable {
		reasons = append(reasons, "accepted: identity, coverage, and policy checks passed")
	} else {
		for _, rejection := range candidate.Rejections {
			reasons = append(reasons, "rejected "+rejection.Code+": "+rejection.Detail)
		}
	}
	if len(group.peers) > 0 {
		reasons = append(reasons, "peer queue and upload speed affect ranking only beyond policy limits")
	}
	return uniqueStrings(reasons)
}

func sortCandidates(candidates []model.Candidate) {
	sort.SliceStable(candidates, func(i, j int) bool {
		if candidates[i].Score != candidates[j].Score {
			return candidates[i].Score > candidates[j].Score
		}
		if candidates[i].ID != candidates[j].ID {
			return candidates[i].ID < candidates[j].ID
		}
		if candidates[i].Folder != candidates[j].Folder {
			return candidates[i].Folder < candidates[j].Folder
		}
		if candidates[i].Username != candidates[j].Username {
			return candidates[i].Username < candidates[j].Username
		}
		return fallbackCandidateID(candidates[i]) < fallbackCandidateID(candidates[j])
	})
}

func Merge(groups ...[]model.Candidate) []model.Candidate {
	byID := make(map[string]model.Candidate)
	for _, group := range groups {
		for _, original := range group {
			candidate := cloneCandidate(original)
			if candidate.ID == "" {
				candidate.ID = fallbackCandidateID(candidate)
			}
			current, ok := byID[candidate.ID]
			if !ok {
				byID[candidate.ID] = candidate
				continue
			}
			byID[candidate.ID] = mergeCandidates(current, candidate)
		}
	}
	result := make([]model.Candidate, 0, len(byID))
	for _, candidate := range byID {
		result = append(result, candidate)
	}
	sortCandidates(result)
	return result
}

func cloneCandidate(candidate model.Candidate) model.Candidate {
	candidate.Files = append([]model.FileRef(nil), candidate.Files...)
	candidate.Reasons = append([]string(nil), candidate.Reasons...)
	candidate.Rejections = append([]model.Rejection(nil), candidate.Rejections...)
	return candidate
}

func fallbackCandidateID(candidate model.Candidate) string {
	files := append([]model.FileRef(nil), candidate.Files...)
	sort.Slice(files, func(i, j int) bool {
		if files[i].RemotePath != files[j].RemotePath {
			return files[i].RemotePath < files[j].RemotePath
		}
		return files[i].Username < files[j].Username
	})
	var builder strings.Builder
	builder.WriteString(candidate.Username)
	builder.WriteByte('\x00')
	builder.WriteString(candidate.Folder)
	for _, file := range files {
		builder.WriteByte('\x00')
		builder.WriteString(file.Username)
		builder.WriteByte('\x00')
		builder.WriteString(file.RemotePath)
	}
	sum := sha256.Sum256([]byte(builder.String()))
	return hex.EncodeToString(sum[:])
}

func candidateClass(candidate model.Candidate) int {
	if candidate.Acceptable && !candidate.NeedsReview && len(candidate.Rejections) == 0 {
		return 3
	}
	if candidate.NeedsReview {
		return 2
	}
	return 1
}

func mergeCandidates(left, right model.Candidate) model.Candidate {
	leftClass := candidateClass(left)
	rightClass := candidateClass(right)
	if rightClass > leftClass || rightClass == leftClass && right.Score > left.Score {
		left, right = right, left
	}
	if candidateClass(left) != candidateClass(right) {
		return left
	}
	left.Files = mergeFileRefs(append(left.Files, right.Files...))
	left.Reasons = uniqueStrings(append(left.Reasons, right.Reasons...))
	left.Rejections = mergeRejections(append(left.Rejections, right.Rejections...))
	return left
}

func mergeFileRefs(files []model.FileRef) []model.FileRef {
	byPath := make(map[string]model.FileRef, len(files))
	for _, file := range files {
		key := file.Username + "\x00" + file.RemotePath
		current, ok := byPath[key]
		if !ok || file.Size > current.Size || file.Size == current.Size && file.LocalPath < current.LocalPath {
			byPath[key] = file
		}
	}
	result := make([]model.FileRef, 0, len(byPath))
	for _, file := range byPath {
		result = append(result, file)
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].RemotePath != result[j].RemotePath {
			return result[i].RemotePath < result[j].RemotePath
		}
		return result[i].Username < result[j].Username
	})
	return result
}

func mergeRejections(rejections []model.Rejection) []model.Rejection {
	unique := make(map[string]model.Rejection, len(rejections))
	for _, rejection := range rejections {
		unique[rejection.Code+"\x00"+rejection.Detail] = rejection
	}
	result := make([]model.Rejection, 0, len(unique))
	for _, rejection := range unique {
		result = append(result, rejection)
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].Code != result[j].Code {
			return result[i].Code < result[j].Code
		}
		return result[i].Detail < result[j].Detail
	})
	return result
}

func uniqueStrings(values []string) []string {
	set := make(map[string]struct{}, len(values))
	for _, value := range values {
		if value != "" {
			set[value] = struct{}{}
		}
	}
	result := make([]string, 0, len(set))
	for value := range set {
		result = append(result, value)
	}
	sort.Strings(result)
	return result
}

func sortedRejections(rejections []model.Rejection) []model.Rejection {
	return mergeRejections(rejections)
}

func addRejection(rejections []model.Rejection, code, detail string) []model.Rejection {
	return append(rejections, model.Rejection{Code: code, Detail: detail})
}

func Best(candidates []model.Candidate) (model.Candidate, bool) {
	var best model.Candidate
	found := false
	for _, candidate := range candidates {
		if !candidate.Acceptable || len(candidate.Rejections) != 0 {
			continue
		}
		if !found || betterCandidate(candidate, best) {
			best = candidate
			found = true
		}
	}
	return best, found
}

func betterCandidate(left, right model.Candidate) bool {
	if left.NeedsReview != right.NeedsReview {
		return !left.NeedsReview
	}
	if left.Score != right.Score {
		return left.Score > right.Score
	}
	if left.Username != right.Username {
		return left.Username < right.Username
	}
	if left.Folder != right.Folder {
		return left.Folder < right.Folder
	}
	if left.ID != right.ID {
		return left.ID < right.ID
	}
	return fallbackCandidateID(left) < fallbackCandidateID(right)
}
