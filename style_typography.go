package zass

import (
	"math"
	"strconv"
	"strings"
)

// FindStyle returns the first declared style with the exact name.
func (d *Document) FindStyle(name string) (Style, bool) {
	for _, style := range d.styles {
		if style.Name == name {
			return style, true
		}
	}
	return Style{}, false
}

// Typography contains the base text settings declared by a style.
// ScaleX and ScaleY are percentages.
type Typography struct {
	// Weight is an explicit numeric font weight, or zero for regular/bold.
	Weight                             int
	Font                               string
	Size, ScaleX, ScaleY, Spacing      float64
	Bold, Italic, Underline, StrikeOut bool
}

// Typography reads the base typography of a style. Missing scale values
// default to 100 percent. Other missing numeric values default to zero.
func (s Style) Typography() Typography {
	result := Typography{Font: s.Font, ScaleX: 100, ScaleY: 100}
	for _, field := range s.fields {
		switch strings.ToLower(field.Name) {
		case "fontsize":
			result.Size = typographyNumber(field.Value, result.Size)
		case "scalex":
			result.ScaleX = typographyNumber(field.Value, result.ScaleX)
		case "scaley":
			result.ScaleY = typographyNumber(field.Value, result.ScaleY)
		case "spacing":
			result.Spacing = typographyNumber(field.Value, result.Spacing)
		case "bold":
			result.Bold = styleFlag(field.Value)
		case "italic":
			result.Italic = styleFlag(field.Value)
		case "underline":
			result.Underline = styleFlag(field.Value)
		case "strikeout":
			result.StrikeOut = styleFlag(field.Value)
		}
	}
	return result
}

func typographyNumber(value string, fallback float64) float64 {
	n, err := strconv.ParseFloat(value, 64)
	if err != nil || math.IsNaN(n) || math.IsInf(n, 0) {
		return fallback
	}
	return n
}

func styleFlag(value string) bool {
	n, err := strconv.Atoi(value)
	return err == nil && n != 0
}
