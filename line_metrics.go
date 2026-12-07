package zass

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"unicode"

	"golang.org/x/image/font"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
)

// Font is a parsed TrueType or OpenType face for unhinted measurement.
type Font struct {
	face            *sfnt.Font
	em              float64
	ascent, descent float64
}

// ParseFont parses a single font face. The caller must keep data unchanged.
func ParseFont(data []byte) (*Font, error) {
	face, err := sfnt.Parse(data)
	if err != nil {
		return nil, err
	}
	em := face.UnitsPerEm()
	if em <= 0 {
		return nil, errors.New("font has no valid units per em")
	}
	nativeSize := fixed.Int26_6(em) * 64
	metrics, err := face.Metrics(nil, nativeSize, font.HintingNone)
	if err != nil {
		return nil, err
	}
	ascent, descent := float64(metrics.Ascent)/64, float64(metrics.Descent)/64
	// Like FreeType's real-dimension sizing in Dart ASS and libass,
	// prefer the Windows ascent/descent stored in OS/2 when available.
	if os2 := fontTable(data, "OS/2"); len(os2) >= 78 {
		winAscent := binary.BigEndian.Uint16(os2[74:76])
		winDescent := binary.BigEndian.Uint16(os2[76:78])
		if winAscent != 0 || winDescent != 0 {
			ascent, descent = float64(winAscent), float64(winDescent)
		}
	}
	if ascent+descent <= 0 {
		bounds, err := face.Bounds(nil, nativeSize, font.HintingNone)
		if err != nil {
			return nil, err
		}
		ascent, descent = -float64(bounds.Min.Y)/64, float64(bounds.Max.Y)/64
	}
	if ascent+descent <= 0 {
		return nil, errors.New("font has no valid ascent and descent")
	}
	return &Font{face: face, em: float64(em), ascent: ascent, descent: descent}, nil
}

func fontTable(data []byte, name string) []byte {
	if len(data) < 12 {
		return nil
	}
	count := int(binary.BigEndian.Uint16(data[4:6]))
	directory := data[12:]
	for i := 0; i < count && len(directory) >= 16; i++ {
		record := directory[:16]
		directory = directory[16:]
		if string(record[:4]) == name {
			start := uint64(binary.BigEndian.Uint32(record[8:12]))
			end := start + uint64(binary.BigEndian.Uint32(record[12:16]))
			if end <= uint64(len(data)) {
				return data[start:end]
			}
			break
		}
	}
	return nil
}

// LineMetrics holds glyph advance and baseline distances in script coordinates.
type LineMetrics struct {
	Width, Ascent, Descent float64
}

// MeasureLines measures the logical lines of an event. resolve supplies a
// face for the active typography. Soft breaks are measured as spaces.
// Measurement uses glyph advances and pair kerning, without text shaping.
func (d *Document) MeasureLines(event Event, resolve func(Typography) (*Font, error)) ([]LineMetrics, error) {
	return d.measureLines(event, resolve, nil)
}

type runAdvance struct {
	start, end, coreStart, coreEnd float64
	hasCore                        bool
	run                            StyledRun
	ascent                         float64
}

func (d *Document) measureLines(event Event, resolve func(Typography) (*Font, error), emitRun func(int, runAdvance)) ([]LineMetrics, error) {
	if resolve == nil {
		return nil, errors.New("a font resolver is required")
	}
	lines := []LineMetrics{{}}
	var buffer sfnt.Buffer
	var face *Font
	var previousStyle Typography
	var previousGlyph sfnt.GlyphIndex
	var ppem fixed.Int26_6
	var ascent float64
	hasGlyph := false

	for index, run := range d.StyledRuns(event) {
		text := run.Part.Raw
		switch run.Part.Kind {
		case PartHardBreak:
			lines = append(lines, LineMetrics{})
			hasGlyph = false
			continue
		case PartSoftBreak:
			text = " "
		case PartHardSpace:
			text = "\u00a0"
		}
		if run.Drawing {
			if emitRun != nil {
				width := lines[run.LineIndex].Width
				emitRun(index, runAdvance{start: width, end: width, run: run})
			}
			continue
		}

		style := run.Typography
		line := &lines[run.LineIndex]
		position := runAdvance{start: line.Width}
		scaleX, scaleY := style.ScaleX/100, style.ScaleY/100
		if !hasGlyph || style != previousStyle {
			var err error
			face, err = resolve(style)
			if err != nil {
				return nil, fmt.Errorf("line %d, font %q: %w", run.LineIndex+1, style.Font, err)
			}
			if face == nil || face.face == nil {
				return nil, fmt.Errorf("line %d: font %q is unavailable", run.LineIndex+1, style.Font)
			}
			height := math.Round(style.Size * 64)
			ratio := height / (face.ascent + face.descent)
			emSize := math.Round(ratio * face.em)
			if emSize <= 0 || emSize > math.MaxInt32 || math.IsNaN(emSize) {
				return nil, fmt.Errorf("line %d: invalid font size: %g", run.LineIndex+1, style.Size)
			}
			ppem = fixed.Int26_6(emSize)
			ascent = math.Round(face.ascent*ratio) / 64 * scaleY
			descent := math.Round(face.descent*ratio) / 64 * scaleY
			line.Ascent = max(line.Ascent, ascent)
			line.Descent = max(line.Descent, descent)
		}

		for _, r := range text {
			glyph, err := face.face.GlyphIndex(&buffer, r)
			if err != nil {
				return nil, fmt.Errorf("font %q, character %U: %w", style.Font, r, err)
			}
			advance, err := face.face.GlyphAdvance(&buffer, glyph, ppem, font.HintingNone)
			if err != nil {
				return nil, fmt.Errorf("font %q, glyph %d: %w", style.Font, glyph, err)
			}
			if hasGlyph {
				line.Width += previousStyle.Spacing * previousStyle.ScaleX / 100
				if style == previousStyle {
					kern, err := face.face.Kern(&buffer, previousGlyph, glyph, ppem, font.HintingNone)
					if err != nil && !errors.Is(err, sfnt.ErrNotFound) {
						return nil, fmt.Errorf("font %q: %w", style.Font, err)
					}
					line.Width += float64(kern) / 64 * scaleX
				}
			}
			glyphStart := line.Width
			line.Width += float64(advance) / 64 * scaleX
			if emitRun != nil && !unicode.IsSpace(r) {
				if !position.hasCore {
					position.coreStart = glyphStart
					position.hasCore = true
				}
				position.coreEnd = line.Width
			}
			previousStyle, previousGlyph, hasGlyph = style, glyph, true
		}
		if emitRun != nil {
			position.end = line.Width
			position.run = run
			position.ascent = ascent
			emitRun(index, position)
		}
	}
	return lines, nil
}
