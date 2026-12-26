package match

import (
	"path"
	"strings"

	"soularr-go/internal/model"
)

type identityAssessment struct {
	artistEvidence bool
	albumEvidence  bool
	artistScore    float64
	albumScore     float64
	artistConflict bool
	albumConflict  bool
	unrelated      bool
}

func assessIdentity(album model.Album, group *releaseGroup) identityAssessment {
	identity := identityAssessment{}
	artist := album.Artist.ArtistName
	title := album.Title
	texts := make([]string, 0, len(group.files)+len(group.lockedFiles)+4)
	texts = append(texts, group.folder)
	for _, segment := range strings.Split(cleanRemotePath(group.folder), "/") {
		if segment != "" {
			texts = append(texts, segment)
		}
	}
	for _, file := range group.files {
		if file.parsed.prefix != "" {
			texts = append(texts, file.parsed.prefix)
		}
	}
	for _, text := range texts {
		if artist != "" {
			score := textScore(artist, text)
			if score > identity.artistScore {
				identity.artistScore = score
			}
			if score >= 0.86 {
				identity.artistEvidence = true
			}
		}
		if title != "" {
			score := textScore(title, text)
			if score > identity.albumScore {
				identity.albumScore = score
			}
			if score >= 0.88 {
				identity.albumEvidence = true
			}
		}
	}
	identity.artistConflict, identity.albumConflict = folderConflicts(group.folder, artist, title)
	for _, file := range group.files {
		if file.parsed.prefix == "" {
			continue
		}
		artistConflict, albumConflict := prefixConflicts(file.parsed.prefix, artist, title, identity)
		identity.artistConflict = identity.artistConflict || artistConflict
		identity.albumConflict = identity.albumConflict || albumConflict
	}
	if !identity.artistEvidence && !identity.albumEvidence && !identity.artistConflict && !identity.albumConflict && len(meaningfulFolderSegments(group.folder)) > 0 {
		identity.unrelated = true
	}
	return identity
}

func prefixConflicts(prefix, artist, title string, identity identityAssessment) (bool, bool) {
	if artist == "" || title == "" {
		return false, false
	}
	artistConflict, albumConflict := folderConflicts(prefix, artist, title)
	if artistConflict || albumConflict || artistIdentityMatch(artist, prefix) || identityMatch(title, prefix) {
		return artistConflict, albumConflict
	}
	if len(splitIdentityParts(prefix)) != 1 {
		return artistConflict, albumConflict
	}
	switch {
	case identity.albumEvidence && !identity.artistEvidence:
		artistConflict = true
	case identity.artistEvidence && !identity.albumEvidence:
		albumConflict = true
	default:
		artistConflict = true
	}
	return artistConflict, albumConflict
}

func folderConflicts(folder, artist, title string) (bool, bool) {
	if cleanRemotePath(folder) == "" || artist == "" || title == "" {
		return false, false
	}
	artistConflict := false
	albumConflict := false
	segments := meaningfulFolderSegments(folder)
	if len(segments) >= 2 {
		left := segments[len(segments)-2]
		right := segments[len(segments)-1]
		leftArtist := artistIdentityMatch(artist, left)
		rightArtist := artistIdentityMatch(artist, right)
		leftTitle := identityMatch(title, left)
		rightTitle := identityMatch(title, right)
		if !modifierSegment(right) {
			if leftArtist && !leftTitle && !rightArtist && !rightTitle {
				albumConflict = true
			}
			if rightTitle && !leftArtist && !leftTitle && !rightArtist {
				artistConflict = true
			}
			if !leftArtist && !rightArtist && !leftTitle && !rightTitle {
				artistConflict = true
				albumConflict = true
			}
		}
	}

	base := path.Base(cleanRemotePath(folder))
	parts := splitIdentityParts(base)
	for len(parts) > 1 && (qualitySegment(parts[len(parts)-1]) || modifierSegment(parts[len(parts)-1])) {
		parts = parts[:len(parts)-1]
	}
	if len(parts) >= 2 {
		artistFound := false
		titleFound := false
		for _, part := range parts {
			artistFound = artistFound || artistIdentityMatch(artist, part)
			titleFound = titleFound || identityMatch(title, part)
		}
		if artistFound && titleFound {
			return artistConflict, albumConflict
		}
		first := parts[0]
		last := parts[len(parts)-1]
		firstArtist := artistIdentityMatch(artist, first)
		firstTitle := identityMatch(title, first)
		lastArtist := artistIdentityMatch(artist, last)
		lastTitle := identityMatch(title, last)
		if firstArtist && !titleFound && !modifierSegment(last) {
			albumConflict = true
		}
		if lastTitle && !artistFound && !modifierSegment(first) {
			artistConflict = true
		}
		if !artistFound && !titleFound && !modifierSegment(first) && !modifierSegment(last) {
			artistConflict = true
			albumConflict = true
		}
		if firstTitle && !artistFound && !lastArtist && !modifierSegment(last) {
			artistConflict = true
		}
		if firstArtist && !titleFound && !lastTitle && !modifierSegment(first) {
			albumConflict = true
		}
	}
	return artistConflict, albumConflict
}

func meaningfulFolderSegments(folder string) []string {
	segments := make([]string, 0)
	for _, segment := range strings.Split(cleanRemotePath(folder), "/") {
		if segment == "" || segment == "." || discFolderPattern.MatchString(segment) || qualitySegment(segment) || yearSegment(segment) {
			continue
		}
		segments = append(segments, segment)
	}
	return segments
}

func splitIdentityParts(value string) []string {
	value = strings.NewReplacer("–", "-", "—", "-").Replace(value)
	parts := strings.Split(value, " - ")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		if strings.TrimSpace(part) != "" {
			result = append(result, strings.TrimSpace(part))
		}
	}
	return result
}

func identityMatch(expected, actual string) bool {
	if expected == "" || actual == "" {
		return false
	}
	return textScore(expected, actual) >= 0.86
}

func artistIdentityMatch(expected, actual string) bool {
	if !identityMatch(expected, actual) {
		return false
	}
	expectedNormalized := normalizeText(expected)
	actualNormalized := normalizeText(actual)
	if expectedNormalized == actualNormalized || normalizeCompact(expected) == normalizeCompact(actual) {
		return true
	}
	if containsPhrase(actualNormalized, expectedNormalized) {
		paddedActual := " " + actualNormalized + " "
		paddedExpected := " " + expectedNormalized + " "
		extra := strings.TrimSpace(strings.Replace(paddedActual, paddedExpected, " ", 1))
		if extra == "" {
			return true
		}
		for _, token := range strings.Fields(extra) {
			if modifierSegment(token) || qualitySegment(token) || yearSegment(token) || token == "the" || token == "feat" || token == "featuring" {
				continue
			}
			return false
		}
		return true
	}
	if textScore(expected, actual) >= 0.94 {
		return true
	}
	return false
}

func qualitySegment(value string) bool {
	switch normalizeText(value) {
	case "flac", "mp3", "ogg", "opus", "wav", "alac", "aac", "lossless", "hires", "hi res", "24bit", "16bit", "24 192", "16 44 1", "320", "320kbps", "cd", "vinyl", "digital", "digital media", "web", "download":
		return true
	}
	return false
}

func modifierSegment(value string) bool {
	switch normalizeText(value) {
	case "deluxe", "remaster", "remastered", "expanded", "anniversary", "edition", "special", "collectors", "collector", "limited", "official", "live", "remix", "remixes", "bonus", "expanded edition", "deluxe edition", "remastered edition":
		return true
	}
	return false
}

func yearSegment(value string) bool {
	normalized := normalizeCompact(value)
	if len(normalized) != 4 {
		return false
	}
	for _, r := range normalized {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func policyRejections(album model.Album, group *releaseGroup, policy Policy) []model.Rejection {
	rejections := make([]model.Rejection, 0)
	ignored := normalizedSet(policy.IgnoredUsers)
	for _, peer := range group.peers {
		username := strings.TrimSpace(peer.username)
		if username == "" {
			rejections = addRejection(rejections, "missing_username", "search response has no username")
		}
		if _, ok := ignored[normalizeText(username)]; ok {
			rejections = addRejection(rejections, "ignored_user", username)
		}
		// slskd search responses do not include peer country, so only known countries can be filtered.
		if peer.country != "" && len(policy.AcceptedCountries) > 0 && !countryAllowed(peer.country, policy.AcceptedCountries) {
			rejections = addRejection(rejections, "country_not_accepted", peer.country)
		}
		if policy.MaximumPeerQueue > 0 && peer.queueLength > policy.MaximumPeerQueue {
			rejections = addRejection(rejections, "peer_queue_exceeded", username)
		}
	}
	for _, phrase := range policy.TitleBlacklist {
		if phrase == "" {
			continue
		}
		if containsPhrase(album.Title, phrase) || containsPhrase(group.folder, phrase) {
			rejections = addRejection(rejections, "title_blacklist", phrase)
		}
	}
	for _, phrase := range policy.SearchBlacklist {
		if phrase == "" {
			continue
		}
		matched := containsPhrase(group.folder, phrase)
		if !matched {
			for _, file := range group.files {
				if containsPhrase(file.remotePath, phrase) {
					matched = true
					break
				}
			}
		}
		if !matched && len(group.files) == 0 {
			for _, file := range group.lockedFiles {
				if containsPhrase(file.remotePath, phrase) {
					matched = true
					break
				}
			}
		}
		if matched {
			rejections = addRejection(rejections, "search_blacklist", phrase)
		}
	}
	for _, file := range group.files {
		if file.file.Size < 0 {
			rejections = addRejection(rejections, "invalid_size", file.remotePath)
		}
		if file.audio && !extensionAllowed(file.extension, policy.AllowedExtensions) {
			rejections = addRejection(rejections, "extension_not_allowed", file.remotePath)
		}
	}
	if !formatAccepted(album, group, policy.AcceptedFormats) {
		rejections = addRejection(rejections, "format_not_accepted", "release format is not accepted")
	}
	return rejections
}

func normalizedSet(values []string) map[string]struct{} {
	result := make(map[string]struct{}, len(values))
	for _, value := range values {
		if normalized := normalizeText(value); normalized != "" {
			result[normalized] = struct{}{}
		}
	}
	return result
}

func countryAllowed(country string, accepted []string) bool {
	country = normalizeText(country)
	for _, item := range accepted {
		normalized := normalizeText(item)
		if normalized == "*" || normalized == "worldwide" {
			return true
		}
		if country == normalized {
			return true
		}
	}
	return false
}

func extensionAllowed(extension string, allowed []string) bool {
	if len(allowed) == 0 {
		return true
	}
	for _, item := range allowed {
		if normalizeCompact(item) == extension {
			return true
		}
		fields := strings.Fields(normalizeText(item))
		if len(fields) > 0 && normalizeCompact(fields[0]) == extension {
			return true
		}
	}
	return false
}

func formatAccepted(album model.Album, group *releaseGroup, accepted []string) bool {
	if len(accepted) == 0 {
		return true
	}
	for _, item := range accepted {
		if formatInFolder(item, group.folder) {
			return true
		}
	}
	if knownFormatInFolder(group.folder) {
		return false
	}
	folderHasFormat := false
	for _, file := range group.files {
		for _, item := range accepted {
			if formatInFolder(item, file.parentFolder) {
				return true
			}
		}
		if knownFormatInFolder(file.parentFolder) {
			folderHasFormat = true
		}
	}
	if folderHasFormat {
		return false
	}
	mediaHasFormat := false
	for _, medium := range album.Media {
		if strings.TrimSpace(medium.MediumFormat) == "" {
			continue
		}
		mediaHasFormat = true
		for _, item := range accepted {
			if formatMatch(item, medium.MediumFormat) {
				return true
			}
		}
	}
	if mediaHasFormat {
		return false
	}
	for _, item := range accepted {
		if !extensionFormat(item) {
			continue
		}
		for _, file := range group.files {
			if file.audio && extensionAllowed(file.extension, []string{item}) {
				return true
			}
		}
	}
	return true
}

func knownFormatInFolder(folder string) bool {
	for _, format := range knownReleaseFormats() {
		if formatInFolder(format, folder) {
			return true
		}
	}
	return false
}

func knownReleaseFormats() []string {
	return []string{"cd", "vinyl", "lp", "cassette", "tape", "dvd"}
}

var editionModifiers = []string{"live", "remix", "remixes"}

func editionVariant(album model.Album, group *releaseGroup) bool {
	title := normalizeText(album.Title)
	for _, modifier := range editionModifiers {
		if containsPhrase(title, modifier) {
			return false
		}
	}
	segments := meaningfulFolderSegments(group.folder)
	for index, segment := range segments {
		if index > 0 && index == len(segments)-1 && bareEditionSegment(segment) {
			return true
		}
		if !identityMatch(album.Title, segment) {
			continue
		}
		for _, modifier := range editionModifiers {
			if containsPhrase(segment, modifier) {
				return true
			}
		}
	}
	return false
}

func bareEditionSegment(segment string) bool {
	normalized := normalizeText(segment)
	for _, modifier := range editionModifiers {
		if normalized == modifier {
			return true
		}
	}
	return false
}

func formatInFolder(format, folder string) bool {
	if normalizeText(format) == "" || cleanRemotePath(folder) == "" {
		return false
	}
	if containsPhrase(folder, format) {
		return true
	}
	normalized := normalizeText(folder)
	format = normalizeText(format)
	for _, token := range strings.Fields(normalized) {
		if format == "cd" && (strings.HasPrefix(token, "cd") && len(token) > 2 || strings.HasSuffix(token, "xcd")) {
			return true
		}
		if format == "vinyl" && strings.HasPrefix(token, "lp") && len(token) > 2 {
			return true
		}
	}
	return false
}

func formatMatch(left, right string) bool {
	if left == "" || right == "" {
		return false
	}
	if containsPhrase(left, right) || containsPhrase(right, left) || normalizeCompact(left) == normalizeCompact(right) {
		return true
	}
	left = releaseFormatBase(left)
	right = releaseFormatBase(right)
	if containsPhrase(left, right) || containsPhrase(right, left) || normalizeCompact(left) == normalizeCompact(right) {
		return true
	}
	return textScore(left, right) >= 0.86
}

func releaseFormatBase(value string) string {
	compact := normalizeCompact(value)
	index := 0
	for index < len(compact) && compact[index] >= '0' && compact[index] <= '9' {
		index++
	}
	if index > 0 && index < len(compact) && compact[index] == 'x' {
		return compact[index+1:]
	}
	return compact
}

func extensionFormat(value string) bool {
	fields := strings.Fields(normalizeText(value))
	if len(fields) == 0 {
		return false
	}
	return knownAudioExtension(normalizeCompact(fields[0]))
}
