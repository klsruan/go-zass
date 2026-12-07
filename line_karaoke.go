package zass

import (
	"math"
	"strconv"
	"strings"
	"time"
)

// KaraokeSyllable contains the text and timing relative to the event start.
// Tag is the original duration command name: k, K, kf or ko.
type KaraokeSyllable struct {
	Text       string
	Start, End time.Duration
	Tag        string
}

// KaraokeFragment is the part of a syllable that belongs to one logical line.
// The zero-based indices refer to Event.LogicalLines and Event.KaraokeSyllables.
type KaraokeFragment struct {
	LineIndex     int
	SyllableIndex int
	Text          string
}

// KaraokeFragments returns nonempty syllable fragments in source order.
// Hard breaks delimit fragments and soft breaks remain in their text.
func (e Event) KaraokeFragments() []KaraokeFragment {
	var fragments []KaraokeFragment
	e.karaokeSyllables(func(fragment KaraokeFragment, _, _ int) {
		fragments = append(fragments, fragment)
	})
	return fragments
}

// KaraokeSyllables reads top-level karaoke tags in source order. Text before
// the first duration tag is skipped. ASS escapes are retained in syllable text.
// Invalid or overflowing time arguments are ignored.
func (e Event) KaraokeSyllables() []KaraokeSyllable {
	return e.karaokeSyllables(nil)
}

func (e Event) karaokeSyllables(emitFragment func(KaraokeFragment, int, int)) []KaraokeSyllable {
	var syllables []KaraokeSyllable
	var text strings.Builder
	var current KaraokeSyllable
	var cursor time.Duration
	lineIndex, fragmentStart := 0, 0
	runIndex, fragmentRunStart := 0, 0
	flushFragment := func() {
		if emitFragment != nil && fragmentStart < text.Len() {
			emitFragment(KaraokeFragment{
				LineIndex: lineIndex, SyllableIndex: len(syllables), Text: text.String()[fragmentStart:],
			}, fragmentRunStart, runIndex)
		}
	}
	flush := func() {
		if current.Tag != "" {
			flushFragment()
			current.Text = text.String()
			syllables = append(syllables, current)
			text.Reset()
			fragmentStart = 0
			fragmentRunStart = runIndex
		}
	}

	for _, part := range e.TextParts() {
		if part.Kind == PartHardBreak {
			flushFragment()
			if current.Tag != "" {
				text.WriteString(part.Raw)
			}
			fragmentStart = text.Len()
			runIndex++
			fragmentRunStart = runIndex
			lineIndex++
			continue
		}
		if part.Kind != PartOverride {
			if current.Tag != "" {
				text.WriteString(part.Raw)
			}
			runIndex++
			continue
		}
		for _, tag := range part.Tags() {
			switch tag.Name {
			case "kt":
				if offset, ok := karaokeTime(tag.Args); ok {
					cursor = offset
				}
			case "k", "K", "kf", "ko":
				duration, ok := karaokeTime(tag.Args)
				if !ok || duration > math.MaxInt64-cursor {
					continue
				}
				flush()
				fragmentRunStart = runIndex
				current = KaraokeSyllable{Start: cursor, End: cursor + duration, Tag: tag.Name}
				cursor = current.End
			}
		}
	}
	flush()
	return syllables
}

func karaokeTime(args []string) (time.Duration, bool) {
	if len(args) != 1 {
		return 0, false
	}
	cs, err := strconv.ParseUint(args[0], 10, 64)
	if err != nil || cs > uint64(math.MaxInt64/centisecond) {
		return 0, false
	}
	return time.Duration(cs) * centisecond, true
}
