package match

import (
	"sort"
	"strconv"

	"soularr-go/internal/model"
)

type expectedTrack struct {
	index       int
	id          int
	title       string
	medium      int
	number      int
	absolute    int
	hasNumber   bool
	hasAbsolute bool
	order       int
}

type trackAssessment struct {
	expected     []expectedTrack
	audioCount   int
	matched      int
	titleMatches int
	exactNumbers int
	extra        int
	full         bool
	strong       bool
	ambiguous    bool
	missing      []string
}

type trackOption struct {
	fileIndex   int
	trackIndex  int
	score       int
	numberScore int
	titleScore  float64
}

const minimumTitleOnlyScore = 0.80

func buildExpectedTracks(album model.Album) []expectedTrack {
	if len(album.Tracks) == 0 {
		count := album.Statistics.TotalTrackCount
		if count <= 0 {
			count = album.Statistics.TrackCount
		}
		result := make([]expectedTrack, 0, count)
		for index := 0; index < count; index++ {
			result = append(result, expectedTrack{
				index:       index,
				id:          index + 1,
				medium:      1,
				number:      index + 1,
				absolute:    index + 1,
				hasNumber:   true,
				hasAbsolute: true,
				order:       index,
			})
		}
		return result
	}

	items := make([]expectedTrack, 0, len(album.Tracks))
	for order, track := range album.Tracks {
		medium := track.MediumNumber
		if medium <= 0 {
			medium = 1
		}
		number, hasNumber := leadingTrackNumber(track.TrackNumber)
		absolute := track.AbsoluteTrackNumber
		items = append(items, expectedTrack{
			index:       order,
			id:          track.ID,
			title:       track.Title,
			medium:      medium,
			number:      number,
			absolute:    absolute,
			hasNumber:   hasNumber,
			hasAbsolute: absolute > 0,
			order:       order,
		})
	}
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].medium != items[j].medium {
			return items[i].medium < items[j].medium
		}
		if items[i].hasNumber && items[j].hasNumber && items[i].number != items[j].number {
			return items[i].number < items[j].number
		}
		if items[i].hasNumber != items[j].hasNumber {
			return items[i].hasNumber
		}
		if items[i].absolute != items[j].absolute {
			return items[i].absolute < items[j].absolute
		}
		if items[i].id != items[j].id {
			return items[i].id < items[j].id
		}
		if items[i].title != items[j].title {
			return items[i].title < items[j].title
		}
		return items[i].order < items[j].order
	})

	mediumOrder := make([]int, 0)
	mediumCounts := make(map[int]int)
	for _, item := range items {
		if _, ok := mediumCounts[item.medium]; !ok {
			mediumOrder = append(mediumOrder, item.medium)
		}
		mediumCounts[item.medium]++
	}
	sort.Ints(mediumOrder)
	offsets := make(map[int]int, len(mediumOrder))
	offset := 0
	for _, medium := range mediumOrder {
		offsets[medium] = offset
		offset += mediumCounts[medium]
	}
	seen := make(map[int]int, len(mediumOrder))
	for index := range items {
		item := &items[index]
		item.index = index
		seen[item.medium]++
		if !item.hasAbsolute {
			if item.hasNumber {
				item.absolute = offsets[item.medium] + item.number
			} else {
				item.absolute = offsets[item.medium] + seen[item.medium]
			}
			item.hasAbsolute = true
		}
	}
	return items
}

func expectedCount(expected []expectedTrack) int {
	return len(expected)
}

func assessTracks(expected []expectedTrack, files []releaseFile) trackAssessment {
	audio := make([]releaseFile, 0, len(files))
	for _, file := range files {
		if file.audio {
			audio = append(audio, file)
		}
	}
	assessment := trackAssessment{
		expected:   expected,
		audioCount: len(audio),
	}
	if len(expected) == 0 {
		assessment.extra = len(audio)
		return assessment
	}

	options := make([]trackOption, 0)
	byFile := make(map[int][]trackOption)
	for fileIndex, file := range audio {
		for trackIndex, track := range expected {
			option, ok := makeTrackOption(file, track, fileIndex, trackIndex)
			if !ok {
				continue
			}
			options = append(options, option)
			byFile[fileIndex] = append(byFile[fileIndex], option)
		}
	}
	for fileIndex := range byFile {
		fileOptions := byFile[fileIndex]
		if len(fileOptions) < 2 {
			continue
		}
		sort.Slice(fileOptions, func(i, j int) bool {
			return optionLess(fileOptions[i], fileOptions[j])
		})
		for index := 1; index < len(fileOptions); index++ {
			if fileOptions[index].trackIndex == fileOptions[0].trackIndex {
				continue
			}
			if fileOptions[0].score-fileOptions[index].score <= 15 && (fileOptions[0].titleScore < 0.95 || fileOptions[0].numberScore == 0) {
				assessment.ambiguous = true
			}
		}
	}

	sort.SliceStable(options, func(i, j int) bool {
		return optionLess(options[i], options[j])
	})
	usedFiles := make(map[int]bool, len(audio))
	assignments := make(map[int]trackOption, len(expected))
	for _, option := range options {
		if usedFiles[option.fileIndex] {
			continue
		}
		if _, ok := assignments[option.trackIndex]; ok {
			continue
		}
		usedFiles[option.fileIndex] = true
		assignments[option.trackIndex] = option
	}

	assessment.matched = len(assignments)
	assessment.extra = len(audio) - assessment.matched
	assessment.full = assessment.matched == len(expected)
	for trackIndex, track := range expected {
		option, ok := assignments[trackIndex]
		if !ok {
			assessment.missing = append(assessment.missing, expectedTrackLabel(track))
			continue
		}
		if option.titleScore >= 0.82 {
			assessment.titleMatches++
		}
		if option.numberScore >= 80 {
			assessment.exactNumbers++
		}
		if option.titleScore > 0 && option.titleScore < 0.65 {
			assessment.ambiguous = true
		}
	}
	if assessment.full {
		assessment.strong = !assessment.ambiguous && (assessment.titleMatches*100 >= len(expected)*80 || assessment.exactNumbers == len(expected))
	}
	return assessment
}

func optionLess(left, right trackOption) bool {
	if left.score != right.score {
		return left.score > right.score
	}
	if left.titleScore != right.titleScore {
		return left.titleScore > right.titleScore
	}
	if left.numberScore != right.numberScore {
		return left.numberScore > right.numberScore
	}
	if left.fileIndex != right.fileIndex {
		return left.fileIndex < right.fileIndex
	}
	return left.trackIndex < right.trackIndex
}

func makeTrackOption(file releaseFile, track expectedTrack, fileIndex, trackIndex int) (trackOption, bool) {
	numberScore := trackNumberScore(file, track)
	titleScore := 0.0
	hasTitle := file.parsed.title != "" && track.title != ""
	if hasTitle {
		titleScore = textScore(track.title, file.parsed.title)
		if titleScore < 0.35 {
			return trackOption{}, false
		}
		if numberScore == 0 && titleScore < minimumTitleOnlyScore {
			return trackOption{}, false
		}
		if titleScore < 0.55 && numberScore < 100 {
			return trackOption{}, false
		}
		if file.parsed.disc > 0 && track.medium > 0 && file.parsed.disc != track.medium && titleScore < 0.95 {
			return trackOption{}, false
		}
	} else if numberScore == 0 {
		return trackOption{}, false
	}
	if numberScore == 0 && titleScore < minimumTitleOnlyScore {
		return trackOption{}, false
	}
	score := numberScore + int(titleScore*100)
	if numberScore == 0 && titleScore >= 0.82 {
		score = 80 + int(titleScore*20)
	}
	if numberScore > 0 && titleScore >= 0.95 {
		score += 20
	}
	return trackOption{
		fileIndex:   fileIndex,
		trackIndex:  trackIndex,
		score:       score,
		numberScore: numberScore,
		titleScore:  titleScore,
	}, true
}

func trackNumberScore(file releaseFile, track expectedTrack) int {
	if !file.parsed.hasNumber {
		return 0
	}
	number := file.parsed.number
	disc := file.parsed.disc
	if disc > 0 && track.medium > 0 && disc != track.medium {
		return 0
	}
	if track.hasAbsolute && number == track.absolute && (disc == 0 || disc == track.medium) {
		return 80
	}
	if disc > 0 && number == track.number {
		return 100
	}
	if disc == 0 && number == track.number {
		if track.medium > 1 {
			return 35
		}
		return 60
	}
	return 0
}

func expectedTrackLabel(track expectedTrack) string {
	if track.title != "" {
		return track.title
	}
	if track.medium > 1 {
		return "disc " + strconv.Itoa(track.medium) + " track " + strconv.Itoa(track.number)
	}
	return strconv.Itoa(track.number)
}
