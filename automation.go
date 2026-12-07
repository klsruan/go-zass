package zass

import (
	"fmt"
	"math"
	"regexp"
	"slices"
	"strings"
	"time"
)

var (
	overrideBlock = regexp.MustCompile(`\{[^{}]*\}`)
	karaokeTag    = regexp.MustCompile(`\\(?:k[fo]?|K)\s*[0-9]+`)
)

type flowStep func(Event, bool) (Event, bool, error)

// Flow applies a sequence of selection and editing steps to a document.
type Flow struct {
	document *Document
	steps    []flowStep
}

// Flow starts with an empty selection.
func (d *Document) Flow() *Flow {
	return &Flow{document: d}
}

// SelectAll selects every dialogue and optionally includes comments.
func (f *Flow) SelectAll(includeComments bool) *Flow {
	f.steps = append(f.steps, func(event Event, _ bool) (Event, bool, error) {
		return event, includeComments || !event.Comment, nil
	})
	return f
}

// Where retains selected events that match predicate.
func (f *Flow) Where(predicate func(Event) bool) *Flow {
	f.steps = append(f.steps, func(event Event, selected bool) (Event, bool, error) {
		return event, selected && predicate(event), nil
	})
	return f
}

// WhereKaraoke retains events with a karaoke duration tag in an override block.
func (f *Flow) WhereKaraoke() *Flow {
	return f.Where(func(event Event) bool {
		for _, block := range overrideBlock.FindAllString(event.Text, -1) {
			if karaokeTag.MatchString(block) {
				return true
			}
		}
		return false
	})
}

// MapText applies transform to the ASS text of each selected event.
func (f *Flow) MapText(transform func(string) string) *Flow {
	f.steps = append(f.steps, func(event Event, selected bool) (Event, bool, error) {
		if selected {
			event.Text = transform(event.Text)
			if strings.ContainsAny(event.Text, "\r\n") {
				return event, selected, fmt.Errorf("use \\N for line breaks in ASS text")
			}
		}
		return event, selected, nil
	})
	return f
}

// ShiftTime truncates delta to centiseconds and clamps shifted times at zero.
func (f *Flow) ShiftTime(delta time.Duration) *Flow {
	delta = delta.Truncate(centisecond)
	f.steps = append(f.steps, func(event Event, selected bool) (Event, bool, error) {
		if selected {
			if delta > 0 && max(event.Start, event.End) > math.MaxInt64-delta {
				return event, selected, fmt.Errorf("time shift exceeds the supported range")
			}
			event.Start = max(0, event.Start+delta)
			event.End = max(event.Start, event.End+delta)
		}
		return event, selected, nil
	})
	return f
}

// Run applies the steps in order and returns the number of changed events.
// On error, the document is left unchanged.
func (f *Flow) Run() (int, error) {
	lines := slices.Clone(f.document.lines)
	selected := make([]bool, len(lines))
	for _, step := range f.steps {
		for i := range lines {
			if lines[i].fields == nil {
				continue
			}
			event, keep, err := step(lines[i].event, selected[i])
			if err != nil {
				return 0, fmt.Errorf("line %d: %w", i+1, err)
			}
			lines[i].event, selected[i] = event, keep
		}
	}
	changed := 0
	for i, original := range f.document.lines {
		if lines[i].event != original.event {
			lines[i].update(original.event)
			changed++
		}
	}
	f.document.lines = lines
	return changed, nil
}

func (l *line) update(previous Event) {
	l.fields = slices.Clone(l.fields)
	if l.event.Start != previous.Start {
		l.fields[l.format.start] = withOriginalSpacing(l.fields[l.format.start], formatTime(l.event.Start))
	}
	if l.event.End != previous.End {
		l.fields[l.format.end] = withOriginalSpacing(l.fields[l.format.end], formatTime(l.event.End))
	}
	l.fields[l.format.text] = l.event.Text
	kind, _, _ := strings.Cut(l.raw, ":")
	l.raw = kind + ":" + strings.Join(l.fields, ",")
}

func withOriginalSpacing(original, value string) string {
	left := len(original) - len(strings.TrimLeft(original, " \t"))
	right := len(strings.TrimRight(original, " \t"))
	return original[:left] + value + original[right:]
}
