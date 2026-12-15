package cli

import (
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "papercli",
	Short: "Wallet CLI: mnemonic and key derivation using standards/clitool",
	Long:  "papercli provides BIP-39 mnemonic generation/validation and BIP-32/44 Ethereum derivation. Depends on github.com/morpheum-labs/standards.",
}

// Execute runs the root command.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(mnemonicCmd())
	rootCmd.AddCommand(ocrCmd())
	rootCmd.AddCommand(joinCmd())
	rootCmd.AddCommand(splitCmd())
	rootCmd.AddCommand(scrapeCmd())
	rootCmd.AddCommand(walletCmd())
	rootCmd.AddCommand(arkhamCmd())
	rootCmd.AddCommand(trackCmd())
	rootCmd.AddCommand(stegoCmd())
	rootCmd.AddCommand(versionCmd())
}
