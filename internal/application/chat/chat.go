// Package chat interprets in-game chat messages.
package chat

import "strings"

// StartCommand is the message a player types to start the trainer.
const StartCommand = "aoe2-trainer start"

// StopCommand is the message a player types to stop the trainer.
const StopCommand = "aoe2-trainer stop"

const (
	startKey    = "aoe2trainerstart"
	stopKey     = "aoe2trainerstop"
	maxDistance = 3
)

// IsStart reports whether text contains the start command. Case, spaces and
// punctuation are ignored and OCR mistakes are tolerated so a misread command
// still starts the trainer.
func IsStart(text string) bool {
	return matches(text, startKey, stopKey)
}

// IsStop reports whether text contains the stop command. Case, spaces and
// punctuation are ignored and OCR mistakes are tolerated so a misread command
// still stops the trainer.
func IsStop(text string) bool {
	return matches(text, stopKey, startKey)
}

// matches reports whether text contains key within maxDistance and matches it
// better than other. The comparison with other keeps "start" and "stop", which
// are only maxDistance apart, distinct.
func matches(text, key, other string) bool {
	got := normalize(text)
	distance := bestDistance(got, key)
	return distance <= maxDistance && distance < bestDistance(got, other)
}

// bestDistance returns the smallest Levenshtein distance between key and any
// substring of text whose length is within maxDistance of key.
func bestDistance(text, key string) int {
	best := len(key) + 1
	for i := 0; i < len(text); i++ {
		for length := len(key) - maxDistance; length <= len(key)+maxDistance; length++ {
			if length <= 0 || i+length > len(text) {
				continue
			}
			if distance := levenshtein(text[i:i+length], key); distance < best {
				best = distance
			}
		}
	}
	return best
}

func normalize(text string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(text) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func levenshtein(a, b string) int {
	prev := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur := make([]int, len(b)+1)
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev = cur
	}
	return prev[len(b)]
}
