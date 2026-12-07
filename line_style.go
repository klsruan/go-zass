package zass

import (
	"math"
	"strconv"
)

// StyledRun records the active typography for a text part or ASS escape.
// LineIndex is zero-based. A hard break belongs to the line it terminates.
type StyledRun struct {
	Part       TextPart
	LineIndex  int
	StyleName  string
	Typography Typography
	Drawing    bool
}

// StyledRuns resolves static typography in source order. Events with an
// undeclared style use Default when available. An undeclared named reset
// restores the event's base style.
func (d *Document) StyledRuns(event Event) []StyledRun {
	original := d.eventStyle(event)
	styleName := original.Name
	base := original.Typography()
	current := base
	lineIndex := 0
	drawing := false
	var runs []StyledRun
	for _, part := range event.TextParts() {
		if part.Kind == PartOverride {
			for _, tag := range part.Tags() {
				if tag.Name == "p" && len(tag.Args) == 1 {
					if scale, err := strconv.Atoi(tag.Args[0]); err == nil {
						drawing = scale > 0
					}
					continue
				}
				if tag.Name == "r" {
					style := original
					if len(tag.Args) == 1 {
						if named, ok := d.FindStyle(tag.Args[0]); ok {
							style = named
						}
					}
					styleName, base = style.Name, style.Typography()
					current = base
					continue
				}
				applyTypography(&current, base, tag)
			}
			continue
		}
		runs = append(runs, StyledRun{Part: part, LineIndex: lineIndex, StyleName: styleName, Typography: current, Drawing: drawing})
		if part.Kind == PartHardBreak {
			lineIndex++
		}
	}
	return runs
}

func (d *Document) eventStyle(event Event) Style {
	style, found := d.FindStyle(event.Style)
	if !found {
		style, _ = d.FindStyle("Default")
	}
	return style
}

func applyTypography(current *Typography, base Typography, tag Tag) {
	if len(tag.Args) > 1 {
		return
	}
	var value string
	if len(tag.Args) == 1 {
		value = tag.Args[0]
	}
	switch tag.Name {
	case "fn":
		current.Font = value
		if value == "" {
			current.Font = base.Font
		}
	case "fs":
		size := typographyTagNumber(value, current.Size, base.Size)
		if value != "" && (value[0] == '+' || value[0] == '-') {
			size = current.Size * (1 + typographyNumber(value, 0)/10)
		}
		if size <= 0 || math.IsInf(size, 0) {
			size = base.Size
		}
		current.Size = size
	case "fscx":
		current.ScaleX = max(0, typographyTagNumber(value, current.ScaleX, base.ScaleX))
	case "fscy":
		current.ScaleY = max(0, typographyTagNumber(value, current.ScaleY, base.ScaleY))
	case "fsc":
		current.ScaleX, current.ScaleY = base.ScaleX, base.ScaleY
	case "fsp":
		current.Spacing = typographyTagNumber(value, current.Spacing, base.Spacing)
	case "b":
		n, err := strconv.Atoi(value)
		switch {
		case value == "":
			current.Bold, current.Weight = base.Bold, base.Weight
		case err == nil && (n == 0 || n == 1):
			current.Bold, current.Weight = n == 1, 0
		case err == nil && n >= 100 && n <= 900 && n%100 == 0:
			current.Bold, current.Weight = n >= 700, n
		}
	case "i":
		current.Italic = typographyTagFlag(value, current.Italic, base.Italic)
	case "u":
		current.Underline = typographyTagFlag(value, current.Underline, base.Underline)
	case "s":
		current.StrikeOut = typographyTagFlag(value, current.StrikeOut, base.StrikeOut)
	}
}

func typographyTagNumber(value string, current, base float64) float64 {
	if value == "" {
		return base
	}
	return typographyNumber(value, current)
}

func typographyTagFlag(value string, current, base bool) bool {
	switch value {
	case "":
		return base
	case "0":
		return false
	case "1":
		return true
	default:
		return current
	}
}
