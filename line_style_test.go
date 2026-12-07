package zass

import (
	"strings"
	"testing"
)

func TestStyledRunsApplyAndResetTypography(t *testing.T) {
	const styles = "[V4+ Styles]\nFormat: Name, Fontname, Fontsize, Bold, Italic\n" +
		"Style: Default,Arial,40,0,0\nStyle: Alternate,Georgia,25,-1,-1\n"
	doc, err := Parse(strings.NewReader(styles))
	if err != nil {
		t.Fatal(err)
	}
	event := Event{Style: "Default", Text: `a{\fnC059\b1\i1\u1\s1\fs50\fscx120\fscy90\fsp2}b\N{\fs+2\b500}c{\rAlternate}d{\fnC059\fn\i0\i}e{\r}f`}
	runs := doc.StyledRuns(event)
	if len(runs) != 7 {
		t.Fatalf("unexpected runs: %+v", runs)
	}
	base := Typography{Font: "Arial", Size: 40, ScaleX: 100, ScaleY: 100}
	overridden := Typography{Font: "C059", Size: 50, ScaleX: 120, ScaleY: 90, Spacing: 2,
		Bold: true, Italic: true, Underline: true, StrikeOut: true}
	relative := overridden
	relative.Size, relative.Bold, relative.Weight = 60, false, 500
	alternate := Typography{Font: "Georgia", Size: 25, ScaleX: 100, ScaleY: 100, Bold: true, Italic: true}
	want := []StyledRun{
		{Part: TextPart{PartText, "a"}, StyleName: "Default", Typography: base},
		{Part: TextPart{PartText, "b"}, StyleName: "Default", Typography: overridden},
		{Part: TextPart{PartHardBreak, `\N`}, StyleName: "Default", Typography: overridden},
		{Part: TextPart{PartText, "c"}, LineIndex: 1, StyleName: "Default", Typography: relative},
		{Part: TextPart{PartText, "d"}, LineIndex: 1, StyleName: "Alternate", Typography: alternate},
		{Part: TextPart{PartText, "e"}, LineIndex: 1, StyleName: "Alternate", Typography: alternate},
		{Part: TextPart{PartText, "f"}, LineIndex: 1, StyleName: "Default", Typography: base},
	}
	for i, run := range runs {
		if run != want[i] {
			t.Errorf("run %d = %+v, want %+v", i, run, want[i])
		}
	}
}
