package internal

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type JoinOptions struct {
	// OutPath is the full output file path to write.
	// If empty, JoinSplitDir will generate a default name in the input dir.
	OutPath string

	// Decrypt indicates the input part files are AES-CFB base64 strings that must be decrypted before joining.
	Decrypt bool
	// DecryptionKey is required when Decrypt is true.
	DecryptionKey string

	// Validate12Words, when true, validates that each non-empty line in the joined plaintext has exactly 12 words.
	// This is useful for mnemonic files.
	Validate12Words bool
}

type splitPart struct {
	Path  string
	Index int
}

// JoinSplitDir finds split files in dir matching fileFormat (must include {COUNT_INDEX}),
// orders them by {COUNT_INDEX}, and concatenates them into a single output file.
//
// It errors on gaps or duplicates in COUNT_INDEX to avoid silently producing corrupted output.
func JoinSplitDir(dir string, fileFormat string, opts JoinOptions) (string, error) {
	dir = strings.TrimSpace(dir)
	if dir == "" {
		return "", fmt.Errorf("dir required")
	}
	if strings.TrimSpace(fileFormat) == "" {
		return "", fmt.Errorf("fileFormat required")
	}
	if !strings.Contains(fileFormat, "{COUNT_INDEX}") {
		return "", fmt.Errorf("fileFormat must contain {COUNT_INDEX}")
	}
	if opts.Decrypt && strings.TrimSpace(opts.DecryptionKey) == "" {
		return "", fmt.Errorf("DecryptionKey required when Decrypt=true")
	}

	parts, prefix, suffix, err := listSplitParts(dir, fileFormat)
	if err != nil {
		return "", err
	}
	if len(parts) == 0 {
		return "", fmt.Errorf("no split files found in dir: %s", dir)
	}

	outPath := strings.TrimSpace(opts.OutPath)
	if outPath == "" {
		outPath, err = defaultJoinedPath(dir, prefix, suffix)
		if err != nil {
			return "", err
		}
	}

	return joinPartsToFile(parts, outPath, opts)
}

// JoinFiles concatenates input files in the provided order into opts.OutPath.
// If opts.Decrypt is true, each file is treated as base64 AES-CFB encrypted text and is decrypted before writing.
func JoinFiles(paths []string, opts JoinOptions) (string, error) {
	if len(paths) == 0 {
		return "", fmt.Errorf("at least one input file required")
	}
	outPath := strings.TrimSpace(opts.OutPath)
	if outPath == "" {
		return "", fmt.Errorf("OutPath required")
	}
	if opts.Decrypt && strings.TrimSpace(opts.DecryptionKey) == "" {
		return "", fmt.Errorf("DecryptionKey required when Decrypt=true")
	}

	parts := make([]splitPart, 0, len(paths))
	for i, p := range paths {
		p = strings.TrimSpace(p)
		if p == "" {
			return "", fmt.Errorf("input file %d is empty", i+1)
		}
		parts = append(parts, splitPart{Path: p, Index: i + 1})
	}
	return joinPartsToFile(parts, outPath, opts)
}

func listSplitParts(dir string, fileFormat string) ([]splitPart, string, string, error) {
	prefix, suffix, err := splitFormat(fileFormat)
	if err != nil {
		return nil, "", "", err
	}
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil, "", "", err
	}
	var parts []splitPart
	seen := map[int]string{}
	for _, e := range ents {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		idx, ok := parseIndexFromName(name, prefix, suffix)
		if !ok {
			continue
		}
		if prev, exists := seen[idx]; exists {
			return nil, "", "", fmt.Errorf("duplicate part index %d: %s and %s", idx, prev, name)
		}
		seen[idx] = name
		parts = append(parts, splitPart{
			Path:  filepath.Join(dir, name),
			Index: idx,
		})
	}
	sort.Slice(parts, func(i, j int) bool { return parts[i].Index < parts[j].Index })
	if err := ensureContiguous(parts); err != nil {
		return nil, "", "", err
	}
	return parts, prefix, suffix, nil
}

func splitFormat(fileFormat string) (prefix, suffix string, err error) {
	const token = "{COUNT_INDEX}"
	if !strings.Contains(fileFormat, token) {
		return "", "", fmt.Errorf("fileFormat must contain %s", token)
	}
	before, after, found := strings.Cut(fileFormat, token)
	if !found {
		return "", "", fmt.Errorf("fileFormat must contain %s", token)
	}
	// We only support a single token occurrence.
	if strings.Contains(after, token) {
		return "", "", fmt.Errorf("fileFormat must contain %s only once", token)
	}
	return before, after, nil
}

func parseIndexFromName(name, prefix, suffix string) (int, bool) {
	if !strings.HasPrefix(name, prefix) || !strings.HasSuffix(name, suffix) {
		return 0, false
	}
	mid := strings.TrimSuffix(strings.TrimPrefix(name, prefix), suffix)
	if mid == "" {
		return 0, false
	}
	// Disallow leading +/-, whitespace, etc.
	if strings.TrimSpace(mid) != mid {
		return 0, false
	}
	idx, err := strconv.Atoi(mid)
	if err != nil || idx < 1 {
		return 0, false
	}
	return idx, true
}

func ensureContiguous(parts []splitPart) error {
	if len(parts) == 0 {
		return nil
	}
	for i := 0; i < len(parts); i++ {
		want := i + 1
		if parts[i].Index != want {
			return fmt.Errorf("missing part index %d (found %d at position %d)", want, parts[i].Index, i)
		}
	}
	return nil
}

func defaultJoinedPath(dir, prefix, suffix string) (string, error) {
	// Try to create something meaningful from the split prefix/suffix.
	base := strings.TrimRight(prefix, "_- .")
	if base == "" {
		base = filepath.Base(dir)
	}
	ext := suffix
	if ext == "" || !strings.HasPrefix(ext, ".") {
		ext = ".txt"
	}
	name := fmt.Sprintf("joined_%s%s", base, ext)
	p := filepath.Join(dir, name)
	if _, err := os.Stat(p); err != nil {
		if os.IsNotExist(err) {
			return p, nil
		}
		return "", err
	}
	// If exists, add a numeric suffix.
	for i := 2; i < 10_000; i++ {
		p2 := filepath.Join(dir, fmt.Sprintf("joined_%s_%d%s", base, i, ext))
		if _, err := os.Stat(p2); os.IsNotExist(err) {
			return p2, nil
		}
	}
	return "", fmt.Errorf("unable to choose output path (too many existing files) in dir: %s", dir)
}

func joinPartsToFile(parts []splitPart, outPath string, opts JoinOptions) (string, error) {
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return "", fmt.Errorf("create out dir: %w", err)
	}

	outF, err := os.OpenFile(outPath, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return "", err
	}
	defer outF.Close()

	w := bufio.NewWriter(outF)
	for _, part := range parts {
		if opts.Decrypt {
			raw, err := os.ReadFile(part.Path)
			if err != nil {
				return "", err
			}
			plain, err := DecryptTextCFBBase64(string(raw), opts.DecryptionKey)
			if err != nil {
				return "", fmt.Errorf("decrypt %s: %w", part.Path, err)
			}
			if _, err := w.WriteString(plain); err != nil {
				return "", err
			}
		} else {
			inF, err := os.Open(part.Path)
			if err != nil {
				return "", err
			}
			_, cpErr := io.Copy(w, inF)
			closeErr := inF.Close()
			if cpErr != nil {
				return "", cpErr
			}
			if closeErr != nil {
				return "", closeErr
			}
		}
	}
	if err := w.Flush(); err != nil {
		return "", err
	}

	if opts.Validate12Words {
		// Validate plaintext (after join); read-back is fine given typical file sizes here.
		b, err := os.ReadFile(outPath)
		if err != nil {
			return "", err
		}
		if err := validateNonEmptyLinesHave12Words(string(b)); err != nil {
			return "", err
		}
	}
	return outPath, nil
}
