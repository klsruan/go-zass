package main

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/klsruan/go-zass"
)

func main() {
	if len(os.Args) != 3 || os.Args[1] != "inspect" {
		fmt.Fprintln(os.Stderr, "Usage: zass inspect file.ass")
		os.Exit(2)
	}
	if err := inspect(os.Args[2]); err != nil {
		fmt.Fprintf(os.Stderr, "zass: %v\n", err)
		os.Exit(1)
	}
}

func inspect(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	doc, err := zass.Parse(file)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}

	var dialogues, comments int
	var end time.Duration
	usage := make(map[string]int)
	for _, event := range doc.Events() {
		if event.Comment {
			comments++
			continue
		}
		dialogues++
		usage[event.Style]++
		end = max(end, event.End)
	}

	last := "—"
	if dialogues > 0 {
		cs := end / (10 * time.Millisecond)
		last = fmt.Sprintf("%d:%02d:%02d.%02d", cs/360000, cs/6000%60, cs/100%60, cs%100)
	}
	info := doc.Info()
	var output strings.Builder
	if info.Title != "" {
		fmt.Fprintf(&output, "Título: %s\n", info.Title)
	}
	if info.PlayResX > 0 && info.PlayResY > 0 {
		fmt.Fprintf(&output, "Resolução: %d × %d\n", info.PlayResX, info.PlayResY)
	}
	fmt.Fprintf(&output, "Diálogos: %d\nComentários: %d\nFim: %s\n", dialogues, comments, last)
	styles := doc.Styles()
	declared := make(map[string]bool, len(styles))
	fmt.Fprintf(&output, "Estilos: %d\n", len(styles))
	for _, style := range styles {
		declared[style.Name] = true
		fmt.Fprintf(&output, "  %s", style.Name)
		if style.Font != "" {
			fmt.Fprintf(&output, " (%s)", style.Font)
		}
		fmt.Fprintf(&output, " — diálogos: %d\n", usage[style.Name])
	}
	var undeclared []string
	for name := range usage {
		if !declared[name] {
			undeclared = append(undeclared, name)
		}
	}
	slices.Sort(undeclared)
	if len(undeclared) > 0 {
		fmt.Fprintln(&output, "Estilos sem declaração:")
		for _, name := range undeclared {
			fmt.Fprintf(&output, "  %q — diálogos: %d\n", name, usage[name])
		}
	}
	_, err = fmt.Print(output.String())
	return err
}
