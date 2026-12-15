package internal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestJoinSplitDir_NoDecrypt(t *testing.T) {
	td := t.TempDir()
	outDir := filepath.Join(td, "out")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(outDir, "split_1.txt"), []byte("a\nb\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(outDir, "split_2.txt"), []byte("c\nd\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(outDir, "split_3.txt"), []byte("e\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	outPath, err := JoinSplitDir(outDir, "split_{COUNT_INDEX}.txt", JoinOptions{})
	if err != nil {
		t.Fatalf("JoinSplitDir: %v", err)
	}
	b, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != "a\nb\nc\nd\ne\n" {
		t.Fatalf("unexpected joined content: %q", string(b))
	}
	if !strings.Contains(filepath.Base(outPath), "joined_") {
		t.Fatalf("expected joined output name, got %s", outPath)
	}
}

func TestJoinSplitDir_DecryptAndValidate12Words(t *testing.T) {
	td := t.TempDir()
	outDir := filepath.Join(td, "out")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatal(err)
	}

	key := "1234567890abcdef"
	line := "abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon about"
	enc1, err := EncryptTextCFBBase64(line+"\n", key)
	if err != nil {
		t.Fatal(err)
	}
	enc2, err := EncryptTextCFBBase64(line+"\n", key)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(outDir, "enc_1.txt"), []byte(enc1), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(outDir, "enc_2.txt"), []byte(enc2), 0o600); err != nil {
		t.Fatal(err)
	}

	outPath, err := JoinSplitDir(outDir, "enc_{COUNT_INDEX}.txt", JoinOptions{
		Decrypt:         true,
		DecryptionKey:   key,
		Validate12Words: true,
	})
	if err != nil {
		t.Fatalf("JoinSplitDir: %v", err)
	}
	b, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != line+"\n"+line+"\n" {
		t.Fatalf("unexpected joined content: %q", string(b))
	}
}

func TestJoinSplitDir_MissingIndexErrors(t *testing.T) {
	td := t.TempDir()
	outDir := filepath.Join(td, "out")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(outDir, "split_1.txt"), []byte("a\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	// Missing split_2.txt
	if err := os.WriteFile(filepath.Join(outDir, "split_3.txt"), []byte("c\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	_, err := JoinSplitDir(outDir, "split_{COUNT_INDEX}.txt", JoinOptions{})
	if err == nil {
		t.Fatalf("expected error for missing index, got nil")
	}
}
