package main

import (
	"fmt"
	"os"

	"github.com/klsruan/go-zass"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "Usage: go run ./examples/textparts file.ass")
		os.Exit(2)
	}
	if err := printFirstDialogue(os.Args[1]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func printFirstDialogue(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	doc, err := zass.Parse(file)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	labels := [...]string{
		zass.PartText:      "Texto",
		zass.PartOverride:  "Bloco de tags",
		zass.PartHardBreak: "Quebra forçada",
		zass.PartSoftBreak: "Quebra suave",
		zass.PartHardSpace: "Espaço inseparável",
	}
	for _, event := range doc.Events() {
		if event.Comment {
			continue
		}
		fmt.Printf("Primeiro diálogo (%s)\n", event.Style)
		if style, ok := doc.FindStyle(event.Style); ok {
			base := style.Typography()
			fmt.Printf("Estilo-base: %s, tamanho %g, escala %g%% × %g%%, espaçamento %g\n",
				base.Font, base.Size, base.ScaleX, base.ScaleY, base.Spacing)
		}
		for _, part := range event.TextParts() {
			fmt.Printf("  %-16s %s\n", labels[part.Kind], part.Raw)
			for _, tag := range part.Tags() {
				fmt.Printf("    %s %q\n", tag.Name, tag.Args)
			}
		}
		fmt.Println("Linhas lógicas (texto e escapes)")
		for i, line := range event.LogicalLines() {
			fmt.Printf("  %d. ", i+1)
			for _, part := range line.Parts {
				if part.Kind != zass.PartOverride {
					fmt.Print(part.Raw)
				}
			}
			fmt.Println()
		}
		syllables := event.KaraokeSyllables()
		if len(syllables) > 0 {
			fmt.Println("Sílabas de karaokê")
			for _, syllable := range syllables {
				fmt.Printf("  %4d–%4d ms  %s\n", syllable.Start.Milliseconds(), syllable.End.Milliseconds(), syllable.Text)
			}
		}
		fragments := event.KaraokeFragments()
		if len(fragments) > 0 {
			fmt.Println("Trechos de karaokê por linha")
			for _, fragment := range fragments {
				fmt.Printf("  Linha %d, sílaba %d  %s\n", fragment.LineIndex+1, fragment.SyllableIndex+1, fragment.Text)
			}
		}
		fmt.Println("Tipografia por trecho")
		for _, run := range doc.StyledRuns(event) {
			if run.Part.Kind == zass.PartText {
				font := run.Typography
				fmt.Printf("  Linha %d, %q: %s %g (negrito: %t)\n",
					run.LineIndex+1, run.Part.Raw, font.Font, font.Size, font.Bold)
			}
		}
		return nil
	}
	return fmt.Errorf("%s: no dialogue found", path)
}
