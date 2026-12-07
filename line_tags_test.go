package zass

import (
	"reflect"
	"testing"
)

func TestTagsKeepNestedArgumentsAndSource(t *testing.T) {
	const text = `{nota\k17\pos(850, 370)\fnC059\+fx\t(0,500,\clip(0,1,10,20)\bord3)\rDefault}`
	part := TextPart{Kind: PartOverride, Raw: text}
	want := []Tag{
		{Name: "k", Args: []string{"17"}, Raw: `\k17`},
		{Name: "pos", Args: []string{"850", "370"}, Raw: `\pos(850, 370)`},
		{Name: "fn", Args: []string{"C059"}, Raw: `\fnC059`},
		{Name: "+fx", Raw: `\+fx`},
		{Name: "t", Args: []string{"0", "500", `\clip(0,1,10,20)\bord3`}, Raw: `\t(0,500,\clip(0,1,10,20)\bord3)`},
		{Name: "r", Args: []string{"Default"}, Raw: `\rDefault`},
	}
	if got := part.Tags(); !reflect.DeepEqual(got, want) {
		t.Fatalf("Tags() = %#v, want %#v", got, want)
	}
}

func TestTagsSeparateParenthesesFromTrailingText(t *testing.T) {
	part := TextPart{Kind: PartOverride, Raw: `{\pos(850,370) nota\fn(Arial, Narrow)\r(Alternate, Wide)\t(0,500,\clip(0,1,10,20)) nota\k20}`}
	want := []Tag{
		{Name: "pos", Args: []string{"850", "370"}, Raw: `\pos(850,370) nota`},
		{Name: "fn", Args: []string{"(Arial, Narrow)"}, Raw: `\fn(Arial, Narrow)`},
		{Name: "r", Args: []string{"(Alternate, Wide)"}, Raw: `\r(Alternate, Wide)`},
		{Name: "t", Args: []string{"0", "500", `\clip(0,1,10,20)`}, Raw: `\t(0,500,\clip(0,1,10,20)) nota`},
		{Name: "k", Args: []string{"20"}, Raw: `\k20`},
	}
	if got := part.Tags(); !reflect.DeepEqual(got, want) {
		t.Fatalf("Tags() = %#v, want %#v", got, want)
	}
}
