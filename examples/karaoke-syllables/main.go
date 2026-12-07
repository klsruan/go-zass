package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/klsruan/go-zass"
)

func main() {
	fontPath := flag.String("positions", "", "fonte TTF/OTF para calcular uma posição por trecho")
	boldPath := flag.String("bold-font", "", "fonte TTF/OTF para trechos em negrito no modo -positions")
	flag.Parse()
	if flag.NArg() != 2 || *boldPath != "" && *fontPath == "" {
		fmt.Fprintln(os.Stderr, "Usage: go run ./examples/karaoke-syllables [-positions font.ttf [-bold-font bold.ttf]] input.ass output.ass")
		os.Exit(2)
	}
	count, err := exportSyllables(flag.Arg(0), flag.Arg(1), *fontPath, *boldPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("%d eventos exportados para %s\n", count, flag.Arg(1))
}

func exportSyllables(inputPath, outputPath, fontPath, boldPath string) (int, error) {
	input, err := os.Open(inputPath)
	if err != nil {
		return 0, err
	}
	defer input.Close()
	doc, err := zass.Parse(input)
	if err != nil {
		return 0, err
	}
	if kind := doc.Info().ScriptType; !strings.EqualFold(kind, "v4.00+") {
		return 0, fmt.Errorf("this example exports ASS v4.00+, but the input declares %q", kind)
	}
	var resolve func(zass.Typography) (*zass.Font, error)
	if fontPath != "" {
		regular, err := loadFont(fontPath)
		if err != nil {
			return 0, err
		}
		bold := regular
		if boldPath != "" {
			bold, err = loadFont(boldPath)
			if err != nil {
				return 0, err
			}
		}
		resolve = func(style zass.Typography) (*zass.Font, error) {
			if style.Bold {
				return bold, nil
			}
			return regular, nil
		}
	}
	var output strings.Builder
	for _, section := range doc.Sections() {
		if strings.EqualFold(section.Name, "Events") {
			continue
		}
		if section.Name != "" {
			fmt.Fprintf(&output, "[%s]\n", section.Name)
		}
		for _, line := range section.Lines {
			fmt.Fprintln(&output, line)
		}
	}
	fmt.Fprintln(&output, "\n[Events]")
	fmt.Fprintln(&output, "Format: Layer, Start, End, Style, Name, MarginL, MarginR, MarginV, Effect, Text")

	count := 0
	for _, event := range doc.Events() {
		if event.Comment {
			continue
		}
		syllables := event.KaraokeSyllables()
		if len(syllables) == 0 {
			continue
		}
		if resolve != nil {
			written, err := writePositioned(&output, doc, event, resolve)
			if err != nil {
				return 0, err
			}
			count += written
			continue
		}
		parts := event.TextParts()
		for index, syllable := range syllables {
			if syllable.Text == "" {
				continue
			}
			start := event.Start + min(syllable.Start, event.End-event.Start)
			end := event.Start + min(syllable.End, event.End-event.Start)
			if end <= start {
				continue
			}
			fmt.Fprintf(&output, "Dialogue: %d,%s,%s,%s,%s,%d,%d,%d,karaoke-syllable,%s\n",
				event.Layer, timestamp(start), timestamp(end), event.Style, event.Name,
				event.MarginL, event.MarginR, event.MarginV, maskSyllable(parts, index))
			count++
		}
	}
	if count == 0 {
		return 0, fmt.Errorf("no karaoke syllables with text and a positive duration")
	}
	file, err := os.OpenFile(outputPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return 0, err
	}
	_, writeErr := file.WriteString(output.String())
	closeErr := file.Close()
	if writeErr != nil {
		return 0, writeErr
	}
	return count, closeErr
}

func loadFont(path string) (*zass.Font, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	face, err := zass.ParseFont(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return face, nil
}

func writePositioned(output *strings.Builder, doc *zass.Document, event zass.Event, resolve func(zass.Typography) (*zass.Font, error)) (int, error) {
	_, fragments, err := doc.LayoutKaraoke(event, resolve)
	if err != nil {
		return 0, err
	}
	count := 0
	for _, fragment := range fragments {
		start := event.Start + min(fragment.Start, event.End-event.Start)
		end := event.Start + min(fragment.End, event.End-event.Start)
		if end <= start || fragment.CoreWidth <= 0 {
			continue
		}
		text := styledFragmentText(fragment.Runs)
		fmt.Fprintf(output, "Dialogue: %d,%s,%s,%s,linha %d silaba %d,0,0,0,karaoke-position,{\\an7\\pos(%.2f,%.2f)}%s\n",
			event.Layer, timestamp(start), timestamp(end), event.Style,
			fragment.LineIndex+1, fragment.SyllableIndex+1, fragment.CoreX, fragment.Baseline-fragment.Ascent, text)
		count++
	}
	return count, nil
}

func styledFragmentText(runs []zass.StyledRun) string {
	var text strings.Builder
	var pieces []struct {
		text  string
		style zass.Typography
	}
	for _, run := range runs {
		if run.Drawing {
			continue
		}
		value := run.Part.Raw
		switch run.Part.Kind {
		case zass.PartSoftBreak:
			value = " "
		case zass.PartHardSpace:
			value = "\u00a0"
		}
		pieces = append(pieces, struct {
			text  string
			style zass.Typography
		}{value, run.Typography})
	}
	for len(pieces) > 0 {
		pieces[0].text = strings.TrimLeftFunc(pieces[0].text, unicode.IsSpace)
		if pieces[0].text != "" {
			break
		}
		pieces = pieces[1:]
	}
	for len(pieces) > 0 {
		last := len(pieces) - 1
		pieces[last].text = strings.TrimRightFunc(pieces[last].text, unicode.IsSpace)
		if pieces[last].text != "" {
			break
		}
		pieces = pieces[:last]
	}
	flagValue := func(enabled bool) int {
		if enabled {
			return 1
		}
		return 0
	}
	for _, piece := range pieces {
		style := piece.style
		weight := style.Weight
		if weight == 0 {
			weight = flagValue(style.Bold)
		}
		fmt.Fprintf(&text, "{\\fn%s\\fs%g\\fscx%g\\fscy%g\\fsp%g\\b%d\\i%d\\u%d\\s%d}%s",
			style.Font, style.Size, style.ScaleX, style.ScaleY, style.Spacing, weight,
			flagValue(style.Italic), flagValue(style.Underline), flagValue(style.StrikeOut),
			strings.ReplaceAll(piece.text, "\u00a0", `\h`))
	}
	return text.String()
}

// Keep all glyphs and line breaks in the event so the renderer computes the
// same layout. Mask the other syllables without altering their font metrics.
func maskSyllable(parts []zass.TextPart, active int) string {
	const hidden = `\alpha&HFF&`
	var text strings.Builder
	text.WriteString("{" + hidden + "}")
	index := -1
	for _, part := range parts {
		if part.Kind != zass.PartOverride {
			text.WriteString(part.Raw)
			continue
		}
		remaining := part.Raw
		for _, tag := range part.Tags() {
			before, after, _ := strings.Cut(remaining, tag.Raw)
			text.WriteString(before)
			remaining = after
			switch tag.Name {
			case "k", "K", "kf", "ko":
				if len(tag.Args) == 1 {
					if _, err := strconv.ParseUint(tag.Args[0], 10, 64); err == nil {
						index++
						if index == active {
							text.WriteString(`\alpha`)
						}
					}
				}
			case "kt":
			default:
				text.WriteString(tag.Raw)
			}
		}
		if index != active {
			text.WriteString(strings.TrimSuffix(remaining, "}") + hidden + "}")
		} else {
			text.WriteString(remaining)
		}
	}
	return text.String()
}

func timestamp(value time.Duration) string {
	cs := value / (10 * time.Millisecond)
	return fmt.Sprintf("%d:%02d:%02d.%02d", cs/360000, cs/6000%60, cs/100%60, cs%100)
}
