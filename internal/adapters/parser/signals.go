package parser

import (
	"regexp"
	"sort"
	"strings"

	"github.com/co0p/aoe2-trainer/internal/domain/signal"
)

var (
	catalog      = signal.Default()
	trackedMatch = regexp.MustCompile(trackedPattern())
	secondBefore = regexp.MustCompile(`(?i)\bsecond\s*$`)
	clauseEnd    = regexp.MustCompile(`(?i)[,;.]|\bthen\b`)
	buildVerb    = regexp.MustCompile(`(?i)\b(build|research|make|click|add|seed|produce|queue|train)\b`)
)

// trackedPattern matches each text-matched catalog name as a whole word, with an
// optional plural suffix. Longer names come first so "Castle Age" is not read
// as a shorter name.
func trackedPattern() string {
	var names []string
	for _, entry := range catalog.TextEntries() {
		names = append(names, regexp.QuoteMeta(entry.Name))
	}
	sort.SliceStable(names, func(i, j int) bool { return len(names[i]) > len(names[j]) })
	return `(?i)\b(` + strings.Join(names, "|") + `)(?:es|s)?\b`
}

// signalsFor returns the signals a step text asks for, in the order they appear
// in the text, followed by the step icon when it is a catalog name not already
// listed. A name counts only when a build verb comes before it in the same
// clause, so "under the Town Center" is not a requirement. A name preceded by
// "second" needs two.
func signalsFor(text, icon string) []signal.Signal {
	var signals []signal.Signal
	seen := make(map[string]int)

	add := func(entry signal.Entry, count int) {
		key := string(entry.Kind) + entry.Name
		if i, ok := seen[key]; ok {
			if count > signals[i].Count {
				signals[i].Count = count
			}
			return
		}
		seen[key] = len(signals)
		signals = append(signals, signal.Signal{
			Kind:  entry.Kind,
			ID:    entry.ID,
			Name:  entry.Name,
			Count: count,
		})
	}

	for _, loc := range trackedMatch.FindAllStringSubmatchIndex(text, -1) {
		entry, ok := catalog.ByName(text[loc[2]:loc[3]])
		if !ok {
			continue
		}
		if !buildVerb.MatchString(clauseBefore(text[:loc[0]])) {
			continue
		}
		count := 1
		if secondBefore.MatchString(text[:loc[0]]) {
			count = 2
		}
		add(entry, count)
	}

	if entry, ok := catalog.ByName(icon); ok {
		add(entry, 1)
	}

	return signals
}

// clauseBefore returns the part of before that follows its last clause end.
func clauseBefore(before string) string {
	ends := clauseEnd.FindAllStringIndex(before, -1)
	if len(ends) == 0 {
		return before
	}
	return before[ends[len(ends)-1][1]:]
}
