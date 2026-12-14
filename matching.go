// Ported from ssddanbrown/htmldiff v2.0.0 (src/MatchFinder.php, b7bc848b, MIT License).
// Ported from ssddanbrown/htmldiff v2.0.0 (src/DiffMatch.php, b7bc848b, MIT License).
// Ported from ssddanbrown/htmldiff v2.0.0 (src/MatchOptions.php, b7bc848b, MIT License).

package htmldiff

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

type diffMatch struct {
	old, new, size int
}

func (m diffMatch) endOld() int { return m.old + m.size }
func (m diffMatch) endNew() int { return m.new + m.size }

func (m diffMatch) touches(next diffMatch) bool {
	return m.endOld() == next.old && m.endNew() == next.new
}

type matchFinder struct {
	old, new                    []string
	pruneThreshold              float64
	granularity                 int
	comparisons, maxComparisons int
	windows, maxWindows         int
	keyBytes, maxKeyBytes       int
}

func newMatchFinder(old, newWords []string, accuracy float64, ignoreWhitespace bool, limits Limits) *matchFinder {
	normalize := func(words []string) []string {
		keys := make([]string, len(words))
		for i, word := range words {
			key := stripAnyAttributes(word)
			if ignoreWhitespace && isWhitespace(key) {
				key = " "
			}
			keys[i] = key
		}
		return keys
	}
	return &matchFinder{
		old: normalize(old), new: normalize(newWords),
		pruneThreshold: float64(len(newWords)) * accuracy,
		granularity:    min(4, len(old), len(newWords)),
		maxComparisons: limits.MaxMatchComparisons,
		maxWindows:     limits.MaxMatchWindows,
		maxKeyBytes:    limits.MaxMatchKeyBytes,
	}
}

func (f *matchFinder) chargeWindow(window []string) (int, error) {
	if f.windows == f.maxWindows {
		return 0, &Error{
			Kind:    ErrWorkBudgetExceeded,
			Name:    "MaxMatchWindows",
			Max:     f.maxWindows,
			Message: fmt.Sprintf("matching exceeded the work budget of %d windows", f.maxWindows),
		}
	}
	windowBytes := 0
	for _, token := range window {
		if len(token) > f.maxKeyBytes-f.keyBytes-windowBytes {
			return 0, &Error{
				Kind:    ErrWorkBudgetExceeded,
				Name:    "MaxMatchKeyBytes",
				Max:     f.maxKeyBytes,
				Message: fmt.Sprintf("matching exceeded the work budget of %d key bytes", f.maxKeyBytes),
			}
		}
		windowBytes += len(token)
	}
	f.windows++
	f.keyBytes += windowBytes
	return windowBytes, nil
}

func joinWindow(window []string, size int) string {
	if len(window) == 1 {
		return window[0]
	}
	var b strings.Builder
	b.Grow(size)
	for _, token := range window {
		b.WriteString(token)
	}
	return b.String()
}

type search struct {
	oldStart, oldEnd, newStart, newEnd int
	match                              diffMatch // A nonempty match is ready to emit.
}

func (f *matchFinder) findMatchingBlocks() ([]diffMatch, error) {
	var matches []diffMatch
	stack := []search{{oldEnd: len(f.old), newEnd: len(f.new)}}
	for len(stack) != 0 {
		last := len(stack) - 1
		task := stack[last]
		stack = stack[:last]
		if task.match.size != 0 {
			matches = append(matches, task.match)
			continue
		}
		found, err := f.findMatch(task)
		if err != nil {
			return nil, err
		}
		if found.size == 0 {
			continue
		}
		// Push right, match, then left to emit matches in document order.
		if found.endOld() < task.oldEnd && found.endNew() < task.newEnd {
			stack = append(stack, search{
				oldStart: found.endOld(), oldEnd: task.oldEnd,
				newStart: found.endNew(), newEnd: task.newEnd,
			})
		}
		stack = append(stack, search{match: found})
		if task.oldStart < found.old && task.newStart < found.new {
			stack = append(stack, search{
				oldStart: task.oldStart, oldEnd: found.old,
				newStart: task.newStart, newEnd: found.new,
			})
		}
	}
	return matches, nil
}

func (f *matchFinder) findMatch(task search) (diffMatch, error) {
	if f.pruneThreshold < 1 {
		return diffMatch{}, nil
	}
	for width := min(f.granularity, task.oldEnd-task.oldStart, task.newEnd-task.newStart); width > 0; width-- {
		indices := make(map[string][]int)
		for end := task.newStart + width - 1; end < task.newEnd; end++ {
			window := f.new[end-width+1 : end+1]
			size, err := f.chargeWindow(window)
			if err != nil {
				return diffMatch{}, err
			}
			key := joinWindow(window, size)
			indices[key] = append(indices[key], end)
		}
		for key, positions := range indices {
			if float64(len(positions)) > f.pruneThreshold {
				delete(indices, key)
			}
		}
		if len(indices) == 0 {
			continue
		}

		type runAt struct{ position, length int }
		var previous, current []runAt
		var best diffMatch
		bestRun := 0
		for end := task.oldStart + width - 1; end < task.oldEnd; end++ {
			window := f.old[end-width+1 : end+1]
			size, err := f.chargeWindow(window)
			if err != nil {
				return diffMatch{}, err
			}
			key := joinWindow(window, size)
			current = current[:0]
			predecessor := 0
			for _, position := range indices[key] {
				if f.comparisons == f.maxComparisons {
					return diffMatch{}, &Error{Kind: ErrWorkBudgetExceeded, Max: f.maxComparisons}
				}
				f.comparisons++

				// Both rows are sorted. Visit each predecessor at most once.
				target := position - 1
				for predecessor < len(previous) && previous[predecessor].position < target {
					predecessor++
				}
				run := 1
				if predecessor < len(previous) && previous[predecessor].position == target {
					run += previous[predecessor].length
				}
				current = append(current, runAt{position, run})
				if run > bestRun {
					bestRun = run
					size := run + width - 1
					best = diffMatch{old: end + 1 - size, new: position + 1 - size, size: size}
				}
			}
			previous, current = current, previous
		}
		if best.size != 0 {
			return best, nil
		}
	}
	return diffMatch{}, nil
}

func removeOrphans(old, newWords []string, matches []diffMatch, threshold float64) []diffMatch {
	matches = append(matches, diffMatch{old: len(old), new: len(newWords)})
	if threshold == 0 {
		return matches
	}
	kept := matches[:0]
	previous := diffMatch{}
	for i, current := range matches[:len(matches)-1] {
		next := matches[i+1]
		keep := previous.touches(current) || current.touches(next)
		if !keep {
			oldDistance := wordsLength(old[previous.endOld():next.old])
			newDistance := wordsLength(newWords[previous.endNew():next.new])
			matchLength := wordsLength(newWords[current.new:current.endNew()])
			keep = float64(matchLength) > float64(max(oldDistance, newDistance))*threshold
		}
		if keep {
			kept = append(kept, current)
		}
		// PHP advances previous whether or not it emitted the current match.
		previous = current
	}
	return append(kept, matches[len(matches)-1])
}

func wordsLength(words []string) int {
	length := 0
	for _, word := range words {
		length += utf8.RuneCountInString(word)
	}
	return length
}
