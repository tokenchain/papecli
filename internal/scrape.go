package internal

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/ethereum/go-ethereum/crypto"
	ocr "github.com/getcharzp/go-ocr"
	"github.com/morpheum-labs/purewalletcli/internal/hd"
	"github.com/morpheum-labs/standards/clitool"
)

type ScrapeOptions struct {
	// DeriveIndex is the derivation index used when converting found mnemonics to ERC key/address.
	DeriveIndex uint32
	// MaxFileBytes caps how many bytes we read from each file.
	MaxFileBytes int64
	// EnableOCR enables OCR for supported image files (png/jpg/jpeg) when OCRConfig is set up.
	EnableOCR bool
	// OCRConfig is required when EnableOCR is true and an image file is encountered.
	OCRConfig *OCRConfig
}

type ScrapeKey struct {
	// Type is one of: erc, tron, solana
	Type string
	// Key is the canonical representation:
	// - erc: 0x + 64 hex
	// - tron: 64 hex (no 0x)
	// - solana: base58 (64 bytes)
	Key string
}

type ScrapeResult struct {
	Keys      []ScrapeKey
	Mnemonics []string
	Addresses []string
}

// ScrapeFiles reads the provided paths (files and/or directories) and extracts mnemonics/private keys.
// Directories are walked recursively.
func ScrapeFiles(paths []string, opts ScrapeOptions) (*ScrapeResult, error) {
	if len(paths) == 0 {
		return nil, fmt.Errorf("at least one input path required")
	}
	if opts.MaxFileBytes <= 0 {
		opts.MaxFileBytes = 10 << 20 // 10 MiB
	}

	var blobs []string
	var engine *ocr.PaddleOcrEngine
	var engineInitErr error
	defer func() {
		if engine != nil {
			engine.Destroy()
		}
	}()

	handleFile := func(path string) error {
		ext := strings.ToLower(filepath.Ext(path))
		if ext == ".png" || ext == ".jpg" || ext == ".jpeg" {
			if !opts.EnableOCR {
				return nil
			}
			if opts.OCRConfig == nil {
				return fmt.Errorf("OCR enabled but config missing; set %s (or create config.json) with OCR paths, or disable OCR", ConfigEnvVar)
			}
			if engine == nil && engineInitErr == nil {
				engine, engineInitErr = newOCREngineFromConfig(*opts.OCRConfig)
			}
			if engineInitErr != nil {
				return engineInitErr
			}
			img, err := loadImageFromFile(path)
			if err != nil {
				return err
			}
			results, err := engine.RunOCR(img)
			if err != nil {
				return err
			}
			text := ocrResultsToText(results)
			if strings.TrimSpace(text) != "" {
				blobs = append(blobs, text)
			}
			return nil
		}

		b, err := readTextFileLimited(path, opts.MaxFileBytes)
		if err != nil {
			return err
		}
		if b != "" {
			blobs = append(blobs, b)
		}
		return nil
	}

	for _, p := range paths {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		st, err := os.Stat(p)
		if err != nil {
			return nil, fmt.Errorf("stat %s: %w", p, err)
		}
		if st.IsDir() {
			err := filepath.WalkDir(p, func(path string, d os.DirEntry, walkErr error) error {
				if walkErr != nil {
					return walkErr
				}
				if d.IsDir() {
					return nil
				}
				if err := handleFile(path); err != nil {
					return fmt.Errorf("process %s: %w", path, err)
				}
				return nil
			})
			if err != nil {
				return nil, err
			}
		} else {
			if err := handleFile(p); err != nil {
				return nil, err
			}
		}
	}
	return ScrapeText(strings.Join(blobs, "\n"), opts)
}

func readTextFileLimited(path string, maxBytes int64) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	st, err := f.Stat()
	if err != nil {
		return "", err
	}
	if st.Size() > maxBytes {
		return "", fmt.Errorf("file too large (%d bytes > %d)", st.Size(), maxBytes)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	// Skip likely-binary files.
	if bytes.IndexByte(raw, 0x00) != -1 {
		return "", nil
	}
	return string(raw), nil
}

var (
	reEthPrivKey = regexp.MustCompile(`(?i)0x[0-9a-f]{64}`)
	reHex64      = regexp.MustCompile(`(?i)\b[0-9a-f]{64}\b`)
	reHex128     = regexp.MustCompile(`(?i)\b[0-9a-f]{128}\b`)
	reBase58Key  = regexp.MustCompile(`\b[1-9A-HJ-NP-Za-km-z]{80,90}\b`)
	reWord       = regexp.MustCompile(`[a-zA-Z]+`)
)

// ScrapeText extracts mnemonics/private keys from arbitrary text, derives addresses where possible,
// and returns de-duplicated results.
func ScrapeText(text string, opts ScrapeOptions) (*ScrapeResult, error) {
	if opts.MaxFileBytes <= 0 {
		opts.MaxFileBytes = 10 << 20
	}

	// Collect sets
	mnSet := map[string]struct{}{}
	keySet := map[string]ScrapeKey{} // type|key -> key
	addrSet := map[string]struct{}{}

	addKey := func(t, k string) {
		t = strings.TrimSpace(t)
		k = strings.TrimSpace(k)
		if t == "" || k == "" {
			return
		}
		keySet[t+"|"+k] = ScrapeKey{Type: t, Key: k}
	}
	addAddr := func(a string) {
		a = strings.TrimSpace(a)
		if a == "" {
			return
		}
		addrSet[a] = struct{}{}
	}

	// 1) ETH private keys (0x...)
	for _, m := range reEthPrivKey.FindAllString(text, -1) {
		k, addr, err := parseERCPrivateKey(m)
		if err != nil {
			continue
		}
		addKey("erc", k)
		addAddr(addr)
	}

	// 2) 64-hex keys (treat as Tron by default; also attempt ERC derivation)
	for _, m := range reHex64.FindAllString(text, -1) {
		hexStr := strings.ToLower(strings.TrimSpace(m))
		// Try Tron address.
		if addr, err := hd.TronAddressFromPrivateKeyHex(hexStr); err == nil {
			addKey("tron", hexStr)
			addAddr(addr)
		}
		// Also try ERC address (secp256k1) for the same key; helps in mixed datasets.
		if k, addr, err := parseERCPrivateKey("0x" + hexStr); err == nil {
			addKey("erc", k)
			addAddr(addr)
		}
	}

	// 3) Solana hex full keys (64 bytes => 128 hex)
	for _, m := range reHex128.FindAllString(text, -1) {
		hexStr := strings.TrimSpace(m)
		priv, addr, err := ParseSolanaPrivateKey(hexStr)
		if err != nil {
			continue
		}
		addKey("solana", SolanaPrivateKeyToBase58(priv))
		addAddr(addr)
	}

	// 4) Solana base58 keys (heuristic length range)
	for _, m := range reBase58Key.FindAllString(text, -1) {
		priv, addr, err := ParseSolanaPrivateKey(m)
		if err != nil {
			continue
		}
		addKey("solana", SolanaPrivateKeyToBase58(priv))
		addAddr(addr)
	}

	// 5) Mnemonics (fuzz scan: sliding window of 12/18/24 words)
	words := reWord.FindAllString(strings.ToLower(text), -1)
	for i := 0; i < len(words); i++ {
		for _, n := range []int{24, 18, 12} {
			if i+n > len(words) {
				continue
			}
			phrase := strings.Join(words[i:i+n], " ")
			if err := clitool.ValidateMnemonic(phrase); err != nil {
				continue
			}
			mnSet[phrase] = struct{}{}

			// Convert mnemonic -> ERC key/address (index opts.DeriveIndex)
			priv, addr, err := clitool.DeriveWalletFromMnemonic(phrase, opts.DeriveIndex)
			if err == nil && priv != nil && strings.TrimSpace(addr) != "" {
				addAddr(addr)
				addKey("erc", "0x"+hex.EncodeToString(crypto.FromECDSA(priv)))
			}
		}
	}

	// Materialize + sort for stable outputs
	var out ScrapeResult
	for k := range mnSet {
		out.Mnemonics = append(out.Mnemonics, k)
	}
	for _, v := range keySet {
		out.Keys = append(out.Keys, v)
	}
	for a := range addrSet {
		out.Addresses = append(out.Addresses, a)
	}

	sort.Strings(out.Mnemonics)
	sort.Slice(out.Keys, func(i, j int) bool {
		if out.Keys[i].Type != out.Keys[j].Type {
			return out.Keys[i].Type < out.Keys[j].Type
		}
		return out.Keys[i].Key < out.Keys[j].Key
	})
	sort.Strings(out.Addresses)
	return &out, nil
}

func parseERCPrivateKey(raw string) (canonicalKey string, address string, err error) {
	s := strings.TrimSpace(raw)
	s = strings.TrimPrefix(s, "0x")
	b, err := hex.DecodeString(s)
	if err != nil || len(b) != 32 {
		return "", "", fmt.Errorf("invalid ERC private key hex")
	}
	priv, err := crypto.ToECDSA(b)
	if err != nil {
		return "", "", err
	}
	addr := crypto.PubkeyToAddress(priv.PublicKey).Hex()
	return "0x" + hex.EncodeToString(b), addr, nil
}

// WriteScrapeResult writes:
// - pk.txt: "<type>\t<private_key>"
// - mnemonic.txt: one mnemonic per line
// - wallet.txt: one address per line
func WriteScrapeResult(outDir string, r *ScrapeResult) (pkPath, mnemonicPath, walletPath string, err error) {
	if r == nil {
		return "", "", "", fmt.Errorf("nil scrape result")
	}
	outDir = strings.TrimSpace(outDir)
	if outDir == "" {
		return "", "", "", fmt.Errorf("outDir required")
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return "", "", "", fmt.Errorf("create out dir: %w", err)
	}

	pkPath = filepath.Join(outDir, "pk.txt")
	mnemonicPath = filepath.Join(outDir, "mnemonic.txt")
	walletPath = filepath.Join(outDir, "wallet.txt")

	{
		var b strings.Builder
		for _, k := range r.Keys {
			b.WriteString(k.Type)
			b.WriteString("\t")
			b.WriteString(k.Key)
			b.WriteString("\n")
		}
		if err := os.WriteFile(pkPath, []byte(b.String()), 0o600); err != nil {
			return "", "", "", err
		}
	}
	{
		var b strings.Builder
		for _, m := range r.Mnemonics {
			b.WriteString(m)
			b.WriteString("\n")
		}
		if err := os.WriteFile(mnemonicPath, []byte(b.String()), 0o600); err != nil {
			return "", "", "", err
		}
	}
	{
		var b strings.Builder
		for _, a := range r.Addresses {
			b.WriteString(a)
			b.WriteString("\n")
		}
		if err := os.WriteFile(walletPath, []byte(b.String()), 0o600); err != nil {
			return "", "", "", err
		}
	}

	return pkPath, mnemonicPath, walletPath, nil
}
