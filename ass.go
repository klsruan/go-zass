// Package zass reads and edits Advanced SubStation Alpha subtitle files.
package zass

import (
	"fmt"
	"io"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Event is a dialogue or comment in the [Events] section.
type Event struct {
	Start, End                                  time.Duration
	Layer                                       int
	Name                                        string
	MarginL, MarginR, MarginV, MarginT, MarginB int
	Marked                                      string
	Style                                       string
	Effect                                      string
	Text                                        string
	Comment                                     bool
}

// Field holds a script property or a style column as text.
type Field struct {
	Name, Value string
}

// ScriptInfo contains commonly used metadata from the [Script Info] section.
// Missing or invalid resolution dimensions are zero.
type ScriptInfo struct {
	Title, ScriptType      string
	PlayResX, PlayResY     int
	LayoutResX, LayoutResY int
	fields                 []Field
}

// Fields returns the script properties in file order, including custom keys.
func (info ScriptInfo) Fields() []Field { return slices.Clone(info.fields) }

// Style identifies a declared ASS style and its font family.
type Style struct {
	Name   string
	Font   string
	fields []Field
}

// Fields returns the style values in the order specified by its Format line.
func (style Style) Fields() []Field { return slices.Clone(style.fields) }

type eventFormat struct {
	count, start, end, style, effect, text int
	columns                                map[string]int
}

type line struct {
	raw, ending string
	event       Event
	fields      []string
	format      eventFormat
	section     string
}

// Document preserves sections and lines alongside the parsed events.
type Document struct {
	lines  []line
	info   ScriptInfo
	styles []Style
}

// Info returns a copy of the document's script metadata.
func (d *Document) Info() ScriptInfo {
	return d.info
}

// Styles returns the declared styles in file order.
func (d *Document) Styles() []Style {
	return slices.Clone(d.styles)
}

const (
	assEvents  = "Layer, Start, End, Style, Name, MarginL, MarginR, MarginV, Effect, Text"
	ass2Events = "Layer, Start, End, Style, Name, MarginL, MarginR, MarginT, MarginB, Effect, Text"
	ssaEvents  = "Marked, Start, End, Style, Name, MarginL, MarginR, MarginV, Effect, Text"
	assStyles  = "Name, Fontname, Fontsize, PrimaryColour, SecondaryColour, OutlineColour, BackColour, Bold, Italic, Underline, StrikeOut, ScaleX, ScaleY, Spacing, Angle, BorderStyle, Outline, Shadow, Alignment, MarginL, MarginR, MarginV, Encoding"
	ass2Styles = "Name, Fontname, Fontsize, PrimaryColour, SecondaryColour, OutlineColour, BackColour, Bold, Italic, Underline, StrikeOut, ScaleX, ScaleY, Spacing, Angle, BorderStyle, Outline, Shadow, Alignment, MarginL, MarginR, MarginT, MarginB, Encoding, RelativeTo"
	ssaStyles  = "Name, Fontname, Fontsize, PrimaryColour, SecondaryColour, TertiaryColour, BackColour, Bold, Italic, BorderStyle, Outline, Shadow, Alignment, MarginL, MarginR, MarginV, AlphaLevel, Encoding"
)

// Parse reads a UTF-8 ASS document.
func Parse(r io.Reader) (*Document, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	doc := &Document{}
	var format eventFormat
	var styleColumns []string
	section := ""
	inAttachment := false
	for i, raw := range strings.SplitAfter(string(data), "\n") {
		if raw == "" {
			continue
		}
		entry := line{raw: strings.TrimRight(raw, "\r\n")}
		entry.ending = raw[len(entry.raw):]
		value := strings.TrimSpace(strings.TrimPrefix(entry.raw, "\ufeff"))
		attachmentSection := section == "[fonts]" || section == "[graphics]"
		if strings.HasPrefix(value, "[") && strings.HasSuffix(value, "]") &&
			!(inAttachment && isAttachmentData(value)) {
			entry.section = value[1 : len(value)-1]
			section = strings.ToLower(value)
			inAttachment = false
			switch section {
			case "[events]":
				defaults := assEvents
				switch strings.ToLower(doc.info.ScriptType) {
				case "v4.00++":
					defaults = ass2Events
				case "v4.00":
					defaults = ssaEvents
				}
				format, _ = parseEventFormat(defaults)
			case "[v4+ styles]":
				styleColumns = strings.Split(assStyles, ",")
			case "[v4++ styles]":
				styleColumns = strings.Split(ass2Styles, ",")
			case "[v4 styles]":
				styleColumns = strings.Split(ssaStyles, ",")
			}
		} else if attachmentSection {
			key, _, found := strings.Cut(value, ":")
			switch {
			case value == "":
				inAttachment = false
			case found && isAttachmentHeader(section, key):
				inAttachment = true
			}
		} else if section == "[script info]" {
			doc.info.readLine(value)
		} else if section == "[v4+ styles]" || section == "[v4++ styles]" || section == "[v4 styles]" {
			key, fields, found := strings.Cut(value, ":")
			if found {
				switch strings.ToLower(strings.TrimSpace(key)) {
				case "format":
					styleColumns = strings.Split(fields, ",")
				case "style":
					if style, ok := parseStyle(fields, styleColumns); ok {
						doc.styles = append(doc.styles, style)
					}
				}
			}
		} else if section == "[events]" {
			if err := parseEventLine(&entry, &format); err != nil {
				return nil, fmt.Errorf("line %d: %w", i+1, err)
			}
		}
		doc.lines = append(doc.lines, entry)
	}
	return doc, nil
}

func parseStyle(value string, columns []string) (Style, bool) {
	fields := strings.Split(value, ",")
	var style Style
	for i, column := range columns {
		if i >= len(fields) {
			break
		}
		column = strings.TrimSpace(column)
		field := strings.TrimSpace(fields[i])
		style.fields = append(style.fields, Field{Name: column, Value: field})
		switch strings.ToLower(column) {
		case "name":
			style.Name = field
		case "fontname":
			style.Font = field
		}
	}
	return style, style.Name != ""
}

func (info *ScriptInfo) readLine(line string) {
	key, value, found := strings.Cut(line, ":")
	if !found || strings.HasPrefix(line, ";") {
		return
	}
	key = strings.TrimSpace(key)
	value = strings.TrimSpace(value)
	info.fields = append(info.fields, Field{Name: key, Value: value})
	switch strings.ToLower(key) {
	case "title":
		info.Title = value
	case "scripttype":
		info.ScriptType = value
	case "playresx":
		info.PlayResX = parseDimension(value)
	case "playresy":
		info.PlayResY = parseDimension(value)
	case "layoutresx":
		info.LayoutResX = parseDimension(value)
	case "layoutresy":
		info.LayoutResY = parseDimension(value)
	}
}

func parseDimension(value string) int {
	dimension, err := strconv.Atoi(value)
	if err != nil || dimension <= 0 {
		return 0
	}
	return dimension
}

func parseEventFormat(value string) (eventFormat, error) {
	names := strings.Split(value, ",")
	columns := make(map[string]int, len(names))
	for i, name := range names {
		key := strings.ToLower(strings.TrimSpace(name))
		if _, exists := columns[key]; exists {
			return eventFormat{}, fmt.Errorf("duplicate event format column: %q", name)
		}
		columns[key] = i
	}
	for _, required := range []string{"start", "end", "style", "effect", "text"} {
		if _, exists := columns[required]; !exists {
			return eventFormat{}, fmt.Errorf("missing event format column: %s", required)
		}
	}
	if columns["text"] != len(names)-1 {
		return eventFormat{}, fmt.Errorf("the Text column must be last")
	}
	return eventFormat{len(names), columns["start"], columns["end"], columns["style"], columns["effect"], columns["text"], columns}, nil
}

func parseEventLine(entry *line, format *eventFormat) error {
	kind, value, _ := strings.Cut(entry.raw, ":")
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case "format":
		parsed, err := parseEventFormat(value)
		if err != nil {
			return err
		}
		*format = parsed
	case "dialogue", "comment":
		fields := strings.SplitN(value, ",", format.count)
		if len(fields) != format.count {
			return fmt.Errorf("event has %d fields, expected %d", len(fields), format.count)
		}
		start, err := parseTime(fields[format.start])
		if err != nil {
			return err
		}
		end, err := parseTime(fields[format.end])
		if err != nil {
			return err
		}
		field := func(name string) string {
			if index, ok := format.columns[name]; ok {
				return strings.TrimSpace(fields[index])
			}
			return ""
		}
		number := func(name string) int {
			n, err := strconv.Atoi(field(name))
			if err != nil {
				return 0
			}
			return n
		}
		entry.event = Event{
			Start: start, End: end,
			Layer: number("layer"), Name: field("name"), Marked: field("marked"),
			MarginL: number("marginl"), MarginR: number("marginr"), MarginV: number("marginv"),
			MarginT: number("margint"), MarginB: number("marginb"),
			Style: strings.TrimSpace(fields[format.style]), Effect: strings.TrimSpace(fields[format.effect]),
			Text: fields[format.text], Comment: strings.EqualFold(strings.TrimSpace(kind), "comment"),
		}
		entry.fields, entry.format = fields, *format
	}
	return nil
}

const centisecond = 10 * time.Millisecond

func parseTime(value string) (time.Duration, error) {
	parts := strings.Split(strings.TrimSpace(value), ":")
	if len(parts) == 3 {
		seconds, fraction, _ := strings.Cut(parts[2], ".")
		h, hErr := strconv.ParseUint(parts[0], 10, 64)
		m, mErr := strconv.ParseUint(parts[1], 10, 64)
		s, sErr := strconv.ParseUint(seconds, 10, 64)
		cs, csErr := strconv.ParseUint(fraction, 10, 64)
		max := uint64(math.MaxInt64 / centisecond)
		if hErr == nil && mErr == nil && sErr == nil && csErr == nil &&
			m < 60 && s < 60 && len(fraction) == 2 && h <= max/360000 {
			total := ((h*60+m)*60+s)*100 + cs
			if total <= max {
				return time.Duration(total) * centisecond, nil
			}
		}
	}
	return 0, fmt.Errorf("invalid ASS timestamp: %q", value)
}

func formatTime(value time.Duration) string {
	cs := value / centisecond
	return fmt.Sprintf("%d:%02d:%02d.%02d", cs/360000, cs/6000%60, cs/100%60, cs%100)
}

// Events returns copies of the document's events in file order.
func (d *Document) Events() []Event {
	var events []Event
	for _, entry := range d.lines {
		if entry.fields != nil {
			events = append(events, entry.event)
		}
	}
	return events
}

// WriteTo writes the document with its original line endings.
func (d *Document) WriteTo(w io.Writer) (int64, error) {
	var total int64
	for _, entry := range d.lines {
		value := entry.raw + entry.ending
		n, err := io.WriteString(w, value)
		total += int64(n)
		if err != nil {
			return total, err
		}
		if n != len(value) {
			return total, io.ErrShortWrite
		}
	}
	return total, nil
}
