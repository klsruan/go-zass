package zass

import (
	"bytes"
	"os"
	"strings"
	"testing"
	"time"
)

func TestRoundTripDartExample(t *testing.T) {
	input, err := os.ReadFile("testdata/dart-ass-example.ass")
	if err != nil {
		t.Fatal(err)
	}
	doc, err := Parse(bytes.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	if len(doc.Events()) == 0 {
		t.Fatal("no events found in the Dart example")
	}
	var out bytes.Buffer
	n, err := doc.WriteTo(&out)
	if err != nil || n != int64(len(input)) || !bytes.Equal(input, out.Bytes()) {
		t.Fatalf("writing changed the example (%d bytes, error %v)", n, err)
	}
}

func TestScriptInfo(t *testing.T) {
	const input = "[script info]\r\n; Title: ignorado\r\nTitle: Abertura: Parte 1\r\n" +
		"ScriptType: v4.00+\r\nPlayResX: 1920\r\nPlayResY: inválido\r\n" +
		"[Outra seção]\r\nTitle: outro título\r\nPlayResY: 1080"
	doc, err := Parse(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	want := ScriptInfo{Title: "Abertura: Parte 1", ScriptType: "v4.00+", PlayResX: 1920}
	if got := doc.Info(); got.Title != want.Title || got.ScriptType != want.ScriptType ||
		got.PlayResX != want.PlayResX || got.PlayResY != want.PlayResY || len(got.Fields()) != 4 {
		t.Fatalf("Info() = %+v, want %+v", got, want)
	}
}

func TestStylesFollowSectionFormat(t *testing.T) {
	const input = "[V4+ Styles]\nFormat: Fontname, Fontsize, Name\n" +
		"Style: Calisto MT,26,Translation\nStyle: Arial,52,Default\n" +
		"[V4 Styles]\nStyle: Legacy,Times New Roman,24\n" +
		"[Other]\nStyle: Ignored,Arial,12"
	doc, err := Parse(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	styles := doc.Styles()
	if len(styles) != 3 || styles[0].Name != "Translation" || styles[0].Font != "Calisto MT" ||
		styles[1].Name != "Default" || styles[1].Font != "Arial" ||
		styles[2].Name != "Legacy" || styles[2].Font != "Times New Roman" {
		t.Fatalf("unexpected styles: %+v", styles)
	}
	if field := styles[0].Fields()[1]; field != (Field{Name: "Fontsize", Value: "26"}) {
		t.Fatalf("unexpected style field: %+v", field)
	}
}

func TestASS2EventAndAttachments(t *testing.T) {
	const input = "[Script Info]\r\nScriptType: v4.00++\r\nLayoutResY: 720\r\n" +
		"[Fonts]\r\nfontname: embedded.ttf\r\n!1*D\r\n\r\n" +
		"[Graphics]\r\nfilename: embedded.bmp\r\n!!\r\n\r\n" +
		"[Events]\r\nDialogue: 3,0:00:01.00,0:00:02.00,Default,Alice,10,20,30,40,,{\\pos(1,2)}Olá, mundo"
	doc, err := Parse(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	if doc.Info().LayoutResY != 720 || len(doc.Sections()) != 4 {
		t.Fatal("unexpected metadata or sections")
	}
	want := Event{Start: time.Second, End: 2 * time.Second, Layer: 3, Style: "Default",
		Name: "Alice", MarginL: 10, MarginR: 20, MarginT: 30, MarginB: 40, Text: `{\pos(1,2)}Olá, mundo`}
	if events := doc.Events(); len(events) != 1 || events[0] != want {
		t.Fatalf("unexpected events: %+v", events)
	}
	attachments := doc.Attachments()
	if len(attachments) != 2 || attachments[0].Name != "embedded.ttf" || attachments[1].Section != "Graphics" {
		t.Fatalf("unexpected attachments: %+v", attachments)
	}
	for i, want := range [][]byte{{1, 2, 99}, {0}} {
		data, err := attachments[i].Decode()
		if err != nil || !bytes.Equal(data, want) {
			t.Fatalf("attachment %d: data %v, error %v", i, data, err)
		}
	}
	var out strings.Builder
	if _, err := doc.WriteTo(&out); err != nil || out.String() != input {
		t.Fatalf("writing changed the document: %v", err)
	}
}

func TestFlow(t *testing.T) {
	const input = "\ufeff[Events]\r\nFormat: Style, End, Start, Effect, Text\r\n" +
		"Dialogue: Default,0:00:02.00,0:00:01.00,,{\\kf50}Olá, mundo\r\n" +
		"Dialogue: Default,0:00:02.00,0:00:01.00,,\\k50 sem bloco\r\n" +
		"Comment: Default,0:00:02.00,0:00:01.00,,{\\k50}Comentário"
	doc, err := Parse(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	count, err := doc.Flow().SelectAll(false).WhereKaraoke().
		ShiftTime(-1500 * time.Millisecond).
		MapText(func(text string) string { return strings.Replace(text, "mundo", "Go", 1) }).Run()
	if err != nil || count != 1 {
		t.Fatalf("changed = %d, error = %v", count, err)
	}
	const before = `0:00:02.00,0:00:01.00,,{\kf50}Olá, mundo`
	const after = `0:00:00.50,0:00:00.00,,{\kf50}Olá, Go`
	want := strings.Replace(input, before, after, 1)
	var out strings.Builder
	if _, err := doc.WriteTo(&out); err != nil || out.String() != want {
		t.Fatalf("unexpected output %q, error %v", out.String(), err)
	}

	_, err = doc.Flow().SelectAll(true).ShiftTime(time.Second).
		MapText(func(string) string { return "\n" }).Run()
	if err == nil {
		t.Fatal("expected an error for a literal line break")
	}
	out.Reset()
	if _, err := doc.WriteTo(&out); err != nil || out.String() != want {
		t.Fatalf("the failed flow changed the document: %q, error %v", out.String(), err)
	}
}
