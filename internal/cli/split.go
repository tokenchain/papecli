package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/morpheum-labs/purewalletcli/internal"
	"github.com/spf13/cobra"
)

func splitCmd() *cobra.Command {
	var (
		linesPerFile int
		fileFormat   string
		outDir       string

		encrypt          bool
		encryptionKey    string
		encryptionKeyEnv string
		validate12Words  bool
	)

	cmd := &cobra.Command{
		Use:   "split <input-file>",
		Short: "Split a text file into multiple smaller files by line count",
		Args:  cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			inArg := strings.TrimSpace(args[0])
			if inArg == "" {
				return fmt.Errorf("input file required")
			}
			if linesPerFile < 1 {
				return fmt.Errorf("--lines must be at least 1")
			}
			if strings.TrimSpace(fileFormat) == "" {
				return fmt.Errorf("--format required")
			}
			if !strings.Contains(fileFormat, "{COUNT_INDEX}") {
				return fmt.Errorf("--format must contain {COUNT_INDEX}")
			}

			var workDir string
			// Split should work without config; when config exists, prefer its workDir for relative names.
			if cfg, _, err := internal.LoadConfigFromResolvedPath(); err == nil && cfg != nil {
				workDir = strings.TrimSpace(cfg.WorkDir)
			}

			inPath, err := resolveSplitInputPath(inArg, workDir)
			if err != nil {
				return err
			}
			finalOutDir := strings.TrimSpace(outDir)
			if finalOutDir == "" {
				if workDir != "" {
					finalOutDir = workDir
				} else {
					finalOutDir = filepath.Dir(inPath)
				}
			}

			key := strings.TrimSpace(encryptionKey)
			if !c.Flags().Changed("key") {
				if v := strings.TrimSpace(os.Getenv(encryptionKeyEnv)); v != "" {
					key = v
				}
			}
			if encrypt && key == "" {
				return fmt.Errorf("--encrypt requires --key (or --key-env)")
			}

			written, err := internal.SplitFileByLines(inPath, internal.SplitOptions{
				LinesPerFile:    linesPerFile,
				OutDir:          finalOutDir,
				FileFormat:      fileFormat,
				Encrypt:         encrypt,
				EncryptionKey:   key,
				Validate12Words: validate12Words,
			})
			if err != nil {
				return err
			}
			for _, p := range written {
				fmt.Fprintf(os.Stdout, "written=%s\n", p)
			}
			return nil
		},
	}

	cmd.Flags().IntVar(&linesPerFile, "lines", 5000, "Maximum lines per split file")
	cmd.Flags().StringVar(&fileFormat, "format", "split_{COUNT_INDEX}.txt", "Output filename format (must include {COUNT_INDEX})")
	cmd.Flags().StringVar(&outDir, "out-dir", "", "Output directory (default: config workDir if set, else input file dir)")

	cmd.Flags().BoolVar(&encrypt, "encrypt", false, "Encrypt each split file after writing (AES-CFB; overwrites file contents)")
	cmd.Flags().StringVar(&encryptionKey, "key", "", "Encryption key (16/24/32 bytes)")
	cmd.Flags().StringVar(&encryptionKeyEnv, "key-env", "PAPERCLI_SPLIT_KEY", "Env var name for encryption key")
	cmd.Flags().BoolVar(&validate12Words, "validate-12w", false, "After encryption, decrypt and ensure each non-empty line has exactly 12 words")

	return cmd
}

func resolveSplitInputPath(input, workDir string) (string, error) {
	// If user provided an absolute path, use it.
	if filepath.IsAbs(input) {
		if _, err := os.Stat(input); err != nil {
			return "", fmt.Errorf("input file not found: %s: %w", input, err)
		}
		return input, nil
	}
	// Prefer existing path relative to current working directory.
	if _, err := os.Stat(input); err == nil {
		return input, nil
	}
	// If config workDir exists, try workDir/<input>.
	if strings.TrimSpace(workDir) != "" {
		p := filepath.Join(workDir, input)
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
	}
	return "", fmt.Errorf("input file not found: %s", input)
}
