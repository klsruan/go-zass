package zass

import (
	"math"
	"strings"
	"testing"
	"time"

	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
)

func TestLayoutKaraokeUsesLineAdvances(t *testing.T) {
	doc, err := Parse(strings.NewReader("[V4+ Styles]\nStyle: Default,Go,80\n"))
	if err != nil {
		t.Fatal(err)
	}
	face, err := ParseFont(goregular.TTF)
	if err != nil {
		t.Fatal(err)
	}
	event := Event{Style: "Default", Text: `{\an5\pos(850,370) nota\fsp2\k10}\hAV {\k60\fs40}sh\Ni{\b0}f{\k15\fs80}o`}
	layout, fragments, err := doc.LayoutKaraoke(event, func(Typography) (*Font, error) { return face, nil })
	if err != nil {
		t.Fatal(err)
	}
	if len(fragments) != 4 || len(layout.Lines) != 2 {
		t.Fatalf("unexpected lines or fragments: %+v, %+v", layout, fragments)
	}
	if layout.Anchor != (Point{X: 850, Y: 370}) {
		t.Fatalf("unexpected position anchor with text after the parentheses: %+v", layout.Anchor)
	}
	first := fragments[0]
	if first.CoreX <= first.X || first.CoreX+first.CoreWidth >= first.X+first.Width || first.CoreWidth <= 0 {
		t.Fatalf("syllable text bounds include whitespace: %+v", first)
	}
	sh, next := fragments[1], fragments[2]
	if sh.Ascent <= 0 || sh.Baseline-sh.Ascent <= layout.Lines[0].Bounds.Y {
		t.Fatalf("the smaller fragment must keep the line baseline: %+v", sh)
	}
	if sh.SyllableIndex != 1 || next.SyllableIndex != 1 || sh.Text != "sh" || next.Text != "if" ||
		sh.LineIndex != 0 || next.LineIndex != 1 || sh.Start != 100*time.Millisecond ||
		sh.End != 700*time.Millisecond || sh.Start != next.Start || sh.End != next.End {
		t.Fatalf("unexpected syllable fragments: %+v, %+v", sh, next)
	}
	for i, line := range layout.Lines {
		first, last := fragments[i*2], fragments[i*2+1]
		if math.Abs(first.X-line.Bounds.X) > 1e-9 ||
			math.Abs(first.X+first.Width-last.X) > 1e-9 ||
			math.Abs(last.X+last.Width-(line.Bounds.X+line.Bounds.Width)) > 1e-9 ||
			first.Baseline != line.Baseline || last.Baseline != line.Baseline {
			t.Fatalf("fragments do not match the advances on line %d: %+v, %+v, %+v", i, line, first, last)
		}
	}
}

func TestLayoutKaraokeCentersUsingBoldAdvances(t *testing.T) {
	doc, err := Parse(strings.NewReader("[V4+ Styles]\nStyle: Default,Go,80\n"))
	if err != nil {
		t.Fatal(err)
	}
	regular, err := ParseFont(goregular.TTF)
	if err != nil {
		t.Fatal(err)
	}
	bold, err := ParseFont(gobold.TTF)
	if err != nil {
		t.Fatal(err)
	}
	event := Event{Style: "Default", Text: `{\an5\pos(850,370)\k60}i{\k15\fnFallback\b1}naribibiite`}
	base, before, err := doc.LayoutKaraoke(event, func(Typography) (*Font, error) { return regular, nil })
	if err != nil {
		t.Fatal(err)
	}
	mixed, after, err := doc.LayoutKaraoke(event, func(style Typography) (*Font, error) {
		if style.Font == "Fallback" && style.Bold {
			return bold, nil
		}
		return regular, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	delta := mixed.Bounds.Width - base.Bounds.Width
	if delta == 0 || len(before) != 2 || len(after) != 2 ||
		math.Abs(after[0].CoreX-before[0].CoreX+delta/2) > 1e-9 ||
		after[0].CoreWidth != before[0].CoreWidth {
		t.Fatalf("incorrect centering with the bold font: %+v, %+v", before, after)
	}
}
