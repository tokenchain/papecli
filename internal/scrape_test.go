package internal

import (
	"crypto/ed25519"
	"encoding/hex"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/crypto"
	"github.com/morpheum-labs/purewalletcli/internal/hd"
	"github.com/morpheum-labs/standards/clitool"
	"github.com/mr-tron/base58"
)

func TestScrapeText_ExtractsKeysMnemonicsAndAddresses(t *testing.T) {
	mn := "abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon about"
	privFromMnemonic, ethAddrFromMnemonic, err := clitool.DeriveWalletFromMnemonic(mn, 0)
	if err != nil {
		t.Fatalf("derive mnemonic: %v", err)
	}

	ercPrivBytes := make([]byte, 32)
	for i := range ercPrivBytes {
		ercPrivBytes[i] = 0x11
	}
	ercPrivHex := "0x" + hex.EncodeToString(ercPrivBytes)
	ercECDSA, err := crypto.ToECDSA(ercPrivBytes)
	if err != nil {
		t.Fatalf("erc to ecdsa: %v", err)
	}
	ercAddr := crypto.PubkeyToAddress(ercECDSA.PublicKey).Hex()

	tronPrivHex := strings.Repeat("0", 63) + "1" // 32-byte integer 1
	tronAddr, err := hd.TronAddressFromPrivateKeyHex(tronPrivHex)
	if err != nil {
		t.Fatalf("tron addr: %v", err)
	}

	seed := make([]byte, 32)
	for i := range seed {
		seed[i] = 0x07
	}
	solPriv := ed25519.NewKeyFromSeed(seed)
	solPrivB58 := base58.Encode(solPriv)
	solAddr := base58.Encode(solPriv.Public().(ed25519.PublicKey))

	text := fmt.Sprintf(`
random words... %s !!!
some key in parens (%s) and a tron-ish key: [%s]
and sol key maybe: %s end.
`, mn, ercPrivHex, tronPrivHex, solPrivB58)

	res, err := ScrapeText(text, ScrapeOptions{DeriveIndex: 0})
	if err != nil {
		t.Fatalf("ScrapeText: %v", err)
	}

	if !containsString(res.Mnemonics, mn) {
		t.Fatalf("expected mnemonic extracted")
	}
	if !containsString(res.Addresses, ethAddrFromMnemonic) {
		t.Fatalf("expected eth address from mnemonic extracted")
	}
	if !containsString(res.Addresses, ercAddr) {
		t.Fatalf("expected eth address from pk extracted")
	}
	if !containsString(res.Addresses, tronAddr) {
		t.Fatalf("expected tron address extracted")
	}
	if !containsString(res.Addresses, solAddr) {
		t.Fatalf("expected solana address extracted")
	}

	// Keys: ERC pk from text, ERC pk derived from mnemonic, Tron pk, Solana pk (base58)
	if !containsKey(res.Keys, "erc", strings.ToLower(ercPrivHex)) {
		t.Fatalf("expected erc key extracted")
	}
	if !containsKey(res.Keys, "erc", "0x"+hex.EncodeToString(crypto.FromECDSA(privFromMnemonic))) {
		t.Fatalf("expected erc key derived from mnemonic")
	}
	if !containsKey(res.Keys, "tron", tronPrivHex) {
		t.Fatalf("expected tron key extracted")
	}
	if !containsKey(res.Keys, "solana", SolanaPrivateKeyToBase58(solPriv)) {
		t.Fatalf("expected solana key extracted")
	}
}

func TestWriteScrapeResult_WritesFiles(t *testing.T) {
	dir := t.TempDir()
	r := &ScrapeResult{
		Keys: []ScrapeKey{
			{Type: "erc", Key: "0x" + strings.Repeat("1", 64)},
			{Type: "tron", Key: strings.Repeat("2", 64)},
		},
		Mnemonics: []string{
			"abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon about",
		},
		Addresses: []string{
			"0x0000000000000000000000000000000000000000",
		},
	}

	pkPath, mnPath, walletPath, err := WriteScrapeResult(dir, r)
	if err != nil {
		t.Fatalf("WriteScrapeResult: %v", err)
	}
	if !strings.HasSuffix(pkPath, "pk.txt") || !strings.HasSuffix(mnPath, "mnemonic.txt") || !strings.HasSuffix(walletPath, "wallet.txt") {
		t.Fatalf("unexpected output paths: %s %s %s", pkPath, mnPath, walletPath)
	}
}

func TestScrapeFiles_ImageWithOCREnabledButNoConfigErrors(t *testing.T) {
	dir := t.TempDir()
	imgPath := filepath.Join(dir, "x.png")
	f, err := os.Create(imgPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, image.NewRGBA(image.Rect(0, 0, 1, 1))); err != nil {
		_ = f.Close()
		t.Fatal(err)
	}
	_ = f.Close()

	_, err = ScrapeFiles([]string{imgPath}, ScrapeOptions{EnableOCR: true})
	if err == nil {
		t.Fatalf("expected error for OCR enabled without config")
	}
}

func containsString(xs []string, want string) bool {
	for _, x := range xs {
		if x == want {
			return true
		}
	}
	return false
}

func containsKey(keys []ScrapeKey, typ, key string) bool {
	for _, k := range keys {
		if k.Type == typ && strings.EqualFold(k.Key, key) {
			return true
		}
	}
	return false
}
