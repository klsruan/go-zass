package zass

import (
	"math"
	"strings"
	"testing"

	"golang.org/x/image/font/gofont/goregular"
)

func TestMeasureLinesScalesFontMetrics(t *testing.T) {
	const input = "[V4+ Styles]\nFormat: Name, Fontname, Fontsize\nStyle: Default,Go,80\n"
	doc, err := Parse(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	face, err := ParseFont(goregular.TTF)
	if err != nil {
		t.Fatal(err)
	}
	event := Event{Style: "Default", Text: `ho{\p1}m 0 0 l 10 10{\p0}\N{\fscx150\fscy200}ho\N`}
	metrics, err := doc.MeasureLines(event, func(Typography) (*Font, error) { return face, nil })
	if err != nil {
		t.Fatal(err)
	}
	if len(metrics) != 3 || metrics[0].Width <= 0 || metrics[0].Ascent <= 0 ||
		math.Abs(metrics[0].Ascent+metrics[0].Descent-80) > 1.0/64 ||
		math.Abs(metrics[1].Width-metrics[0].Width*1.5) > 0.001 ||
		metrics[1].Ascent != metrics[0].Ascent*2 || metrics[1].Descent != metrics[0].Descent*2 ||
		metrics[2] != (LineMetrics{}) {
		t.Fatalf("unexpected metrics: %+v", metrics)
	}
}
