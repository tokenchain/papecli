package internal

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type SplitOptions struct {
	LinesPerFile int
	OutDir       string
	FileFormat   string // must include {COUNT_INDEX}

	Encrypt       bool
	EncryptionKey string // required when Encrypt

	Validate12Words bool // only applies when Encrypt
}

// SplitFileByLines splits an input text file into multiple files of up to opts.LinesPerFile lines.
// Output file paths are filepath.Join(opts.OutDir, opts.FileFormat) with {COUNT_INDEX} replaced by 1..N.
// When Encrypt is true, each split file is overwritten with base64 AES-CFB encrypted content.
func SplitFileByLines(inputPath string, opts SplitOptions) ([]string, error) {
	inputPath = strings.TrimSpace(inputPath)
	if inputPath == "" {
		return nil, fmt.Errorf("input path required")
	}
	if opts.LinesPerFile < 1 {
		return nil, fmt.Errorf("LinesPerFile must be at least 1")
	}
	if strings.TrimSpace(opts.OutDir) == "" {
		return nil, fmt.Errorf("OutDir required")
	}
	if strings.TrimSpace(opts.FileFormat) == "" {
		return nil, fmt.Errorf("FileFormat required")
	}
	if !strings.Contains(opts.FileFormat, "{COUNT_INDEX}") {
		return nil, fmt.Errorf("FileFormat must contain {COUNT_INDEX}")
	}
	if opts.Encrypt && strings.TrimSpace(opts.EncryptionKey) == "" {
		return nil, fmt.Errorf("EncryptionKey required when Encrypt=true")
	}

	in, err := os.Open(inputPath)
	if err != nil {
		return nil, err
	}
	defer in.Close()

	if err := os.MkdirAll(opts.OutDir, 0o755); err != nil {
		return nil, fmt.Errorf("create out dir: %w", err)
	}

	sc := bufio.NewScanner(in)
	// Allow larger lines than bufio.Scanner default (64K). This is still bounded to keep memory safe.
	sc.Buffer(make([]byte, 64*1024), 10*1024*1024)

	var (
		written  []string
		curFile  *os.File
		curW     *bufio.Writer
		curPath  string
		curCount int
		index    = 1
	)

	closeCurrent := func() error {
		if curW != nil {
			if err := curW.Flush(); err != nil {
				return err
			}
		}
		if curFile != nil {
			if err := curFile.Close(); err != nil {
				return err
			}
		}
		if curPath != "" {
			if opts.Encrypt {
				if err := encryptSplitFileInPlace(curPath, opts.EncryptionKey, opts.Validate12Words); err != nil {
					return err
				}
			}
			written = append(written, curPath)
		}
		curFile, curW, curPath, curCount = nil, nil, "", 0
		return nil
	}

	openNew := func() error {
		if err := closeCurrent(); err != nil {
			return err
		}
		name := strings.ReplaceAll(opts.FileFormat, "{COUNT_INDEX}", strconv.Itoa(index))
		index++
		p := filepath.Join(opts.OutDir, name)
		f, err := os.Create(p)
		if err != nil {
			return err
		}
		curFile = f
		curW = bufio.NewWriter(f)
		curPath = p
		curCount = 0
		return nil
	}

	for sc.Scan() {
		if curFile == nil || curCount >= opts.LinesPerFile {
			if err := openNew(); err != nil {
				return nil, err
			}
		}
		line := sc.Text()
		if _, err := curW.WriteString(line + "\n"); err != nil {
			return nil, err
		}
		curCount++
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	// Ensure final file is flushed/closed/encrypted and added to list.
	if err := closeCurrent(); err != nil {
		return nil, err
	}
	return written, nil
}

func encryptSplitFileInPlace(path string, key string, validate12Words bool) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	enc, err := EncryptTextCFBBase64(string(b), key)
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, []byte(enc), 0o600); err != nil {
		return err
	}
	if validate12Words {
		plain, err := DecryptTextCFBBase64(enc, key)
		if err != nil {
			return fmt.Errorf("decrypt sanity-check failed: %w", err)
		}
		if err := validateNonEmptyLinesHave12Words(plain); err != nil {
			return err
		}
	}
	return nil
}

func validateNonEmptyLinesHave12Words(s string) error {
	lines := strings.Split(s, "\n")
	for i, ln := range lines {
		ln = strings.TrimSpace(ln)
		if ln == "" {
			continue
		}
		words := strings.Fields(ln)
		if len(words) != 12 {
			return fmt.Errorf("line %d: expected 12 words, got %d", i+1, len(words))
		}
	}
	return nil
}
