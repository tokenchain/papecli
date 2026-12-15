package mcpserver

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"strings"
)

// Runner executes the papercli binary with explicit argument vectors (no shell).
type Runner struct {
	Bin string
	Dir string
}

// NewRunner creates a Runner. Empty bin defaults to the current executable,
// and empty dir defaults to the PAPERCLI_MCP_CWD environment variable (or the
// inherited process directory when unset).
func NewRunner(bin, dir string) *Runner {
	bin = strings.TrimSpace(bin)
	if bin == "" {
		if p, err := os.Executable(); err == nil {
			bin = p
		}
	}
	dir = strings.TrimSpace(dir)
	if dir == "" {
		dir = strings.TrimSpace(os.Getenv("PAPERCLI_MCP_CWD"))
	}
	return &Runner{Bin: bin, Dir: dir}
}

// Run executes papercli with args and returns stdout, stderr and any error.
func (r *Runner) Run(ctx context.Context, args []string) (stdout, stderr string, err error) {
	if r == nil || r.Bin == "" {
		return "", "", errors.New("papercli binary path is empty")
	}
	cmd := exec.CommandContext(ctx, r.Bin, args...)
	if r.Dir != "" {
		cmd.Dir = r.Dir
	}
	cmd.Env = append(os.Environ(), "PAPERCLI_MCP=1")

	var outBuf, errBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf
	err = cmd.Run()
	return outBuf.String(), errBuf.String(), err
}
