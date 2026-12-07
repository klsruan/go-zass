package zass

import (
	"slices"
	"strings"
	"testing"
)

func TestTextPartsPreserveASS(t *testing.T) {
	event := Event{Text: `{\k17\pos(850,370)}Olá\hGo\Nmundo\n{nota}fim{aberto`}
	want := []TextPart{
		{PartOverride, `{\k17\pos(850,370)}`},
		{PartText, "Olá"},
		{PartHardSpace, `\h`},
		{PartText, "Go"},
		{PartHardBreak, `\N`},
		{PartText, "mundo"},
		{PartSoftBreak, `\n`},
		{PartOverride, "{nota}"},
		{PartText, "fim{aberto"},
	}
	got := event.TextParts()
	if !slices.Equal(got, want) {
		t.Fatalf("TextParts() = %+v, want %+v", got, want)
	}
	var rebuilt strings.Builder
	for _, part := range got {
		rebuilt.WriteString(part.Raw)
	}
	if rebuilt.String() != event.Text {
		t.Fatal("the parts do not reconstruct the original text")
	}
}

func TestLogicalLines(t *testing.T) {
	event := Event{Text: `\N{\k60}sh\Ni\nfo\N`}
	lines := event.LogicalLines()
	if len(lines) != 4 || len(lines[0].Parts) != 0 || len(lines[3].Parts) != 0 {
		t.Fatalf("empty lines were not preserved: %+v", lines)
	}
	if want := []TextPart{{PartOverride, `{\k60}`}, {PartText, "sh"}}; !slices.Equal(lines[1].Parts, want) {
		t.Fatalf("parts before the break: %+v", lines[1].Parts)
	}
	if want := []TextPart{{PartText, "i"}, {PartSoftBreak, `\n`}, {PartText, "fo"}}; !slices.Equal(lines[2].Parts, want) {
		t.Fatalf("parts after the break: %+v", lines[2].Parts)
	}
	var rebuilt strings.Builder
	for _, line := range lines {
		for _, part := range line.Parts {
			rebuilt.WriteString(part.Raw)
		}
		rebuilt.WriteString(line.BreakAfter)
	}
	if rebuilt.String() != event.Text {
		t.Fatalf("reconstructed text: %q", rebuilt.String())
	}
}
