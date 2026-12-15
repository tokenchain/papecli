package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/morpheum-labs/purewalletcli/internal"
	"github.com/spf13/cobra"
)

func scrapeCmd() *cobra.Command {
	var (
		outBase   string
		name      string
		index     uint32
		maxBytes  int64
		timestamp string
		enableOCR bool
	)

	cmd := &cobra.Command{
		Use:   "scrape <text-file-or-dir...>",
		Short: "Fuzz-scan text files for mnemonics/private keys; write pk/mnemonic/address outputs",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			var workDir string
			cfg, _, cfgErr := internal.LoadConfigFromResolvedPath()
			if cfgErr == nil && cfg != nil {
				workDir = strings.TrimSpace(cfg.WorkDir)
			}

			base := strings.TrimSpace(outBase)
			if base == "" {
				base = workDir
			}
			if base == "" {
				base = "."
			}

			runName := strings.TrimSpace(name)
			if runName == "" {
				runName = defaultScrapeName(args)
			}
			runName = sanitizeName(runName)
			if runName == "" {
				runName = "work"
			}

			ts := strings.TrimSpace(timestamp)
			if ts == "" {
				ts = time.Now().Format("20060102_150405")
			}

			outDir := filepath.Join(base, fmt.Sprintf("scrape_%s_%s", runName, ts))

			var ocrCfg *internal.OCRConfig
			if enableOCR && cfgErr == nil && cfg != nil {
				ocrCfg = &cfg.OCR
			}

			res, err := internal.ScrapeFiles(args, internal.ScrapeOptions{
				DeriveIndex:  index,
				MaxFileBytes: maxBytes,
				EnableOCR:    enableOCR,
				OCRConfig:    ocrCfg,
			})
			if err != nil {
				return err
			}
			pkPath, mnPath, walletPath, err := internal.WriteScrapeResult(outDir, res)
			if err != nil {
				return err
			}

			fmt.Fprintf(os.Stdout, "written_dir=%s\n", outDir)
			fmt.Fprintf(os.Stdout, "pk=%s\n", pkPath)
			fmt.Fprintf(os.Stdout, "mnemonic=%s\n", mnPath)
			fmt.Fprintf(os.Stdout, "wallet=%s\n", walletPath)
			fmt.Fprintf(os.Stdout, "counts keys=%d mnemonics=%d addresses=%d\n", len(res.Keys), len(res.Mnemonics), len(res.Addresses))
			return nil
		},
	}

	cmd.Flags().StringVar(&outBase, "out", "", "Base output directory (default: config.workDir if present, else current directory)")
	cmd.Flags().StringVar(&name, "name", "", "Scrape work name (used in output folder name)")
	cmd.Flags().Uint32Var(&index, "index", 0, "Derivation index for found mnemonics (m/44'/60'/0'/0/index)")
	cmd.Flags().Int64Var(&maxBytes, "max-bytes", 10<<20, "Max bytes to read per file (default: 10MiB)")
	cmd.Flags().StringVar(&timestamp, "timestamp", "", "Timestamp override for output folder name (default: now)")
	cmd.Flags().BoolVar(&enableOCR, "ocr", true, "Enable OCR for .png/.jpg/.jpeg inputs when config.json OCR paths are set")
	return cmd
}

func defaultScrapeName(args []string) string {
	if len(args) == 0 {
		return "work"
	}
	// Prefer a meaningful name from the first arg.
	a := strings.TrimSpace(args[0])
	if a == "" {
		return "work"
	}
	base := filepath.Base(a)
	// If the first arg is ".", keep it generic.
	if base == "." || base == string(filepath.Separator) {
		return "work"
	}
	ext := filepath.Ext(base)
	if ext != "" {
		base = strings.TrimSuffix(base, ext)
	}
	return base
}

var reBadName = regexp.MustCompile(`[^a-zA-Z0-9._-]+`)

func sanitizeName(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	s = reBadName.ReplaceAllString(s, "_")
	s = strings.Trim(s, "._-")
	return s
}
