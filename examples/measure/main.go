package main

import (
	"fmt"
	"os"

	"github.com/klsruan/go-zass"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "Usage: go run ./examples/measure file.ass font.ttf")
		os.Exit(2)
	}
	if err := measure(os.Args[1], os.Args[2]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func measure(subtitlePath, fontPath string) error {
	data, err := os.ReadFile(fontPath)
	if err != nil {
		return err
	}
	face, err := zass.ParseFont(data)
	if err != nil {
		return fmt.Errorf("%s: %w", fontPath, err)
	}
	file, err := os.Open(subtitlePath)
	if err != nil {
		return err
	}
	defer file.Close()
	doc, err := zass.Parse(file)
	if err != nil {
		return err
	}
	for _, event := range doc.Events() {
		if event.Comment {
			continue
		}
		layout, fragments, err := doc.LayoutKaraoke(event, func(zass.Typography) (*zass.Font, error) {
			return face, nil
		})
		if err != nil {
			return err
		}
		fmt.Printf("Primeiro diálogo (%s), medido com %s em todos os trechos\n", event.Style, fontPath)
		fmt.Printf("Âncora (%.2f, %.2f), alinhamento %d\n", layout.Anchor.X, layout.Anchor.Y, layout.Alignment)
		fmt.Printf("Bloco (%.2f, %.2f), largura %.2f, altura %.2f\n",
			layout.Bounds.X, layout.Bounds.Y, layout.Bounds.Width, layout.Bounds.Height)
		for i, line := range layout.Lines {
			fmt.Printf("Linha %d — origem (%.2f, %.2f), largura %.2f, base Y %.2f\n",
				i+1, line.Bounds.X, line.Bounds.Y, line.Bounds.Width, line.Baseline)
		}
		for _, fragment := range fragments {
			fmt.Printf("Linha %d, sílaba %d, %q — X %.2f, largura %.2f, texto X %.2f, largura do texto %.2f, base Y %.2f, %d–%d ms\n",
				fragment.LineIndex+1, fragment.SyllableIndex+1, fragment.Text,
				fragment.X, fragment.Width, fragment.CoreX, fragment.CoreWidth,
				fragment.Baseline, fragment.Start.Milliseconds(), fragment.End.Milliseconds())
		}
		return nil
	}
	return fmt.Errorf("%s: no dialogue found", subtitlePath)
}
