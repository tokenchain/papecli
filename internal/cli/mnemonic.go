package cli

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/morpheum-labs/standards/clitool"
	"github.com/spf13/cobra"
)

func mnemonicCmd() *cobra.Command {
	mnemonic := &cobra.Command{Use: "mnemonic", Short: "BIP-39 mnemonic generate, validate, info, count"}
	mnemonic.AddCommand(mnemonicGenerateCmd())
	mnemonic.AddCommand(mnemonicValidateCmd())
	mnemonic.AddCommand(mnemonicInfoCmd())
	mnemonic.AddCommand(mnemonicCountCmd())
	return mnemonic
}

func mnemonicGenerateCmd() *cobra.Command {
	var words int
	var random bool
	var passphrase, outPath string
	cmd := &cobra.Command{
		Use:   "generate",
		Short: "Generate a BIP-39 mnemonic (12/15/18/21/24 words)",
		RunE: func(c *cobra.Command, args []string) error {
			var mnemonic string
			var err error
			if passphrase != "" {
				var length clitool.MnemonicLength
				if random {
					_, length, err = clitool.GenerateRandomMnemonic()
					if err != nil {
						return err
					}
				} else {
					if words == 0 {
						words = 12
					}
					length = clitool.MnemonicLength(words)
				}
				mnemonic, _, err = clitool.GenerateMnemonicWithPassphrase(length, passphrase)
			} else if random {
				mnemonic, _, err = clitool.GenerateRandomMnemonic()
			} else {
				if words == 0 {
					words = 12
				}
				mnemonic, err = clitool.GenerateMnemonicFromLength(words)
			}
			if err != nil {
				return err
			}
			if outPath != "" {
				if err := os.WriteFile(outPath, []byte(mnemonic+"\n"), 0600); err != nil {
					return fmt.Errorf("write %s: %w", outPath, err)
				}
			} else {
				fmt.Fprintln(os.Stdout, mnemonic)
			}
			return nil
		},
	}
	cmd.Flags().IntVar(&words, "words", 12, "Word count: 12, 15, 18, 21, or 24 (default 12; use 12 or 24 for typical wallets)")
	cmd.Flags().BoolVar(&random, "random-length", false, "Use a random valid length instead of --words")
	cmd.Flags().StringVar(&passphrase, "passphrase", "", "BIP-39 passphrase (optional); seed is derived but not printed")
	cmd.Flags().StringVar(&outPath, "out", "", "Write mnemonic to file (one phrase, mnemonic-only content)")
	return cmd
}

func mnemonicValidateCmd() *cobra.Command {
	var mnemonicStr, mnemonicFile string
	cmd := &cobra.Command{
		Use:   "validate",
		Short: "Validate a BIP-39 mnemonic from string or file",
		RunE: func(c *cobra.Command, args []string) error {
			m, err := clitool.LoadMnemonic(mnemonicFile, mnemonicStr)
			if err != nil {
				return err
			}
			m = strings.TrimSpace(m)
			if err := clitool.ValidateMnemonic(m); err != nil {
				fmt.Fprintln(os.Stderr, "invalid:", err)
				os.Exit(1)
			}
			fmt.Fprintln(os.Stdout, "valid")
			return nil
		},
	}
	cmd.Flags().StringVar(&mnemonicStr, "mnemonic", "", "Mnemonic phrase (prefer --file to avoid history)")
	cmd.Flags().StringVar(&mnemonicFile, "file", "", "Path to file containing mnemonic")
	return cmd
}

func mnemonicInfoCmd() *cobra.Command {
	var mnemonicStr, mnemonicFile string
	cmd := &cobra.Command{
		Use:   "info",
		Short: "Show word count and entropy bits for a mnemonic",
		RunE: func(c *cobra.Command, args []string) error {
			m, err := clitool.LoadMnemonic(mnemonicFile, mnemonicStr)
			if err != nil {
				return err
			}
			m = strings.TrimSpace(m)
			wordCount, entropyBits, isValid, err := clitool.GetMnemonicInfo(m)
			if err != nil || !isValid {
				fmt.Fprintln(os.Stderr, "invalid mnemonic:", err)
				os.Exit(1)
			}
			fmt.Fprintf(os.Stdout, "words=%d entropy_bits=%d\n", wordCount, entropyBits)
			return nil
		},
	}
	cmd.Flags().StringVar(&mnemonicStr, "mnemonic", "", "Mnemonic phrase")
	cmd.Flags().StringVar(&mnemonicFile, "file", "", "Path to file containing mnemonic")
	return cmd
}

// mnemonicCountCmd reports how many valid mnemonics are in a file (one phrase per line; blank lines skipped). Design: 13-design-supporting-params §0, §1.
func mnemonicCountCmd() *cobra.Command {
	var filePath string
	var showInvalid bool
	cmd := &cobra.Command{
		Use:   "count",
		Short: "Count valid mnemonics in a file (one phrase per line; file contains only mnemonic lines)",
		RunE: func(c *cobra.Command, args []string) error {
			if filePath == "" {
				return fmt.Errorf("--file required")
			}
			f, err := os.Open(filePath)
			if err != nil {
				return err
			}
			defer f.Close()
			var valid, invalid int

			var bar interface {
				Add(int) error
				Finish() error
			}
			if st, err := f.Stat(); err == nil {
				if pb := newProgressBarBytes(st.Size(), "counting"); pb != nil {
					bar = pb
					defer pb.Finish()
				}
			}

			scanner := bufio.NewScanner(f)
			var scanned uint32
			for scanner.Scan() {
				scanned++
				line := strings.TrimSpace(scanner.Text())
				if bar == nil && scanned > progressMinIterations {
					if pb := newProgressSpinner("counting"); pb != nil {
						bar = pb
						defer pb.Finish()
					}
				}
				if bar != nil {
					// Best-effort progress update; don't change command behavior on display errors.
					_ = bar.Add(len(scanner.Bytes()) + 1)
				}
				if line == "" {
					continue
				}
				if err := clitool.ValidateMnemonic(line); err != nil {
					invalid++
					if showInvalid {
						fmt.Fprintf(os.Stderr, "invalid line: %s\n", err)
					}
					continue
				}
				valid++
			}
			if err := scanner.Err(); err != nil {
				return err
			}
			fmt.Fprintf(os.Stdout, "count=%d\n", valid)
			if showInvalid {
				fmt.Fprintf(os.Stdout, "invalid=%d\n", invalid)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&filePath, "file", "", "Path to file containing one mnemonic per line (mnemonic-only content)")
	cmd.Flags().BoolVar(&showInvalid, "show-invalid", false, "Report number of invalid lines")
	return cmd
}
