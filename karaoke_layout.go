package zass

import "time"

// PositionedKaraokeFragment contains its advance range, absolute baseline Y
// and timing relative to the event's start. X is in script coordinates.
type PositionedKaraokeFragment struct {
	KaraokeFragment
	X, Width, Baseline float64
	// CoreX and CoreWidth exclude the whitespace around the fragment.
	CoreX, CoreWidth float64
	// Ascent is the distance from the fragment's top to the line baseline.
	Ascent     float64
	Start, End time.Duration
	// Runs holds the fragment's text parts and their active typography.
	Runs []StyledRun
}

// LayoutKaraoke returns the event layout and the positioned karaoke fragments
// from one measurement pass. Fragment widths use the line's advances, including
// the incoming spacing and pair kerning at a fragment boundary.
func (d *Document) LayoutKaraoke(event Event, resolve func(Typography) (*Font, error)) (EventLayout, []PositionedKaraokeFragment, error) {
	type fragmentRange struct {
		fragment   KaraokeFragment
		first, end int
	}
	var ranges []fragmentRange
	syllables := event.karaokeSyllables(func(fragment KaraokeFragment, first, end int) {
		ranges = append(ranges, fragmentRange{fragment, first, end})
	})
	var advances []runAdvance
	if len(ranges) > 0 {
		advances = make([]runAdvance, ranges[len(ranges)-1].end)
	}
	layout, err := d.layoutEvent(event, resolve, func(index int, advance runAdvance) {
		if index < len(advances) {
			advances[index] = advance
		}
	})
	if err != nil {
		return EventLayout{}, nil, err
	}

	var fragments []PositionedKaraokeFragment
	for _, span := range ranges {
		fragment := span.fragment
		line := layout.Lines[fragment.LineIndex]
		syllable := syllables[fragment.SyllableIndex]
		start := advances[span.first].start
		end := advances[span.end-1].end
		coreStart, coreEnd := start, start
		hasCore := false
		var ascent float64
		runs := make([]StyledRun, 0, span.end-span.first)
		for _, advance := range advances[span.first:span.end] {
			runs = append(runs, advance.run)
			if advance.hasCore {
				ascent = max(ascent, advance.ascent)
				if !hasCore {
					coreStart = advance.coreStart
					hasCore = true
				}
				coreEnd = advance.coreEnd
			}
		}
		fragments = append(fragments, PositionedKaraokeFragment{
			KaraokeFragment: fragment,
			X:               line.Bounds.X + start,
			Width:           end - start,
			CoreX:           line.Bounds.X + coreStart,
			CoreWidth:       coreEnd - coreStart,
			Ascent:          ascent,
			Runs:            runs,
			Baseline:        line.Baseline,
			Start:           syllable.Start,
			End:             syllable.End,
		})
	}
	return layout, fragments, nil
}
