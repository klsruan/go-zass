package zass

import (
	"os"
	"slices"
	"testing"
	"time"
)

func TestKaraokeSyllablesFromExample(t *testing.T) {
	file, err := os.Open("testdata/dart-ass-example.ass")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	doc, err := Parse(file)
	if err != nil {
		t.Fatal(err)
	}

	for _, event := range doc.Events() {
		if event.Comment || event.Style != "Romaji" {
			continue
		}
		got := event.KaraokeSyllables()
		want := []KaraokeSyllable{
			{Text: "ho", Start: 0, End: 170 * time.Millisecond, Tag: "k"},
			{Text: "u", Start: 170 * time.Millisecond, End: 370 * time.Millisecond, Tag: "k"},
			{Text: "ka", Start: 370 * time.Millisecond, End: 730 * time.Millisecond, Tag: "k"},
		}
		if len(got) < 6 || !slices.Equal(got[:3], want) {
			t.Fatalf("unexpected syllables: %+v", got)
		}
		if s := got[5]; s.Text != `sh\Ni` || s.End-s.Start != 600*time.Millisecond {
			t.Fatalf("unexpected syllable containing a line break: %+v", s)
		}
		return
	}
	t.Fatal("no Romaji dialogue found")
}

func TestKaraokeSyllablesExplicitOffset(t *testing.T) {
	event := Event{Text: `prefixo{\K0\kt100\kf20}a{\ko-2}b{\ko10}c`}
	want := []KaraokeSyllable{
		{Start: 0, End: 0, Tag: "K"},
		{Text: "ab", Start: time.Second, End: 1200 * time.Millisecond, Tag: "kf"},
		{Text: "c", Start: 1200 * time.Millisecond, End: 1300 * time.Millisecond, Tag: "ko"},
	}
	if got := event.KaraokeSyllables(); !slices.Equal(got, want) {
		t.Fatalf("KaraokeSyllables() = %+v, want %+v", got, want)
	}
}

func TestKaraokeFragmentsAcrossLogicalLines(t *testing.T) {
	event := Event{Text: `prefixo\N{\k60}sh\Ni{\b1}\nfo\N\N{\k0\k20}fim`}
	want := []KaraokeFragment{
		{LineIndex: 1, SyllableIndex: 0, Text: "sh"},
		{LineIndex: 2, SyllableIndex: 0, Text: `i\nfo`},
		{LineIndex: 4, SyllableIndex: 2, Text: "fim"},
	}
	if got := event.KaraokeFragments(); !slices.Equal(got, want) {
		t.Fatalf("KaraokeFragments() = %+v, want %+v", got, want)
	}
	if s := event.KaraokeSyllables()[0]; s.Text != `sh\Ni\nfo\N\N` || s.End != 600*time.Millisecond {
		t.Fatalf("unexpected original syllable: %+v", s)
	}
}
