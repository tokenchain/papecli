package internal

import (
	"fmt"
	"os"
	"strings"

	"golang.org/x/term"
)

// ReadPassword returns password from envVar if set, otherwise prompts on stderr (no echo).
// prompt is shown when reading from terminal.
func ReadPassword(envVar, prompt string) (string, error) {
	if envVar != "" {
		if p := os.Getenv(envVar); p != "" {
			return strings.TrimSpace(p), nil
		}
	}
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return "", fmt.Errorf("password required: set %s or run with TTY for prompt", envVar)
	}
	if prompt == "" {
		prompt = "Password: "
	}
	fmt.Fprint(os.Stderr, prompt)
	b, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return "", err
	}
	return string(b), nil
}
