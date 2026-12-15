package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/morpheum-labs/purewalletcli/internal"
	"github.com/spf13/cobra"
)

func joinCmd() *cobra.Command {
	var (
		fileFormat string
		outPath    string

		decrypt          bool
		decryptionKey    string
		decryptionKeyEnv string
		validate12Words  bool
	)

	cmd := &cobra.Command{
		Use:   "join <input-dir | split-files...>",
		Short: "Join split text files into a single file",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			var workDir string
			// Join should work without config; when config exists, prefer its workDir for relative names.
			if cfg, _, err := internal.LoadConfigFromResolvedPath(); err == nil && cfg != nil {
				workDir = strings.TrimSpace(cfg.WorkDir)
			}

			key := strings.TrimSpace(decryptionKey)
			if !c.Flags().Changed("key") {
				if v := strings.TrimSpace(os.Getenv(decryptionKeyEnv)); v != "" {
					key = v
				}
			}
			if decrypt && key == "" {
				return fmt.Errorf("--decrypt requires --key (or --key-env)")
			}

			// If a single arg is a directory, treat as join-dir mode.
			if len(args) == 1 {
				p, err := resolveJoinPath(strings.TrimSpace(args[0]), workDir)
				if err != nil {
					return err
				}
				if st, err := os.Stat(p); err == nil && st.IsDir() {
					if strings.TrimSpace(fileFormat) == "" {
						return fmt.Errorf("--format required when joining a directory")
					}
					out, err := internal.JoinSplitDir(p, fileFormat, internal.JoinOptions{
						OutPath:         strings.TrimSpace(outPath),
						Decrypt:         decrypt,
						DecryptionKey:   key,
						Validate12Words: validate12Words,
					})
					if err != nil {
						return err
					}
					fmt.Fprintf(os.Stdout, "written=%s\n", out)
					return nil
				}
			}

			// Otherwise, join explicit file list.
			inPaths := make([]string, 0, len(args))
			for _, a := range args {
				p, err := resolveJoinPath(strings.TrimSpace(a), workDir)
				if err != nil {
					return err
				}
				inPaths = append(inPaths, p)
			}

			ordered, err := orderJoinInputs(inPaths, fileFormat)
			if err != nil {
				return err
			}

			finalOut := strings.TrimSpace(outPath)
			if finalOut == "" {
				finalOut, err = defaultJoinedOutPathFromFirst(ordered[0])
				if err != nil {
					return err
				}
			}

			out, err := internal.JoinFiles(ordered, internal.JoinOptions{
				OutPath:         finalOut,
				Decrypt:         decrypt,
				DecryptionKey:   key,
				Validate12Words: validate12Words,
			})
			if err != nil {
				return err
			}
			fmt.Fprintf(os.Stdout, "written=%s\n", out)
			return nil
		},
	}

	cmd.Flags().StringVar(&fileFormat, "format", "split_{COUNT_INDEX}.txt", "Split filename format (used for ordering; required for directory input)")
	cmd.Flags().StringVar(&outPath, "out", "", "Output file path (default: auto-generated meaningful name)")

	cmd.Flags().BoolVar(&decrypt, "decrypt", false, "Decrypt each split file before joining (AES-CFB base64)")
	cmd.Flags().StringVar(&decryptionKey, "key", "", "Decryption key (16/24/32 bytes)")
	cmd.Flags().StringVar(&decryptionKeyEnv, "key-env", "PAPERCLI_JOIN_KEY", "Env var name for decryption key")
	cmd.Flags().BoolVar(&validate12Words, "validate-12w", false, "Validate joined plaintext: each non-empty line must have exactly 12 words")

	return cmd
}

func resolveJoinPath(input, workDir string) (string, error) {
	if strings.TrimSpace(input) == "" {
		return "", fmt.Errorf("input path required")
	}
	// If user provided an absolute path, use it.
	if filepath.IsAbs(input) {
		if _, err := os.Stat(input); err != nil {
			return "", fmt.Errorf("input not found: %s: %w", input, err)
		}
		return input, nil
	}
	// Prefer existing path relative to current working directory.
	if _, err := os.Stat(input); err == nil {
		return input, nil
	}
	// If config workDir exists, try workDir/<input>.
	if strings.TrimSpace(workDir) != "" {
		p := filepath.Join(workDir, input)
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
	}
	return "", fmt.Errorf("input not found: %s", input)
}

func orderJoinInputs(paths []string, fileFormat string) ([]string, error) {
	// If fileFormat is provided and contains {COUNT_INDEX}, sort numerically by the extracted index
	// (prevents lexicographic issues like 1,10,2).
	if strings.TrimSpace(fileFormat) == "" || !strings.Contains(fileFormat, "{COUNT_INDEX}") {
		return paths, nil
	}
	prefix, suffix, err := splitFormat(fileFormat)
	if err != nil {
		return nil, err
	}
	type part struct {
		path  string
		index int
	}
	parts := make([]part, 0, len(paths))
	seen := map[int]string{}
	for _, p := range paths {
		name := filepath.Base(p)
		idx, ok := parseIndexFromName(name, prefix, suffix)
		if !ok {
			// If any file doesn't match, fall back to provided order.
			return paths, nil
		}
		if prev, exists := seen[idx]; exists {
			return nil, fmt.Errorf("duplicate part index %d: %s and %s", idx, prev, p)
		}
		seen[idx] = p
		parts = append(parts, part{path: p, index: idx})
	}
	sort.Slice(parts, func(i, j int) bool { return parts[i].index < parts[j].index })
	for i := 0; i < len(parts); i++ {
		want := i + 1
		if parts[i].index != want {
			return nil, fmt.Errorf("missing part index %d (found %d)", want, parts[i].index)
		}
	}
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		out = append(out, p.path)
	}
	return out, nil
}

func splitFormat(fileFormat string) (prefix, suffix string, err error) {
	const token = "{COUNT_INDEX}"
	before, after, found := strings.Cut(fileFormat, token)
	if !found {
		return "", "", fmt.Errorf("--format must contain %s", token)
	}
	if strings.Contains(after, token) {
		return "", "", fmt.Errorf("--format must contain %s only once", token)
	}
	return before, after, nil
}

func parseIndexFromName(name, prefix, suffix string) (int, bool) {
	if !strings.HasPrefix(name, prefix) || !strings.HasSuffix(name, suffix) {
		return 0, false
	}
	mid := strings.TrimSuffix(strings.TrimPrefix(name, prefix), suffix)
	if mid == "" || strings.TrimSpace(mid) != mid {
		return 0, false
	}
	idx, err := strconv.Atoi(mid)
	if err != nil || idx < 1 {
		return 0, false
	}
	return idx, true
}

func defaultJoinedOutPathFromFirst(firstPath string) (string, error) {
	dir := filepath.Dir(firstPath)
	base := strings.TrimSuffix(filepath.Base(firstPath), filepath.Ext(firstPath))
	// Drop a common trailing _<digits> or -<digits> if present.
	for _, sep := range []string{"_", "-"} {
		if i := strings.LastIndex(base, sep); i != -1 {
			suf := base[i+1:]
			if suf != "" {
				if n, err := strconv.Atoi(suf); err == nil && n >= 1 {
					base = base[:i]
					break
				}
			}
		}
	}
	base = strings.TrimRight(base, "_- .")
	if base == "" {
		base = "output"
	}
	ext := filepath.Ext(firstPath)
	if ext == "" {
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
	for i := 2; i < 10_000; i++ {
		p2 := filepath.Join(dir, fmt.Sprintf("joined_%s_%d%s", base, i, ext))
		if _, err := os.Stat(p2); os.IsNotExist(err) {
			return p2, nil
		}
	}
	return "", fmt.Errorf("unable to choose output path in dir: %s", dir)
}
