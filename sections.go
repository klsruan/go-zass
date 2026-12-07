package zass

import (
	"fmt"
	"strings"
)

// Section contains a section name and its body lines, without line endings.
// Lines before the first section are available under an empty name.
type Section struct {
	Name  string
	Lines []string
}

// Sections returns the document sections in file order, including custom sections.
func (d *Document) Sections() []Section {
	var sections []Section
	for _, entry := range d.lines {
		if entry.section != "" {
			sections = append(sections, Section{Name: entry.section})
			continue
		}
		if len(sections) == 0 {
			sections = append(sections, Section{})
		}
		last := &sections[len(sections)-1]
		last.Lines = append(last.Lines, entry.raw)
	}
	return sections
}

// Attachment is an embedded font or graphic.
type Attachment struct {
	Section string
	Name    string
	Encoded string
}

// Attachments returns embedded files in document order.
func (d *Document) Attachments() []Attachment {
	var attachments []Attachment
	for _, section := range d.Sections() {
		kind := "[" + strings.ToLower(section.Name) + "]"
		if kind != "[fonts]" && kind != "[graphics]" {
			continue
		}
		var name string
		var encoded strings.Builder
		flush := func() {
			if name != "" {
				attachments = append(attachments, Attachment{section.Name, name, encoded.String()})
			}
			name = ""
			encoded.Reset()
		}
		for _, line := range section.Lines {
			key, value, found := strings.Cut(line, ":")
			switch {
			case found && isAttachmentHeader(kind, key):
				flush()
				name = strings.TrimSpace(value)
			case strings.TrimSpace(line) == "":
				flush()
			case name != "":
				encoded.WriteString(line)
			}
		}
		flush()
	}
	return attachments
}

func isAttachmentHeader(section, key string) bool {
	key = strings.ToLower(strings.TrimSpace(key))
	return (section == "[fonts]" && key == "fontname") || (section == "[graphics]" && key == "filename")
}

func isAttachmentData(value string) bool {
	for i := 0; i < len(value); i++ {
		if value[i] < 33 || value[i] > 96 {
			return false
		}
	}
	return true
}

// Decode returns the attachment bytes. Data is decoded in memory.
func (a Attachment) Decode() ([]byte, error) {
	if len(a.Encoded)%4 == 1 {
		return nil, fmt.Errorf("attachment %q: invalid encoded length", a.Name)
	}
	data := make([]byte, 0, len(a.Encoded)-((len(a.Encoded)+3)/4))
	var bits uint
	var buffer uint32
	for i := 0; i < len(a.Encoded); i++ {
		c := a.Encoded[i]
		if c < 33 || c > 96 {
			return nil, fmt.Errorf("attachment %q: invalid byte at position %d", a.Name, i+1)
		}
		buffer = buffer<<6 | uint32(c-33)
		bits += 6
		if bits >= 8 {
			bits -= 8
			data = append(data, byte(buffer>>bits))
			buffer &= (1 << bits) - 1
		}
	}
	if buffer != 0 {
		return nil, fmt.Errorf("attachment %q: invalid padding bits", a.Name)
	}
	return data, nil
}
