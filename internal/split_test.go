package internal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSplitFileByLines_NoEncrypt(t *testing.T) {
	td := t.TempDir()
	inPath := filepath.Join(td, "in.txt")
	contents := "a\nb\nc\nd\ne\n"
	if err := os.WriteFile(inPath, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
	outDir := filepath.Join(td, "out")

	written, err := SplitFileByLines(inPath, SplitOptions{
		LinesPerFile: 2,
		OutDir:       outDir,
		FileFormat:   "chunk_{COUNT_INDEX}.txt",
	})
	if err != nil {
		t.Fatalf("SplitFileByLines: %v", err)
	}
	if len(written) != 3 {
		t.Fatalf("expected 3 output files, got %d: %v", len(written), written)
	}
	b1, _ := os.ReadFile(written[0])
	b2, _ := os.ReadFile(written[1])
	b3, _ := os.ReadFile(written[2])
	if string(b1) != "a\nb\n" {
		t.Fatalf("file1 unexpected: %q", string(b1))
	}
	if string(b2) != "c\nd\n" {
		t.Fatalf("file2 unexpected: %q", string(b2))
	}
	if string(b3) != "e\n" {
		t.Fatalf("file3 unexpected: %q", string(b3))
	}
}

func TestSplitFileByLines_EncryptAndValidate12Words(t *testing.T) {
	td := t.TempDir()
	inPath := filepath.Join(td, "mn.txt")
	// Two 12-word lines.
	line := "abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon about"
	contents := line + "\n" + line + "\n"
	if err := os.WriteFile(inPath, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
	outDir := filepath.Join(td, "out")

	key := "1234567890abcdef" // 16 bytes
	written, err := SplitFileByLines(inPath, SplitOptions{
		LinesPerFile:    1,
		OutDir:          outDir,
		FileFormat:      "enc_{COUNT_INDEX}.txt",
		Encrypt:         true,
		EncryptionKey:   key,
		Validate12Words: true,
	})
	if err != nil {
		t.Fatalf("SplitFileByLines: %v", err)
	}
	if len(written) != 2 {
		t.Fatalf("expected 2 output files, got %d", len(written))
	}

	// Ensure contents are encrypted (not equal to plaintext) and can be decrypted back.
	for _, p := range written {
		raw, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(raw), "abandon abandon") {
			t.Fatalf("expected encrypted file %s to not contain plaintext", p)
		}
		plain, err := DecryptTextCFBBase64(string(raw), key)
		if err != nil {
			t.Fatalf("decrypt %s: %v", p, err)
		}
		if err := validateNonEmptyLinesHave12Words(plain); err != nil {
			t.Fatalf("validate decrypted %s: %v", p, err)
		}
	}
}
