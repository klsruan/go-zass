package zass

import "strings"

// Tag is a command inside an ASS override block. Args contains the arguments
// as text, and Raw retains the original command including its backslash.
type Tag struct {
	Name string
	Args []string
	Raw  string
}

// Tags returns the top-level commands in an override block in source order.
// Nested commands inside a transform remain in its argument text.
func (p TextPart) Tags() []Tag {
	if p.Kind != PartOverride || !strings.HasPrefix(p.Raw, "{") || !strings.HasSuffix(p.Raw, "}") {
		return nil
	}
	body := p.Raw[1 : len(p.Raw)-1]
	var tags []Tag
	for {
		start := strings.IndexByte(body, '\\')
		if start < 0 {
			return tags
		}
		body = body[start+1:]
		end := tagEnd(body)
		command := body[:end]
		body = body[end:]
		name, value := splitTagName(command)
		if name != "" {
			tags = append(tags, Tag{Name: name, Args: tagArgs(name, value), Raw: "\\" + command})
		}
	}
}

func tagEnd(body string) int {
	depth := 0
	firstSlash := len(body)
	for i := 0; i < len(body); i++ {
		switch body[i] {
		case '(':
			depth++
		case ')':
			if depth > 0 {
				depth--
			}
		case '\\':
			if depth == 0 {
				return i
			}
			firstSlash = min(firstSlash, i)
		}
	}
	if depth != 0 {
		return firstSlash
	}
	return len(body)
}

var assTagNames = strings.Fields(
	"alpha iclip xbord ybord xshad yshad fscx fscy blur bord clip fade move shad " +
		"fax fay frx fry frz fsc fsp org pbo pos fad fn fr fe fs kf ko kt an be " +
		"1a 2a 3a 4a 1c 2c 3c 4c a b c i k K p q r s t u",
)

func splitTagName(command string) (string, string) {
	for _, name := range assTagNames {
		value, ok := strings.CutPrefix(command, name)
		if ok && (value == "" || !asciiLetter(value[0]) || name == "fn" || name == "r") {
			return name, value
		}
	}
	end := 0
	for end < len(command) {
		c := command[end]
		if !asciiLetter(c) && !strings.ContainsRune("+-_~", rune(c)) {
			break
		}
		end++
	}
	return command[:end], command[end:]
}

func asciiLetter(c byte) bool {
	return c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z'
}

func tagArgs(name, value string) []string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	if value[0] != '(' || name == "fn" || name == "r" {
		return []string{value}
	}
	var args []string
	start, depth := 1, 1
	for i := 1; i < len(value); i++ {
		switch value[i] {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				last := strings.TrimSpace(value[start:i])
				if len(args) == 0 && last == "" {
					return nil
				}
				return append(args, last)
			}
		case ',':
			if depth == 1 {
				args = append(args, strings.TrimSpace(value[start:i]))
				start = i + 1
			}
		}
	}
	return nil
}
