package cli

import (
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/morpheum-labs/purewalletcli/internal"
	"github.com/spf13/cobra"
)

func stegoCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "stego",
		Short: "Encode/decode secrets into images (LSB steganography)",
	}
	cmd.AddCommand(stegoEncodeCmd())
	cmd.AddCommand(stegoDecodeCmd())
	return cmd
}

func stegoEncodeCmd() *cobra.Command {
	var (
		inputPath    string
		messagePath  string
		messageStr   string
		outputPath   string
		encrypt      bool
		password     string
		passwordEnv  string
		key          string
		mnemonicFile string
	)
	cmd := &cobra.Command{
		Use:   "encode",
		Short: "Embed message into carrier image",
		RunE: func(c *cobra.Command, args []string) error {
			if inputPath == "" {
				return fmt.Errorf("--input required")
			}
			if outputPath == "" {
				outputPath = "encoded.png"
			}

			var message []byte
			if mnemonicFile != "" {
				b, err := os.ReadFile(mnemonicFile)
				if err != nil {
					return fmt.Errorf("read mnemonic file: %w", err)
				}
				message = []byte(strings.TrimSpace(string(b)))
			} else if messagePath != "" {
				b, err := os.ReadFile(messagePath)
				if err != nil {
					return fmt.Errorf("read message file: %w", err)
				}
				message = b
			} else if messageStr != "" {
				message = []byte(messageStr)
			} else {
				b, err := io.ReadAll(os.Stdin)
				if err != nil {
					return fmt.Errorf("read stdin: %w", err)
				}
				message = b
			}

			if len(message) == 0 {
				return fmt.Errorf("message is empty")
			}

			if encrypt {
				rawKey, usePassword, err := resolveEncryptKey(password, passwordEnv, key, "Password for encryption: ")
				if err != nil {
					return err
				}
				if usePassword {
					message, err = internal.EncryptWithPassword(rawKey, message)
				} else {
					message, err = internal.EncryptWithKey(rawKey, message)
				}
				if err != nil {
					return fmt.Errorf("encrypt: %w", err)
				}
			}

			if err := internal.EncodeImage(inputPath, outputPath, message); err != nil {
				return err
			}
			fmt.Fprintf(os.Stdout, "written=%s\n", outputPath)
			return nil
		},
	}
	cmd.Flags().StringVarP(&inputPath, "input", "i", "", "Path to carrier image (PNG/JPEG/GIF)")
	cmd.Flags().StringVarP(&messagePath, "message", "m", "", "Path to message file")
	cmd.Flags().StringVar(&messageStr, "message-str", "", "Message string (prefer -m or stdin to avoid history)")
	cmd.Flags().StringVarP(&outputPath, "output", "o", "encoded.png", "Path to output stego image")
	cmd.Flags().BoolVar(&encrypt, "encrypt", false, "Encrypt message before embedding")
	cmd.Flags().StringVar(&password, "password", "", "Password for encryption")
	cmd.Flags().StringVar(&passwordEnv, "password-env", "", "Env var name for password (e.g. STEGO_PASS)")
	cmd.Flags().StringVar(&key, "key", "", "Raw AES key (16/24/32 bytes); mutually exclusive with --password")
	cmd.Flags().StringVar(&mnemonicFile, "mnemonic-file", "", "Path to mnemonic file (shortcut for -m)")
	return cmd
}

func stegoDecodeCmd() *cobra.Command {
	var (
		inputPath   string
		outputPath  string
		decrypt     bool
		password    string
		passwordEnv string
		key         string
		validate12w bool
	)
	cmd := &cobra.Command{
		Use:   "decode",
		Short: "Extract message from stego image",
		RunE: func(c *cobra.Command, args []string) error {
			if inputPath == "" {
				return fmt.Errorf("--input required")
			}

			message, err := internal.DecodeImage(inputPath)
			if err != nil {
				return err
			}

			if decrypt {
				rawKey, usePassword, err := resolveEncryptKey(password, passwordEnv, key, "Password to decrypt: ")
				if err != nil {
					return err
				}
				if usePassword {
					message, err = internal.DecryptWithPassword(rawKey, message)
				} else {
					message, err = internal.DecryptWithKey(rawKey, message)
				}
				if err != nil {
					return fmt.Errorf("decrypt: %w", err)
				}
			}

			if validate12w {
				lines := strings.Split(strings.TrimSpace(string(message)), "\n")
				for i, line := range lines {
					line = strings.TrimSpace(line)
					if line == "" {
						continue
					}
					words := strings.Fields(line)
					if len(words) != 12 {
						return fmt.Errorf("line %d: expected 12 words, got %d", i+1, len(words))
					}
				}
			}

			if outputPath != "" {
				return os.WriteFile(outputPath, message, 0600)
			}
			_, err = os.Stdout.Write(message)
			return err
		},
	}
	cmd.Flags().StringVarP(&inputPath, "input", "i", "", "Path to stego image")
	cmd.Flags().StringVarP(&outputPath, "output", "o", "", "Path to output file (default: stdout)")
	cmd.Flags().BoolVar(&decrypt, "decrypt", false, "Decrypt extracted bytes before output")
	cmd.Flags().StringVar(&password, "password", "", "Password for decryption")
	cmd.Flags().StringVar(&passwordEnv, "password-env", "", "Env var name for password")
	cmd.Flags().StringVar(&key, "key", "", "Raw AES key; mutually exclusive with --password")
	cmd.Flags().BoolVar(&validate12w, "validate-12w", false, "Validate each non-empty line has exactly 12 words (BIP-39)")
	return cmd
}

// resolveEncryptKey returns (keyOrPassword, usePassword, error).
// usePassword true = use EncryptWithPassword/DecryptWithPassword; false = use EncryptWithKey/DecryptWithKey.
func resolveEncryptKey(password, passwordEnv, key, prompt string) (string, bool, error) {
	key = strings.TrimSpace(key)
	password = strings.TrimSpace(password)
	if key != "" && (password != "" || passwordEnv != "") {
		return "", false, fmt.Errorf("--key and --password/--password-env are mutually exclusive")
	}
	if key != "" {
		// Support hex-encoded key: 32/48/64 hex chars = 16/24/32 bytes
		if decoded, err := hex.DecodeString(key); err == nil && (len(decoded) == 16 || len(decoded) == 24 || len(decoded) == 32) {
			return string(decoded), false, nil
		}
		// Raw key
		if len(key) != 16 && len(key) != 24 && len(key) != 32 {
			return "", false, fmt.Errorf("--key must be 16, 24, or 32 bytes (or hex: 32/48/64 chars)")
		}
		return key, false, nil
	}
	pw, err := resolvePassword(password, passwordEnv, prompt)
	if err != nil {
		return "", false, err
	}
	return pw, true, nil
}
