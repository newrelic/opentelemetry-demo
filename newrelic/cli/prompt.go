package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"golang.org/x/term"
)

const (
	colorReset  = "\033[0m"
	colorCyan   = "\033[36m"
	colorGreen  = "\033[32m"
	colorRed    = "\033[31m"
	colorYellow = "\033[33m"
	colorBold   = "\033[1m"
	colorDim    = "\033[2m"
)

// A single reader for the whole run: separate bufio.Readers on os.Stdin would
// each buffer input the others never see.
var stdin = bufio.NewReader(os.Stdin)

func isInteractive() bool {
	return term.IsTerminal(int(os.Stdin.Fd()))
}

func readLine() (string, error) {
	line, err := stdin.ReadString('\n')
	if err != nil && line == "" {
		return "", err
	}
	return strings.TrimSpace(line), nil
}

func promptString(label string, validate func(string) error, allowEmpty bool) string {
	if allowEmpty {
		label += " (press Enter to skip)"
	}
	for {
		fmt.Printf("%s: ", label)
		val, err := readLine()
		if err != nil {
			fmt.Println()
			os.Exit(1)
		}
		if val == "" && allowEmpty {
			return ""
		}
		if val == "" {
			continue
		}
		if validate != nil {
			if err := validate(val); err != nil {
				fmt.Printf("Invalid value: %v\n", err)
				continue
			}
		}
		return val
	}
}

func promptBool(label string, def bool) bool {
	choices := "[y/n, default: n]"
	if def {
		choices = "[y/n, default: y]"
	}
	for {
		fmt.Printf("%s %s: ", label, choices)
		val, err := readLine()
		if err != nil {
			fmt.Println()
			os.Exit(1)
		}
		switch strings.ToLower(val) {
		case "":
			return def
		case "y", "yes":
			return true
		case "n", "no":
			return false
		}
	}
}

func promptChoice(label string, options []string) (int, bool) {
	for {
		fmt.Printf("\n%s%s%s\n", colorCyan+colorBold, label, colorReset)
		for i, o := range options {
			fmt.Printf("  %d. %s\n", i+1, o)
		}
		fmt.Printf("  %d. %s\n", len(options)+1, "Back / Exit")
		fmt.Printf("Selection (1-%d): ", len(options)+1)
		val, err := readLine()
		if err != nil {
			return 0, false
		}
		var n int
		if _, err := fmt.Sscanf(val, "%d", &n); err != nil || n < 1 || n > len(options)+1 {
			continue
		}
		if n == len(options)+1 {
			return 0, false
		}
		return n - 1, true
	}
}

func step(format string, a ...any) {
	fmt.Printf("\n%s>>> %s%s\n", colorGreen+colorBold, fmt.Sprintf(format, a...), colorReset)
}

func maskValue(s string) string {
	if s == "" {
		return colorDim + "not set" + colorReset
	}
	if len(s) <= 8 {
		return "****"
	}
	return s[:6] + "…"
}
