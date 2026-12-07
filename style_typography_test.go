package zass

import (
	"strings"
	"testing"
)

func TestFindStyleTypography(t *testing.T) {
	const input = "[V4+ Styles]\nFormat: Fontname, Name, Fontsize, Bold, Italic, ScaleX, ScaleY, Spacing, Underline, StrikeOut\n" +
		"Style: Arial,Romaji,52.5,-1,0,125,NaN,1.5,-1,0\n"
	doc, err := Parse(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	style, ok := doc.FindStyle("Romaji")
	if !ok {
		t.Fatal("Romaji style not found")
	}
	want := Typography{Font: "Arial", Size: 52.5, ScaleX: 125, ScaleY: 100, Spacing: 1.5, Bold: true, Underline: true}
	if got := style.Typography(); got != want {
		t.Fatalf("Typography() = %+v, want %+v", got, want)
	}
	if _, ok := doc.FindStyle("romaji"); ok {
		t.Fatal("style lookup must use the exact name")
	}
}
