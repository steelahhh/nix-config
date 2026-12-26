package match

import (
	"path"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

var (
	discTrackPattern          = regexp.MustCompile(`(?i)^\s*(?:disc|disk|cd)\s*[-_. ]*\s*(\d{1,2})\s*[-_. /]*\s*(?:track\s*)?(\d{1,3})\s*[-_. )\]]*\s*(.+)$`)
	numberedDiscPattern       = regexp.MustCompile(`^\s*(\d{1,2})\s*[-_.]\s*(\d{1,3})(?:\s*[-_.]\s*|\s+)(.+)$`)
	trackWordPattern          = regexp.MustCompile(`(?i)^\s*(?:track|tn)\s*(\d{1,3})\s*[-_. )\]]*\s*(.+)$`)
	numberPattern             = regexp.MustCompile(`^\s*(\d{1,3})(?:\s*/\s*(\d{1,3}))?\s*(?:[-_. )\]]\s*|\s+)(.+)$`)
	gluedNumberPattern        = regexp.MustCompile(`^\s*(\d{1,3})(\p{L}.*)$`)
	discTrackOnlyPattern      = regexp.MustCompile(`(?i)^\s*(?:disc|disk|cd)\s*[-_. ]*\s*(\d{1,2})\s*[-_. /]*\s*(?:track\s*)?(\d{1,3})\s*[-_. )\]]*\s*$`)
	numberedDiscOnlyPattern   = regexp.MustCompile(`^\s*(\d{1,2})\s*[-_.]\s*(\d{1,3})\s*[-_. )\]]*\s*$`)
	trackWordOnlyPattern      = regexp.MustCompile(`(?i)^\s*(?:track|tn)\s*(\d{1,3})\s*[-_. )\]]*\s*$`)
	numberOnlyPattern         = regexp.MustCompile(`^\s*(\d{1,3})(?:\s*/\s*\d{1,3})?\s*[-_. )\]]*\s*$`)
	prefixedNumberPattern     = regexp.MustCompile(`^(.+?)[_-]\s*(\d{1,3})[-_]\s*(.+)$`)
	prefixedNumberOnlyPattern = regexp.MustCompile(`^(.+?)[_-]\s*(\d{1,3})\s*[-_. )\]]*\s*$`)
	leadingNumberPattern      = regexp.MustCompile(`^\s*(\d{1,3})(?:\s*/\s*\d{1,3})?`)
	discFolderPattern         = regexp.MustCompile(`(?i)^(?:disc|disk|cd)\s*[-_. ]*\s*(\d{1,2})$`)
)

type parsedTrackName struct {
	disc      int
	number    int
	hasNumber bool
	title     string
	prefix    string
}

func normalizeText(value string) string {
	var builder strings.Builder
	space := false
	for _, r := range value {
		if r == '&' {
			builder.WriteByte(' ')
			builder.WriteString("and")
			builder.WriteByte(' ')
			space = false
			continue
		}
		if r == '\'' || r == '’' || r == '‘' || r == '´' || r == '`' {
			continue
		}
		folded := foldRune(r)
		for _, item := range folded {
			if unicode.IsLetter(item) || unicode.IsDigit(item) {
				if space && builder.Len() > 0 {
					builder.WriteByte(' ')
				}
				builder.WriteRune(unicode.ToLower(item))
				space = false
			} else {
				space = true
			}
		}
	}
	return strings.Join(strings.Fields(builder.String()), " ")
}

func normalizeCompact(value string) string {
	return strings.ReplaceAll(normalizeText(value), " ", "")
}

func foldRune(r rune) string {
	r = unicode.ToLower(r)
	switch r {
	case 'à', 'á', 'â', 'ã', 'ä', 'å', 'ā', 'ă', 'ą', 'ǎ', 'ȁ', 'ȃ', 'ạ', 'ả', 'ấ', 'ầ', 'ẩ', 'ẫ', 'ậ', 'ắ', 'ằ', 'ẳ', 'ẵ', 'ặ':
		return "a"
	case 'æ':
		return "ae"
	case 'ç', 'ć', 'ĉ', 'ċ', 'č':
		return "c"
	case 'ď', 'đ', 'ð':
		return "d"
	case 'è', 'é', 'ê', 'ë', 'ē', 'ĕ', 'ė', 'ę', 'ě', 'ȅ', 'ȇ', 'ẹ', 'ẻ', 'ẽ', 'ế', 'ề', 'ể', 'ễ', 'ệ':
		return "e"
	case 'ğ', 'ģ':
		return "g"
	case 'ĥ', 'ħ':
		return "h"
	case 'ì', 'í', 'î', 'ï', 'ī', 'ĭ', 'į', 'ı', 'ǐ', 'ȉ', 'ȋ', 'ị', 'ỉ':
		return "i"
	case 'ĳ':
		return "ij"
	case 'ĵ':
		return "j"
	case 'ķ', 'ĸ':
		return "k"
	case 'ĺ', 'ļ', 'ľ', 'ŀ', 'ł':
		return "l"
	case 'ñ', 'ń', 'ņ', 'ň', 'ŉ':
		return "n"
	case 'ò', 'ó', 'ô', 'õ', 'ö', 'ø', 'ō', 'ŏ', 'ő', 'ǒ', 'ȍ', 'ȏ', 'ọ', 'ỏ', 'ố', 'ồ', 'ổ', 'ỗ', 'ộ', 'ớ', 'ờ', 'ở', 'ỡ', 'ợ':
		return "o"
	case 'œ':
		return "oe"
	case 'ŕ', 'ŗ', 'ř':
		return "r"
	case 'ś', 'ŝ', 'ş', 'š':
		return "s"
	case 'ß':
		return "ss"
	case 'ţ', 'ť', 'ŧ':
		return "t"
	case 'þ':
		return "th"
	case 'ù', 'ú', 'û', 'ü', 'ū', 'ŭ', 'ů', 'ű', 'ų', 'ǔ', 'ȕ', 'ȗ', 'ụ', 'ủ', 'ứ', 'ừ', 'ử', 'ữ', 'ự':
		return "u"
	case 'ŵ':
		return "w"
	case 'ý', 'ÿ', 'ŷ':
		return "y"
	case 'ź', 'ż', 'ž':
		return "z"
	}
	return string(r)
}

func textScore(expected, actual string) float64 {
	expectedNormalized := normalizeText(expected)
	actualNormalized := normalizeText(actual)
	if expectedNormalized == "" || actualNormalized == "" {
		return 0
	}
	if expectedNormalized == actualNormalized {
		return 1
	}
	expectedCompact := normalizeCompact(expected)
	actualCompact := normalizeCompact(actual)
	if expectedCompact == actualCompact {
		return 1
	}
	if containsPhrase(actualNormalized, expectedNormalized) {
		return 0.96
	}
	if containsPhrase(expectedNormalized, actualNormalized) && meaningfulText(actualNormalized) {
		return 0.88
	}
	expectedTokens := strings.Fields(expectedNormalized)
	actualTokens := strings.Fields(actualNormalized)
	if containsAllTokens(actualTokens, expectedTokens) {
		return 0.92
	}
	if len(actualTokens) > 1 && containsAllTokens(expectedTokens, actualTokens) {
		return 0.86
	}
	if expectedCompact == "" || actualCompact == "" {
		return 0
	}
	distance := levenshtein([]rune(expectedCompact), []rune(actualCompact))
	score := 1 - float64(distance)/float64(max(len([]rune(expectedCompact)), len([]rune(actualCompact))))
	if score < 0 {
		return 0
	}
	return score
}

func meaningfulText(value string) bool {
	return len([]rune(normalizeCompact(value))) >= 3
}

func containsAllTokens(haystack, needles []string) bool {
	if len(needles) == 0 {
		return false
	}
	set := make(map[string]struct{}, len(haystack))
	for _, token := range haystack {
		set[token] = struct{}{}
	}
	for _, needle := range needles {
		if _, ok := set[needle]; !ok {
			return false
		}
	}
	return true
}

func containsPhrase(text, phrase string) bool {
	text = normalizeText(text)
	phrase = normalizeText(phrase)
	if text == "" || phrase == "" {
		return false
	}
	return strings.Contains(" "+text+" ", " "+phrase+" ")
}

func levenshtein(left, right []rune) int {
	if len(left) == 0 {
		return len(right)
	}
	if len(right) == 0 {
		return len(left)
	}
	previous := make([]int, len(right)+1)
	current := make([]int, len(right)+1)
	for index := range previous {
		previous[index] = index
	}
	for leftIndex, leftRune := range left {
		current[0] = leftIndex + 1
		for rightIndex, rightRune := range right {
			cost := 0
			if leftRune != rightRune {
				cost = 1
			}
			deletion := previous[rightIndex+1] + 1
			insertion := current[rightIndex] + 1
			substitution := previous[rightIndex] + cost
			current[rightIndex+1] = min(deletion, insertion, substitution)
		}
		previous, current = current, previous
	}
	return previous[len(right)]
}

func remoteName(file File) string {
	if strings.TrimSpace(file.RemoteFilename) != "" {
		return strings.TrimSpace(file.RemoteFilename)
	}
	return strings.TrimSpace(file.Filename)
}

func lockedFile(file File) bool {
	return file.IsLocked || file.Locked
}

func bitRate(file File) int {
	if file.BitRate != 0 {
		return file.BitRate
	}
	return file.Bitrate
}

func cleanRemotePath(value string) string {
	value = strings.ReplaceAll(strings.TrimSpace(value), "\\", "/")
	if value == "" {
		return ""
	}
	value = path.Clean(value)
	if value == "." {
		return ""
	}
	return value
}

func normalizedPathKey(value string) string {
	value = cleanRemotePath(value)
	segments := strings.Split(value, "/")
	for index, segment := range segments {
		segments[index] = normalizeText(segment)
	}
	return strings.Join(segments, "/")
}

func fileExtension(file File) string {
	extension := strings.TrimSpace(file.Extension)
	if extension == "" {
		extension = path.Ext(remoteName(file))
	}
	extension = strings.TrimSpace(extension)
	if extension == "" {
		return ""
	}
	extension = strings.TrimPrefix(extension, ".")
	if index := strings.IndexAny(extension, " /\\"); index >= 0 {
		extension = extension[:index]
	}
	return normalizeCompact(extension)
}

func discFromFolder(folder string) (int, string, bool) {
	folder = cleanRemotePath(folder)
	if folder == "" {
		return 0, "", false
	}
	base := path.Base(folder)
	matches := discFolderPattern.FindStringSubmatch(base)
	disc := 0
	if len(matches) == 2 {
		var err error
		disc, err = strconv.Atoi(matches[1])
		if err != nil || disc <= 0 {
			return 0, folder, false
		}
	} else {
		var err error
		disc, err = strconv.Atoi(base)
		if err != nil || disc <= 0 || disc > 9 {
			return 0, folder, false
		}
	}
	parent := path.Dir(folder)
	if parent == "." || parent == "/" {
		parent = ""
	}
	if parent == "" {
		return 0, folder, false
	}
	return disc, parent, true
}

func parseTrackName(file File, folderDisc int) parsedTrackName {
	name := path.Base(cleanRemotePath(remoteName(file)))
	name = trimRemoteExtension(name, file)
	name = strings.TrimSpace(name)
	name = stripLeadingTags(name)
	if name == "" {
		return parsedTrackName{title: "", prefix: ""}
	}
	if parsed, ok := parseDiscTrack(name); ok {
		if parsed.disc == 0 {
			parsed.disc = folderDisc
		}
		return parsed
	}
	if parsed, ok := parseNumberedDisc(name); ok {
		if parsed.disc == 0 {
			parsed.disc = folderDisc
		}
		return parsed
	}
	if parsed, ok := parseTrackWord(name); ok {
		parsed.disc = folderDisc
		return parsed
	}
	if parsed, ok := parseNumber(name); ok {
		parsed.disc = folderDisc
		return parsed
	}
	if parsed, ok := parseGluedNumber(name); ok {
		parsed.disc = folderDisc
		return parsed
	}
	if parsed, ok := parseDiscTrackOnly(name); ok {
		return parsed
	}
	if parsed, ok := parseNumberedDiscOnly(name); ok {
		if parsed.disc == 0 {
			parsed.disc = folderDisc
		}
		return parsed
	}
	if parsed, ok := parseTrackWordOnly(name); ok {
		parsed.disc = folderDisc
		return parsed
	}
	if parsed, ok := parseNumberOnly(name); ok {
		parsed.disc = folderDisc
		return parsed
	}
	if parsed, ok := parsePrefixedTrack(name); ok {
		if parsed.disc == 0 {
			parsed.disc = folderDisc
		}
		return parsed
	}
	return parsedTrackName{disc: folderDisc, title: name}
}

func trimRemoteExtension(name string, file File) string {
	declared := strings.TrimSpace(file.Extension)
	if declared != "" {
		fields := strings.Fields(declared)
		if len(fields) == 0 {
			return name
		}
		suffix := "." + strings.TrimPrefix(fields[0], ".")
		if len(name) >= len(suffix) && strings.EqualFold(name[len(name)-len(suffix):], suffix) {
			return name[:len(name)-len(suffix)]
		}
		return name
	}
	if extension := path.Ext(name); extension != "" {
		return strings.TrimSuffix(name, extension)
	}
	return name
}

func stripLeadingTags(name string) string {
	for len(name) >= 2 {
		var close rune
		switch name[0] {
		case '[':
			close = ']'
		case '(':
			close = ')'
		case '{':
			close = '}'
		default:
			return name
		}
		index := strings.IndexRune(name[1:], close)
		if index < 0 {
			return name
		}
		index++
		inner := strings.TrimSpace(name[1:index])
		if inner == "" {
			return name
		}
		if _, err := strconv.Atoi(inner); err == nil {
			return strings.TrimSpace(inner + name[index+1:])
		}
		name = strings.TrimSpace(name[index+1:])
	}
	return name
}

func parseDiscTrack(name string) (parsedTrackName, bool) {
	matches := discTrackPattern.FindStringSubmatch(name)
	if len(matches) != 4 {
		return parsedTrackName{}, false
	}
	disc, discErr := strconv.Atoi(matches[1])
	number, numberErr := strconv.Atoi(matches[2])
	if discErr != nil || numberErr != nil {
		return parsedTrackName{}, false
	}
	return parsedTrackName{disc: disc, number: number, hasNumber: true, title: strings.TrimSpace(matches[3])}, true
}

func parseNumberedDisc(name string) (parsedTrackName, bool) {
	matches := numberedDiscPattern.FindStringSubmatch(name)
	if len(matches) != 4 {
		return parsedTrackName{}, false
	}
	disc, discErr := strconv.Atoi(matches[1])
	number, numberErr := strconv.Atoi(matches[2])
	if discErr != nil || numberErr != nil {
		return parsedTrackName{}, false
	}
	return parsedTrackName{disc: disc, number: number, hasNumber: true, title: strings.TrimSpace(matches[3])}, true
}

func parseTrackWord(name string) (parsedTrackName, bool) {
	matches := trackWordPattern.FindStringSubmatch(name)
	if len(matches) != 3 {
		return parsedTrackName{}, false
	}
	number, err := strconv.Atoi(matches[1])
	if err != nil {
		return parsedTrackName{}, false
	}
	return parsedTrackName{number: number, hasNumber: true, title: strings.TrimSpace(matches[2])}, true
}

func parseNumber(name string) (parsedTrackName, bool) {
	matches := numberPattern.FindStringSubmatch(name)
	if len(matches) != 4 {
		return parsedTrackName{}, false
	}
	number, err := strconv.Atoi(matches[1])
	if err != nil {
		return parsedTrackName{}, false
	}
	return parsedTrackName{number: number, hasNumber: true, title: strings.TrimSpace(matches[3])}, true
}

func parseGluedNumber(name string) (parsedTrackName, bool) {
	matches := gluedNumberPattern.FindStringSubmatch(name)
	if len(matches) != 3 {
		return parsedTrackName{}, false
	}
	number, err := strconv.Atoi(matches[1])
	if err != nil {
		return parsedTrackName{}, false
	}
	return parsedTrackName{number: number, hasNumber: true, title: strings.TrimSpace(matches[2])}, true
}

func parseDiscTrackOnly(name string) (parsedTrackName, bool) {
	matches := discTrackOnlyPattern.FindStringSubmatch(name)
	if len(matches) != 3 {
		return parsedTrackName{}, false
	}
	disc, discErr := strconv.Atoi(matches[1])
	number, numberErr := strconv.Atoi(matches[2])
	if discErr != nil || numberErr != nil {
		return parsedTrackName{}, false
	}
	return parsedTrackName{disc: disc, number: number, hasNumber: true}, true
}

func parseNumberedDiscOnly(name string) (parsedTrackName, bool) {
	matches := numberedDiscOnlyPattern.FindStringSubmatch(name)
	if len(matches) != 3 {
		return parsedTrackName{}, false
	}
	disc, discErr := strconv.Atoi(matches[1])
	number, numberErr := strconv.Atoi(matches[2])
	if discErr != nil || numberErr != nil {
		return parsedTrackName{}, false
	}
	return parsedTrackName{disc: disc, number: number, hasNumber: true}, true
}

func parseTrackWordOnly(name string) (parsedTrackName, bool) {
	matches := trackWordOnlyPattern.FindStringSubmatch(name)
	if len(matches) != 2 {
		return parsedTrackName{}, false
	}
	number, err := strconv.Atoi(matches[1])
	if err != nil {
		return parsedTrackName{}, false
	}
	return parsedTrackName{number: number, hasNumber: true}, true
}

func parseNumberOnly(name string) (parsedTrackName, bool) {
	matches := numberOnlyPattern.FindStringSubmatch(name)
	if len(matches) != 2 {
		return parsedTrackName{}, false
	}
	number, err := strconv.Atoi(matches[1])
	if err != nil {
		return parsedTrackName{}, false
	}
	return parsedTrackName{number: number, hasNumber: true}, true
}

func parsePrefixedTrack(name string) (parsedTrackName, bool) {
	normalizedDashes := strings.NewReplacer("–", "-", "—", "-").Replace(name)
	parts := strings.Split(normalizedDashes, " - ")
	for index := 1; index < len(parts)-1; index++ {
		if _, ok := leadingTrackNumber(parts[index]); !ok {
			continue
		}
		parsed, ok := parseNumber(strings.Join(parts[index:], " - "))
		if !ok {
			continue
		}
		parsed.prefix = strings.Join(parts[:index], " - ")
		return parsed, true
	}
	onlyMatches := prefixedNumberOnlyPattern.FindStringSubmatch(name)
	if len(onlyMatches) == 3 {
		number, err := strconv.Atoi(onlyMatches[2])
		if err == nil {
			return parsedTrackName{number: number, hasNumber: true, prefix: strings.TrimSpace(onlyMatches[1])}, true
		}
	}
	matches := prefixedNumberPattern.FindStringSubmatch(name)
	if len(matches) == 4 {
		number, err := strconv.Atoi(matches[2])
		if err == nil {
			return parsedTrackName{number: number, hasNumber: true, title: strings.TrimSpace(matches[3]), prefix: strings.TrimSpace(matches[1])}, true
		}
	}
	return parsedTrackName{}, false
}

func leadingTrackNumber(value string) (int, bool) {
	matches := leadingNumberPattern.FindStringSubmatch(value)
	if len(matches) != 2 {
		return 0, false
	}
	number, err := strconv.Atoi(matches[1])
	if err != nil {
		return 0, false
	}
	return number, true
}
