package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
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

// errInterrupted is returned when Ctrl-C is pressed at a hidden prompt.
var errInterrupted = errors.New("interrupted")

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

// readSecret reads a line without echoing it to the terminal. It doesn't use
// term.ReadPassword, which loops forever on Ctrl-D on Unix.
func readSecret() (string, error) {
	fd := int(os.Stdin.Fd())
	state, err := term.MakeRaw(fd)
	if err != nil {
		return "", err
	}
	defer fmt.Println()
	defer term.Restore(fd, state)
	var line []byte
	for {
		c, err := stdin.ReadByte()
		if err != nil {
			return "", err
		}
		switch c {
		case '\r', '\n':
			return strings.TrimSpace(string(line)), nil
		case 3: // Ctrl-C
			return "", errInterrupted
		case 4: // Ctrl-D
			if len(line) == 0 {
				return "", io.EOF
			}
		case 8, 127: // Backspace
			if len(line) > 0 {
				line = line[:len(line)-1]
			}
		default:
			line = append(line, c)
		}
	}
}

// promptString asks for a value until it is valid. A secret value isn't
// shown as it's typed.
func promptString(label string, validate func(string) error, secret bool) (string, error) {
	read := readLine
	if secret {
		label += " (input hidden)"
		read = readSecret
	}
	for {
		fmt.Printf("%s: ", label)
		val, err := read()
		if errors.Is(err, io.EOF) {
			if !secret {
				fmt.Println()
			}
			return "", errors.New("no input provided")
		}
		if err != nil {
			return "", err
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
		return val, nil
	}
}

// promptOptional asks for a value that can be left empty.
func promptOptional(label string) (string, error) {
	fmt.Printf("%s (press Enter to skip): ", label)
	val, err := readLine()
	if errors.Is(err, io.EOF) {
		fmt.Println()
		return "", errors.New("no input provided")
	}
	return val, err
}

func promptBool(label string, def bool) (bool, error) {
	choices := "[y/n, default: n]"
	if def {
		choices = "[y/n, default: y]"
	}
	for {
		fmt.Printf("%s %s: ", label, choices)
		val, err := readLine()
		if errors.Is(err, io.EOF) {
			fmt.Println()
			return false, errors.New("no input provided")
		}
		if err != nil {
			return false, err
		}
		switch strings.ToLower(val) {
		case "":
			return def, nil
		case "y", "yes":
			return true, nil
		case "n", "no":
			return false, nil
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
	return "****" + s[len(s)-4:]
}
