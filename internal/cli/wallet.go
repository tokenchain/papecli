package cli

import (
	"encoding/hex"
	"fmt"
	"os"
	"strings"

	"github.com/ethereum/go-ethereum/crypto"
	"github.com/morpheum-labs/purewalletcli/internal"
	"github.com/morpheum-labs/purewalletcli/internal/hd"
	"github.com/morpheum-labs/standards/clitool"
	"github.com/spf13/cobra"
)

func walletCmd() *cobra.Command {
	wallet := &cobra.Command{Use: "wallet", Short: "Derive Ethereum key/address from mnemonic or role-based path; mnemonic/ERC/Solana import/export"}
	wallet.AddCommand(walletMnemonicCmd())
	wallet.AddCommand(walletERCCmd())
	wallet.AddCommand(walletSolanaCmd())
	wallet.AddCommand(walletDeriveCmd())
	wallet.AddCommand(walletRoleCmd())
	return wallet
}

func walletMnemonicCmd() *cobra.Command {
	mn := &cobra.Command{Use: "mnemonic", Short: "Mnemonic import/export"}
	mn.AddCommand(walletMnemonicImportCmd())
	mn.AddCommand(walletMnemonicExportCmd())
	return mn
}

func walletMnemonicImportCmd() *cobra.Command {
	var mnemonicStr, mnemonicFile, encryptTo, password, passwordEnv string
	cmd := &cobra.Command{
		Use:   "import",
		Short: "Import mnemonic from string or file; optionally encrypt to file",
		RunE: func(c *cobra.Command, args []string) error {
			m, err := clitool.LoadMnemonic(mnemonicFile, mnemonicStr)
			if err != nil {
				return err
			}
			m = strings.TrimSpace(m)
			if err := clitool.ValidateMnemonic(m); err != nil {
				return fmt.Errorf("invalid mnemonic: %w", err)
			}
			if encryptTo != "" {
				pw, err := resolvePassword(password, passwordEnv, "Password for encryption: ")
				if err != nil {
					return err
				}
				data := &internal.WalletData{Mnemonic: m}
				if err := internal.WriteWalletFile(encryptTo, pw, data); err != nil {
					return err
				}
			}
			fmt.Fprintln(os.Stdout, "Mnemonic imported successfully.")
			return nil
		},
	}
	cmd.Flags().StringVar(&mnemonicStr, "mnemonic", "", "Mnemonic phrase (prefer --file to avoid history)")
	cmd.Flags().StringVar(&mnemonicFile, "file", "", "Path to file containing mnemonic")
	cmd.Flags().StringVar(&encryptTo, "encrypt-to", "", "Write encrypted mnemonic to this path")
	cmd.Flags().StringVar(&password, "password", "", "Password for encryption")
	cmd.Flags().StringVar(&passwordEnv, "password-env", "", "Env var name for password (e.g. WALLET_PASS)")
	return cmd
}

func walletMnemonicExportCmd() *cobra.Command {
	var fromFile, outPath, password, passwordEnv string
	cmd := &cobra.Command{
		Use:   "export",
		Short: "Export mnemonic from encrypted file",
		RunE: func(c *cobra.Command, args []string) error {
			if fromFile == "" {
				return fmt.Errorf("--from-file required")
			}
			pw, err := resolvePassword(password, passwordEnv, "Password to decrypt: ")
			if err != nil {
				return err
			}
			data, err := internal.ReadWalletFile(fromFile, pw)
			if err != nil {
				return err
			}
			if data.Mnemonic == "" {
				return fmt.Errorf("wallet file does not contain a mnemonic")
			}
			out := []byte(strings.TrimSpace(data.Mnemonic) + "\n")
			if outPath != "" {
				return os.WriteFile(outPath, out, 0600)
			}
			_, err = os.Stdout.Write(out)
			return err
		},
	}
	cmd.Flags().StringVar(&fromFile, "from-file", "", "Path to encrypted wallet file")
	cmd.Flags().StringVar(&outPath, "out", "", "Write mnemonic to file (default: stdout)")
	cmd.Flags().StringVar(&password, "password", "", "Password to decrypt")
	cmd.Flags().StringVar(&passwordEnv, "password-env", "", "Env var name for password")
	return cmd
}

func walletERCCmd() *cobra.Command {
	erc := &cobra.Command{Use: "erc", Short: "ERC (Ethereum) key import/export"}
	erc.AddCommand(walletERCImportCmd())
	erc.AddCommand(walletERCExportCmd())
	return erc
}

func walletERCImportCmd() *cobra.Command {
	var mnemonicStr, mnemonicFile, privateKeyHex, encryptTo, password, passwordEnv string
	var index uint32
	cmd := &cobra.Command{
		Use:   "import",
		Short: "Import ERC key from mnemonic or raw private key; optionally save encrypted",
		RunE: func(c *cobra.Command, args []string) error {
			var privKey []byte
			var address string
			if privateKeyHex != "" {
				hexStr := strings.TrimPrefix(strings.TrimSpace(privateKeyHex), "0x")
				decoded, err := hex.DecodeString(hexStr)
				if err != nil || len(decoded) != 32 {
					return fmt.Errorf("invalid ERC private key hex (expected 32 bytes)")
				}
				ecdsaPriv, err := crypto.ToECDSA(decoded)
				if err != nil {
					return err
				}
				address = crypto.PubkeyToAddress(ecdsaPriv.PublicKey).Hex()
				privKey = decoded
			} else {
				m, err := clitool.LoadMnemonic(mnemonicFile, mnemonicStr)
				if err != nil {
					return err
				}
				m = strings.TrimSpace(m)
				if err := clitool.ValidateMnemonic(m); err != nil {
					return fmt.Errorf("invalid mnemonic: %w", err)
				}
				ecdsaPriv, addr, err := clitool.DeriveWalletFromMnemonic(m, index)
				if err != nil {
					return err
				}
				address = addr
				privKey = crypto.FromECDSA(ecdsaPriv)
			}
			if encryptTo != "" {
				pw, err := resolvePassword(password, passwordEnv, "Password for encryption: ")
				if err != nil {
					return err
				}
				data := &internal.WalletData{
					ERCPrivateKeyHex: "0x" + hex.EncodeToString(privKey),
					ERCAddress:       address,
				}
				if err := internal.WriteWalletFile(encryptTo, pw, data); err != nil {
					return err
				}
			}
			fmt.Fprintf(os.Stdout, "address=%s\n", address)
			return nil
		},
	}
	cmd.Flags().StringVar(&mnemonicStr, "mnemonic", "", "Mnemonic phrase")
	cmd.Flags().StringVar(&mnemonicFile, "file", "", "Path to file containing mnemonic")
	cmd.Flags().Uint32Var(&index, "index", 0, "Address index (ignored if --private-key)")
	cmd.Flags().StringVar(&privateKeyHex, "private-key", "", "Raw ERC private key (0x-prefixed 64 hex chars)")
	cmd.Flags().StringVar(&encryptTo, "encrypt-to", "", "Write encrypted key to this path")
	cmd.Flags().StringVar(&password, "password", "", "Password for encryption")
	cmd.Flags().StringVar(&passwordEnv, "password-env", "", "Env var name for password")
	return cmd
}

func walletERCExportCmd() *cobra.Command {
	var fromFile, privateKeyHex, password, passwordEnv string
	var showPrivateKey bool
	cmd := &cobra.Command{
		Use:   "export",
		Short: "Export ERC address (and optional private key) from file or --private-key",
		RunE: func(c *cobra.Command, args []string) error {
			var address, privHex string
			if fromFile != "" {
				pw, err := resolvePassword(password, passwordEnv, "Password to decrypt: ")
				if err != nil {
					return err
				}
				data, err := internal.ReadWalletFile(fromFile, pw)
				if err != nil {
					return err
				}
				address = data.ERCAddress
				privHex = data.ERCPrivateKeyHex
				if privHex == "" {
					return fmt.Errorf("wallet file does not contain an ERC private key")
				}
			} else if privateKeyHex != "" {
				hexStr := strings.TrimPrefix(strings.TrimSpace(privateKeyHex), "0x")
				decoded, err := hex.DecodeString(hexStr)
				if err != nil || len(decoded) != 32 {
					return fmt.Errorf("invalid ERC private key hex")
				}
				ecdsaPriv, err := crypto.ToECDSA(decoded)
				if err != nil {
					return err
				}
				address = crypto.PubkeyToAddress(ecdsaPriv.PublicKey).Hex()
				privHex = "0x" + hex.EncodeToString(decoded)
			} else {
				return fmt.Errorf("use --from-file or --private-key")
			}
			fmt.Fprintf(os.Stdout, "address=%s\n", address)
			if showPrivateKey {
				fmt.Fprintf(os.Stdout, "private_key=%s\n", privHex)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&fromFile, "from-file", "", "Path to encrypted wallet file")
	cmd.Flags().StringVar(&privateKeyHex, "private-key", "", "Export address for this key")
	cmd.Flags().BoolVar(&showPrivateKey, "show-private-key", true, "Output private key hex (use with care)")
	cmd.Flags().StringVar(&password, "password", "", "Password to decrypt")
	cmd.Flags().StringVar(&passwordEnv, "password-env", "", "Env var name for password")
	return cmd
}

func walletSolanaCmd() *cobra.Command {
	sol := &cobra.Command{Use: "solana", Short: "Solana key import/export (raw key only)"}
	sol.AddCommand(walletSolanaImportCmd())
	sol.AddCommand(walletSolanaExportCmd())
	return sol
}

func walletSolanaImportCmd() *cobra.Command {
	var privateKeyRaw, encryptTo, password, passwordEnv string
	cmd := &cobra.Command{
		Use:   "import",
		Short: "Import Solana key from raw private key (base58 or hex); optionally save encrypted",
		RunE: func(c *cobra.Command, args []string) error {
			if privateKeyRaw == "" {
				return fmt.Errorf("--private-key required for Solana import")
			}
			priv, address, err := internal.ParseSolanaPrivateKey(privateKeyRaw)
			if err != nil {
				return err
			}
			if encryptTo != "" {
				pw, err := resolvePassword(password, passwordEnv, "Password for encryption: ")
				if err != nil {
					return err
				}
				data := &internal.WalletData{
					SolanaPrivateKeyBase58: internal.SolanaPrivateKeyToBase58(priv),
					SolanaAddress:          address,
				}
				if err := internal.WriteWalletFile(encryptTo, pw, data); err != nil {
					return err
				}
			}
			fmt.Fprintf(os.Stdout, "address=%s\n", address)
			return nil
		},
	}
	cmd.Flags().StringVar(&privateKeyRaw, "private-key", "", "Solana private key (base58 or 0x-hex)")
	cmd.Flags().StringVar(&encryptTo, "encrypt-to", "", "Write encrypted key to this path")
	cmd.Flags().StringVar(&password, "password", "", "Password for encryption")
	cmd.Flags().StringVar(&passwordEnv, "password-env", "", "Env var name for password")
	return cmd
}

func walletSolanaExportCmd() *cobra.Command {
	var fromFile, privateKeyRaw, password, passwordEnv, format string
	var showPrivateKey bool
	cmd := &cobra.Command{
		Use:   "export",
		Short: "Export Solana address (and optional key) from file or --private-key",
		RunE: func(c *cobra.Command, args []string) error {
			var address, privOut string
			if fromFile != "" {
				pw, err := resolvePassword(password, passwordEnv, "Password to decrypt: ")
				if err != nil {
					return err
				}
				data, err := internal.ReadWalletFile(fromFile, pw)
				if err != nil {
					return err
				}
				address = data.SolanaAddress
				privOut = data.SolanaPrivateKeyBase58
				if privOut == "" {
					return fmt.Errorf("wallet file does not contain a Solana private key")
				}
			} else if privateKeyRaw != "" {
				priv, addr, err := internal.ParseSolanaPrivateKey(privateKeyRaw)
				if err != nil {
					return err
				}
				address = addr
				if format == "hex" {
					privOut = hex.EncodeToString(priv)
				} else {
					privOut = internal.SolanaPrivateKeyToBase58(priv)
				}
			} else {
				return fmt.Errorf("use --from-file or --private-key")
			}
			fmt.Fprintf(os.Stdout, "address=%s\n", address)
			if showPrivateKey {
				fmt.Fprintf(os.Stdout, "private_key=%s\n", privOut)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&fromFile, "from-file", "", "Path to encrypted wallet file")
	cmd.Flags().StringVar(&privateKeyRaw, "private-key", "", "Solana private key to export address")
	cmd.Flags().BoolVar(&showPrivateKey, "show-private-key", true, "Output private key (use with care)")
	cmd.Flags().StringVar(&format, "format", "base58", "Key format: base58 or hex")
	cmd.Flags().StringVar(&password, "password", "", "Password to decrypt")
	cmd.Flags().StringVar(&passwordEnv, "password-env", "", "Env var name for password")
	return cmd
}

// resolvePassword returns password from flag, then env var, then prompts. prompt used only when prompting.
func resolvePassword(password, passwordEnv, prompt string) (string, error) {
	if password != "" {
		return strings.TrimSpace(password), nil
	}
	if passwordEnv != "" {
		if p := os.Getenv(passwordEnv); p != "" {
			return strings.TrimSpace(p), nil
		}
	}
	return internal.ReadPassword(passwordEnv, prompt)
}

// walletDeriveCmd derives standard path m/44'/60'/0'/0/{index} (ERC) or m/44'/501'/{index}'/0' (Solana).
func walletDeriveCmd() *cobra.Command {
	var mnemonicStr, mnemonicFile, chain string
	var index uint32
	var showPrivateKey bool
	cmd := &cobra.Command{
		Use:   "derive",
		Short: "Derive address (and optional private key) from mnemonic at index",
		RunE: func(c *cobra.Command, args []string) error {
			chain = strings.ToLower(strings.TrimSpace(chain))
			if chain != "erc" && chain != "solana" && chain != "tron" {
				return fmt.Errorf("--chain must be erc, solana, or tron, got %q", chain)
			}
			m, err := clitool.LoadMnemonic(mnemonicFile, mnemonicStr)
			if err != nil {
				return err
			}
			m = strings.TrimSpace(m)
			if err := clitool.ValidateMnemonic(m); err != nil {
				return fmt.Errorf("invalid mnemonic: %w", err)
			}
			if chain == "solana" {
				privB58, address, err := hd.DeriveSolanaFromMnemonic(m, index)
				if err != nil {
					return err
				}
				fmt.Fprintf(os.Stdout, "address=%s\n", address)
				if showPrivateKey {
					fmt.Fprintf(os.Stdout, "private_key=%s\n", privB58)
				}
				return nil
			}
			if chain == "tron" {
				privHex, address, err := hd.DeriveTronFromMnemonic(m, index)
				if err != nil {
					return err
				}
				fmt.Fprintf(os.Stdout, "address=%s\n", address)
				if showPrivateKey {
					fmt.Fprintf(os.Stdout, "private_key=%s\n", privHex)
				}
				return nil
			}
			privKey, address, err := clitool.DeriveWalletFromMnemonic(m, index)
			if err != nil {
				return err
			}
			fmt.Fprintf(os.Stdout, "address=%s\n", address)
			if showPrivateKey {
				hexKey := hex.EncodeToString(crypto.FromECDSA(privKey))
				fmt.Fprintf(os.Stdout, "private_key=0x%s\n", hexKey)
			}
			return nil
		},
	}
	cmd.AddCommand(walletDeriveListCmd())
	cmd.Flags().StringVar(&mnemonicStr, "mnemonic", "", "Mnemonic phrase")
	cmd.Flags().StringVar(&mnemonicFile, "file", "", "Path to file containing mnemonic")
	cmd.Flags().StringVar(&chain, "chain", "erc", "Chain: erc (EVM), solana, or tron")
	cmd.Flags().Uint32Var(&index, "index", 0, "Address index (ERC: m/44'/60'/0'/0/index, Solana: m/44'/501'/index'/0', Tron: m/44'/195'/0'/0/index)")
	cmd.Flags().BoolVar(&showPrivateKey, "show-private-key", true, "Output private key (use with care)")
	return cmd
}

// walletDeriveListCmd generates a batch of HD-derived addresses (and optional private keys) to stdout.
func walletDeriveListCmd() *cobra.Command {
	const defaultMnemonic = "abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon about"
	var mnemonicStr, mnemonicFile, chain string
	var start, count uint32
	var showPrivateKey bool
	cmd := &cobra.Command{
		Use:   "list",
		Short: "Batch derive addresses from mnemonic; output to stdout",
		RunE: func(c *cobra.Command, args []string) error {
			// Design 13: count min 1, max 1_000_000
			const maxCount = 1_000_000
			if count < 1 {
				return fmt.Errorf("--count must be at least 1")
			}
			if count > maxCount {
				return fmt.Errorf("--count must be at most %d", maxCount)
			}
			chain = strings.ToLower(strings.TrimSpace(chain))
			if chain != "erc" && chain != "solana" && chain != "tron" {
				return fmt.Errorf("--chain must be erc, solana, or tron, got %q", chain)
			}
			m, err := clitool.LoadMnemonic(mnemonicFile, mnemonicStr)
			if err != nil {
				return err
			}
			m = strings.TrimSpace(m)
			if err := clitool.ValidateMnemonic(m); err != nil {
				return fmt.Errorf("invalid mnemonic: %w", err)
			}
			// Derive start..start+count (inclusive start, exclusive start+count)
			type row struct{ address, k string }
			var rows []row

			var bar interface {
				Add(int) error
				Finish() error
			}
			if pb := newProgressBarIterations(count, "deriving"); pb != nil {
				bar = pb
				defer pb.Finish()
			}

			for i := start; i < start+count; i++ {
				var address, k string
				if chain == "solana" {
					privB58, addr, err := hd.DeriveSolanaFromMnemonic(m, i)
					if err != nil {
						return fmt.Errorf("derive index %d: %w", i, err)
					}
					address = addr
					if showPrivateKey {
						k = privB58
					}
				} else if chain == "tron" {
					privHex, addr, err := hd.DeriveTronFromMnemonic(m, i)
					if err != nil {
						return fmt.Errorf("derive index %d: %w", i, err)
					}
					address = addr
					if showPrivateKey {
						k = privHex
					}
				} else {
					privKey, addr, err := clitool.DeriveWalletFromMnemonic(m, i)
					if err != nil {
						return fmt.Errorf("derive index %d: %w", i, err)
					}
					address = addr
					if showPrivateKey {
						k = "0x" + hex.EncodeToString(crypto.FromECDSA(privKey))
					}
				}
				rows = append(rows, row{address: address, k: k})
				if bar != nil {
					_ = bar.Add(1)
				}
			}
			w := os.Stdout
			for _, r := range rows {
				if showPrivateKey && r.k != "" {
					fmt.Fprintf(w, "%s %s\n", r.address, r.k)
				} else {
					fmt.Fprintln(w, r.address)
				}
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&mnemonicStr, "mnemonic", defaultMnemonic, "Mnemonic phrase (prefer --file to avoid history)")
	cmd.Flags().StringVar(&mnemonicFile, "file", "", "Path to file containing mnemonic")
	cmd.Flags().StringVar(&chain, "chain", "erc", "Chain: erc (EVM), solana (m/44'/501'/{index}'/0'), or tron (m/44'/195'/0'/0/{index})")
	cmd.Flags().Uint32Var(&start, "start", 0, "First derivation index")
	cmd.Flags().Uint32Var(&count, "count", 100, "Number of addresses to derive (1..1_000_000)")
	cmd.Flags().BoolVar(&showPrivateKey, "show-private-key", true, "Include private key in output (address<space>PRIVATEKEY) (use with care)")
	return cmd
}

// walletRoleCmd derives role-based path m/44'/60'/{role}'/0/{rotation} (consensus, staking, treasure, sys).
func walletRoleCmd() *cobra.Command {
	var mnemonicStr, mnemonicFile, roleName string
	var rotation uint32
	var showPrivateKey bool
	cmd := &cobra.Command{
		Use:   "role",
		Short: "Derive wallet from mnemonic using role-based path (consensus, staking, treasure, sys)",
		RunE: func(c *cobra.Command, args []string) error {
			m, err := clitool.LoadMnemonic(mnemonicFile, mnemonicStr)
			if err != nil {
				return err
			}
			m = strings.TrimSpace(m)
			if err := clitool.ValidateMnemonic(m); err != nil {
				return fmt.Errorf("invalid mnemonic: %w", err)
			}
			role := roleNameToConstant(roleName)
			w, err := clitool.HDWalletGeneration(m, role, rotation)
			if err != nil {
				return err
			}
			fmt.Fprintf(os.Stdout, "address=%s role=%s rotation=%d\n", w.Address, roleName, rotation)
			if showPrivateKey {
				hexKey := hex.EncodeToString(crypto.FromECDSA(w.PrivateKey))
				fmt.Fprintf(os.Stdout, "private_key=0x%s\n", hexKey)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&mnemonicStr, "mnemonic", "", "Mnemonic phrase")
	cmd.Flags().StringVar(&mnemonicFile, "file", "", "Path to file containing mnemonic")
	cmd.Flags().StringVar(&roleName, "role", "consensus", "Role: consensus, staking, treasure, sys")
	cmd.Flags().Uint32Var(&rotation, "rotation", 0, "Rotation index (path m/44'/60'/{role}'/0/{rotation})")
	cmd.Flags().BoolVar(&showPrivateKey, "show-private-key", true, "Output private key hex (use with care)")
	return cmd
}

func roleNameToConstant(name string) uint32 {
	switch strings.ToLower(name) {
	case "consensus":
		return clitool.ROLE_CONSENSUS
	case "staking":
		return clitool.ROLE_STAKING
	case "treasure", "treasury":
		return clitool.ROLE_TREASURE
	case "sys", "system":
		return clitool.ROLE_SYS
	default:
		return clitool.ROLE_CONSENSUS
	}
}
