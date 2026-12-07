package zass

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Point is a position in script coordinates, with Y increasing downwards.
type Point struct{ X, Y float64 }

// Rectangle contains the upper-left position and size of a layout box.
type Rectangle struct{ X, Y, Width, Height float64 }

// LayoutLine contains the bounds and absolute baseline Y of a logical line.
type LayoutLine struct {
	Bounds   Rectangle
	Baseline float64
}

// EventLayout contains the anchor and the advance bounds of all logical lines.
type EventLayout struct {
	Anchor    Point
	Alignment int
	Bounds    Rectangle
	Lines     []LayoutLine
}

// LayoutEvent positions logical lines using style alignment and margins,
// with top-level \an and \pos overrides. Bounds use font advances and
// baseline metrics. Movement and automatic wrapping are outside this layout.
func (d *Document) LayoutEvent(event Event, resolve func(Typography) (*Font, error)) (EventLayout, error) {
	return d.layoutEvent(event, resolve, nil)
}

func (d *Document) layoutEvent(event Event, resolve func(Typography) (*Font, error), emitRun func(int, runAdvance)) (EventLayout, error) {
	style := d.eventStyle(event)
	alignment, styleMargins := stylePlacement(style, strings.EqualFold(d.info.ScriptType, "v4.00"))
	override, anchor, positioned := linePlacement(event)
	if override != 0 {
		alignment = override
	}
	column, row := (alignment-1)%3, (alignment-1)/3
	xFraction, yFraction := float64(column)/2, float64(2-row)/2
	if !positioned {
		if d.info.PlayResX <= 0 || d.info.PlayResY <= 0 {
			return EventLayout{}, fmt.Errorf("margin-based placement requires PlayResX and PlayResY")
		}
		left := inheritedMargin(event.MarginL, styleMargins.left)
		right := inheritedMargin(event.MarginR, styleMargins.right)
		top := inheritedMargin(inheritedMargin(event.MarginT, event.MarginV), styleMargins.top)
		bottom := inheritedMargin(inheritedMargin(event.MarginB, event.MarginV), styleMargins.bottom)
		anchor.X = float64(left)*(1-xFraction) + (float64(d.info.PlayResX)-float64(right))*xFraction
		anchor.Y = float64(top)*(1-yFraction) + (float64(d.info.PlayResY)-float64(bottom))*yFraction
		if row == 1 {
			anchor.Y = float64(d.info.PlayResY) / 2
		}
	}

	metrics, err := d.measureLines(event, resolve, emitRun)
	if err != nil {
		return EventLayout{}, err
	}
	var width, height float64
	for _, line := range metrics {
		width = max(width, line.Width)
		height += line.Ascent + line.Descent
	}
	layout := EventLayout{
		Anchor: anchor, Alignment: alignment,
		Bounds: Rectangle{X: anchor.X - width*xFraction, Y: anchor.Y - height*yFraction, Width: width, Height: height},
		Lines:  make([]LayoutLine, 0, len(metrics)),
	}
	y := layout.Bounds.Y
	for _, line := range metrics {
		height := line.Ascent + line.Descent
		layout.Lines = append(layout.Lines, LayoutLine{
			Bounds:   Rectangle{X: anchor.X - line.Width*xFraction, Y: y, Width: line.Width, Height: height},
			Baseline: y + line.Ascent,
		})
		y += height
	}
	return layout, nil
}

type placementMargins struct{ left, right, top, bottom int }

func stylePlacement(style Style, legacy bool) (int, placementMargins) {
	var margins placementMargins
	var alignment, vertical int
	var hasTop, hasBottom bool
	for _, field := range style.fields {
		n, err := strconv.Atoi(field.Value)
		if err != nil {
			continue
		}
		switch strings.ToLower(field.Name) {
		case "alignment":
			alignment = n
		case "marginl":
			margins.left = n
		case "marginr":
			margins.right = n
		case "marginv":
			vertical = n
		case "margint":
			margins.top, hasTop = n, true
		case "marginb":
			margins.bottom, hasBottom = n, true
		}
	}
	if !hasTop {
		margins.top = vertical
	}
	if !hasBottom {
		margins.bottom = vertical
	}
	if legacy {
		alignment = map[int]int{1: 1, 2: 2, 3: 3, 5: 7, 6: 8, 7: 9, 9: 4, 10: 5, 11: 6}[alignment]
	}
	if alignment < 1 || alignment > 9 {
		alignment = 2
	}
	return alignment, margins
}

func inheritedMargin(value, fallback int) int {
	if value != 0 {
		return value
	}
	return fallback
}

func linePlacement(event Event) (alignment int, anchor Point, positioned bool) {
	for _, part := range event.TextParts() {
		for _, tag := range part.Tags() {
			switch tag.Name {
			case "an":
				if alignment == 0 && len(tag.Args) == 1 {
					if n, err := strconv.Atoi(tag.Args[0]); err == nil && n >= 1 && n <= 9 {
						alignment = n
					}
				}
			case "pos":
				if !positioned && len(tag.Args) == 2 {
					x := typographyNumber(tag.Args[0], math.NaN())
					y := typographyNumber(tag.Args[1], math.NaN())
					if !math.IsNaN(x) && !math.IsNaN(y) {
						anchor, positioned = Point{X: x, Y: y}, true
					}
				}
			}
		}
	}
	return
}
