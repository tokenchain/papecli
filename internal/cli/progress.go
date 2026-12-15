package cli

import (
	"os"

	"github.com/schollz/progressbar/v3"
	"golang.org/x/term"
)

const (
	progressMinFileBytes  int64  = 2 * 1024 * 1024
	progressMinIterations uint32 = 5000
)

func newProgressBarIterations(total uint32, desc string) *progressbar.ProgressBar {
	if total <= progressMinIterations {
		return nil
	}
	if !term.IsTerminal(int(os.Stderr.Fd())) {
		return nil
	}
	return progressbar.NewOptions64(
		int64(total),
		progressbar.OptionSetWriter(os.Stderr),
		progressbar.OptionSetDescription(desc),
	)
}

func newProgressBarBytes(totalBytes int64, desc string) *progressbar.ProgressBar {
	if totalBytes <= progressMinFileBytes {
		return nil
	}
	if !term.IsTerminal(int(os.Stderr.Fd())) {
		return nil
	}
	return progressbar.NewOptions64(
		totalBytes,
		progressbar.OptionSetWriter(os.Stderr),
		progressbar.OptionSetDescription(desc),
		progressbar.OptionShowBytes(true),
	)
}

func newProgressSpinner(desc string) *progressbar.ProgressBar {
	if !term.IsTerminal(int(os.Stderr.Fd())) {
		return nil
	}
	// A bar with -1 length becomes a spinner.
	return progressbar.NewOptions(
		-1,
		progressbar.OptionSetWriter(os.Stderr),
		progressbar.OptionSetDescription(desc),
	)
}
