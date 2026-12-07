package zass

import "strings"

// TextPartKind describes a component of an ASS event's text.
type TextPartKind uint8

const (
	PartText TextPartKind = iota
	PartOverride
	PartHardBreak
	PartSoftBreak
	PartHardSpace
)

// TextPart contains the original substring, including its ASS delimiters.
type TextPart struct {
	Kind TextPartKind
	Raw  string
}

// LogicalLine contains the parts before the next explicit hard break.
// BreakAfter is the original hard break, or empty on the last line.
type LogicalLine struct {
	Parts      []TextPart
	BreakAfter string
}

// LogicalLines splits an event on hard breaks (\N). Soft breaks remain in
// Parts because how they display depends on the wrap mode. Empty lines are kept.
func (e Event) LogicalLines() []LogicalLine {
	lines := []LogicalLine{{}}
	for _, part := range e.TextParts() {
		line := &lines[len(lines)-1]
		if part.Kind == PartHardBreak {
			line.BreakAfter = part.Raw
			lines = append(lines, LogicalLine{})
			continue
		}
		line.Parts = append(line.Parts, part)
	}
	return lines
}

// TextParts splits an event's text into literal runs, override blocks and
// special escapes. It keeps tags and vector drawing commands as source text.
// Concatenating every part's Raw field reconstructs Event.Text exactly.
func (e Event) TextParts() []TextPart {
	text := e.Text
	var parts []TextPart
	start := 0
	for i := 0; i < len(text); {
		kind, end := partAt(text, i)
		if end == i {
			i++
			continue
		}
		if start < i {
			parts = append(parts, TextPart{Kind: PartText, Raw: text[start:i]})
		}
		parts = append(parts, TextPart{Kind: kind, Raw: text[i:end]})
		i, start = end, end
	}
	if start < len(text) {
		parts = append(parts, TextPart{Kind: PartText, Raw: text[start:]})
	}
	return parts
}

func partAt(text string, i int) (TextPartKind, int) {
	switch text[i] {
	case '{':
		// A second opening brace leaves the first one as literal text.
		if offset := strings.IndexAny(text[i+1:], "{}"); offset >= 0 {
			close := i + 1 + offset
			if text[close] == '}' {
				return PartOverride, close + 1
			}
		}
	case '\\':
		if i+1 < len(text) {
			switch text[i+1] {
			case 'N':
				return PartHardBreak, i + 2
			case 'n':
				return PartSoftBreak, i + 2
			case 'h':
				return PartHardSpace, i + 2
			}
		}
	}
	return PartText, i
}
