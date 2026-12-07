package zass

import (
	"math"
	"strings"
	"testing"

	"golang.org/x/image/font/gofont/goregular"
)

func TestLayoutEventPositionsBlockAndLines(t *testing.T) {
	const input = "[Script Info]\nPlayResX: 1920\nPlayResY: 1080\n" +
		"[V4+ Styles]\nFormat: Name, Fontname, Fontsize, Alignment, MarginL, MarginR, MarginV\n" +
		"Style: Romaji,Go,80,5,20,30,40\n"
	doc, err := Parse(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	face, err := ParseFont(goregular.TTF)
	if err != nil {
		t.Fatal(err)
	}
	resolve := func(Typography) (*Font, error) { return face, nil }
	centered, err := doc.LayoutEvent(Event{Style: "Romaji", Text: `{\pos(850,370)}ho\Ndef\Ng`}, resolve)
	if err != nil {
		t.Fatal(err)
	}
	close := func(a, b float64) bool { return math.Abs(a-b) < 0.001 }
	if centered.Anchor != (Point{850, 370}) || centered.Alignment != 5 || len(centered.Lines) != 3 ||
		!close(centered.Bounds.X+centered.Bounds.Width/2, 850) ||
		!close(centered.Bounds.Y+centered.Bounds.Height/2, 370) {
		t.Fatalf("incorrectly centered block: %+v", centered)
	}
	for _, line := range centered.Lines {
		if !close(line.Bounds.X+line.Bounds.Width/2, 850) ||
			line.Baseline <= line.Bounds.Y || line.Baseline >= line.Bounds.Y+line.Bounds.Height {
			t.Fatalf("incorrectly centered line: %+v", line)
		}
	}
	implicit, err := doc.LayoutEvent(Event{Style: "Romaji", MarginR: 60, Text: `{\an3}ho`}, resolve)
	if err != nil {
		t.Fatal(err)
	}
	if implicit.Alignment != 3 || implicit.Anchor != (Point{1860, 1040}) ||
		!close(implicit.Bounds.X+implicit.Bounds.Width, 1860) ||
		!close(implicit.Bounds.Y+implicit.Bounds.Height, 1040) {
		t.Fatalf("incorrect margin-based placement: %+v", implicit)
	}
}
