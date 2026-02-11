// CLI to convert strings to colors. Pass strings as arguments, or run with no args for interactive mode.
package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/strings-to-colors"
)

func main() {
	cfg := stringtocolor.DefaultConfig()
	cfg.BackgroundHex = "#ffffff"
	cfg.MinContrastRatio = 4.5
	cfg.LightnessRange = [2]float64{35, 75}

	if len(os.Args) > 1 {
		// Arguments: convert each and print
		for _, s := range os.Args[1:] {
			printResult(s, cfg)
		}
		return
	}

	// No arguments: interactive mode
	fmt.Println("String to color (enter a string, or Ctrl+Z then Enter / Ctrl+D to exit)")
	fmt.Println()
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("> ")
		if !scanner.Scan() {
			break
		}
		s := strings.TrimSpace(scanner.Text())
		if s == "" {
			continue
		}
		printResult(s, cfg)
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "error reading input: %v\n", err)
		os.Exit(1)
	}
}

func printResult(s string, cfg stringtocolor.ColorConfig) {
	r, err := stringtocolor.StringToColor(s, cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return
	}
	fmt.Printf("%s  ->  %s  (R:%.3f G:%.3f B:%.3f)\n", r.String, r.Hex, r.R, r.G, r.B)
}
