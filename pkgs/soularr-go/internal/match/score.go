package match

import (
	"math"
	"strings"

	"soularr-go/internal/model"
)

func scoreRelease(album model.Album, group *releaseGroup, policy Policy, identity identityAssessment, assessment trackAssessment) int {
	score := 0
	if identity.artistEvidence {
		score += 120
	}
	if identity.albumEvidence {
		score += 220
	}
	if identity.artistEvidence && identity.albumEvidence {
		score += 60
	}
	if expectedCount(assessment.expected) > 0 {
		score += int(300 * float64(assessment.matched) / float64(expectedCount(assessment.expected)))
	} else {
		score += 75
	}
	score += qualityScore(group.files)
	score += sizeScore(group.files)
	score += peerScore(group.peers)
	score += countryScore(group.peers, policy.AcceptedCountries)
	if len(policy.AcceptedFormats) > 0 && formatAccepted(album, group, policy.AcceptedFormats) {
		score += 30
	}
	if assessment.titleMatches > 0 {
		score += minInt(50, assessment.titleMatches*5)
	}
	return clampInt(score, 0, 2000)
}

func qualityScore(files []releaseFile) int {
	total := 0
	count := 0
	for _, file := range files {
		if !file.audio {
			continue
		}
		quality := 20
		lossy := false
		switch file.extension {
		case "mp3", "ogg", "oga", "opus", "aac", "wma":
			lossy = true
			quality = 30
		case "m4a", "mp4":
			lossy = true
			quality = 28
		case "flac", "alac", "wav", "wave", "aiff", "aif", "ape", "wv", "tak", "shn", "dff", "dsf":
			quality = 45
		}
		if lossy {
			if bitRate(file.file) > 0 {
				quality += minInt(20, bitRate(file.file)/16)
			}
		} else if bitRate(file.file) > 0 {
			quality += 5
		}
		if file.file.BitDepth > 0 {
			quality += minInt(15, file.file.BitDepth/2)
		}
		if file.file.SampleRate > 0 {
			quality += minInt(15, file.file.SampleRate/16000)
		}
		total += quality
		count++
	}
	if count == 0 {
		return 0
	}
	return total / count
}

func sizeScore(files []releaseFile) int {
	var total int64
	const capBytes int64 = 1 << 60
	for _, file := range files {
		if !file.audio || file.file.Size <= 0 {
			continue
		}
		if total >= capBytes-file.file.Size {
			total = capBytes
		} else {
			total += file.file.Size
		}
	}
	if total <= 0 {
		return 0
	}
	score := int(math.Log2(1+float64(total)/(1024*1024)) * 10)
	return minInt(50, score)
}

func peerScore(peers []peerInfo) int {
	if len(peers) == 0 {
		return 0
	}
	peer := peers[0]
	queue := peer.queueLength
	if queue < 0 {
		queue = 0
	}
	queueScore := 30 - int(minInt64(queue, 30))
	speed := peer.uploadSpeed
	if speed < 0 {
		speed = 0
	}
	speedScore := int(math.Log2(1+float64(speed)/1024) * 5)
	return queueScore + minInt(100, speedScore)
}

func countryScore(peers []peerInfo, accepted []string) int {
	if len(peers) == 0 {
		return 0
	}
	country := peers[0].country
	if len(accepted) == 0 {
		if strings.TrimSpace(country) != "" {
			return 5
		}
		return 0
	}
	if countryAllowed(country, accepted) {
		return 20
	}
	return 0
}

func minInt(left, right int) int {
	if left < right {
		return left
	}
	return right
}

func minInt64(left, right int64) int64 {
	if left < right {
		return left
	}
	return right
}

func clampInt(value, low, high int) int {
	if value < low {
		return low
	}
	if value > high {
		return high
	}
	return value
}
