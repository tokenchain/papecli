package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// Version and Commit are set at build time via -ldflags.
var (
	Version = "dev"
	Commit  = ""
)

func versionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Show version and current commit",
		RunE: func(c *cobra.Command, args []string) error {
			if Commit != "" {
				fmt.Fprintf(os.Stdout, "papercli %s (%s)\n", Version, Commit)
			} else {
				fmt.Fprintf(os.Stdout, "papercli %s\n", Version)
			}
			return nil
		},
	}
}
