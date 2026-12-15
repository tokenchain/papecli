package cli

import (
	"bytes"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	ocr "github.com/getcharzp/go-ocr"
	"github.com/morpheum-labs/purewalletcli/internal"
	"github.com/spf13/cobra"
)

func ocrCmd() *cobra.Command {
	var (
		useCuda            bool
		numThreads         int
		detMaxSideLen      int
		detExpandPix       int
		recHeight          int
		recModelNumClasses int64
		heatmapThreshold   float32

		outPath     string
		outPathFile string
		appendPath  string
	)

	cmd := &cobra.Command{
		Use:   "ocr <image-path-or-url>",
		Short: "Run OCR on a local image path or a PNG/JPG URL",
		Args:  cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			appCfg, cfgPath, err := internal.LoadConfigFromResolvedPath()
			if err != nil {
				// As requested: if config missing, ask user to set it up before running OCR.
				if err == internal.ErrConfigNotFound {
					suggest := cfgPath
					if suggest == "" {
						_, suggest = internal.ResolveConfigPath()
					}
					fmt.Fprintln(os.Stderr, "papercli OCR requires a config.json with a default workDir + OCR model paths.")
					fmt.Fprintln(os.Stderr, "Set an explicit config path via env:", internal.ConfigEnvVar+"=/path/to/config.json")
					if suggest != "" {
						fmt.Fprintln(os.Stderr, "Or create config at:", suggest)
					}
					fmt.Fprintln(os.Stderr, "Example config.json:")
					fmt.Fprintln(os.Stderr, internal.SampleConfigJSON())
					return err
				}
				return err
			}
			if strings.TrimSpace(appCfg.WorkDir) == "" {
				return fmt.Errorf("config missing workDir")
			}

			if err := requireFile(appCfg.OCR.OnnxLibPath, "onnx runtime library"); err != nil {
				return err
			}
			if err := requireFile(appCfg.OCR.DetModel, "det model"); err != nil {
				return err
			}
			if err := requireFile(appCfg.OCR.RecModel, "rec model"); err != nil {
				return err
			}
			if err := requireFile(appCfg.OCR.DictPath, "dict"); err != nil {
				return err
			}

			img, err := loadImagePathOrURL(args[0])
			if err != nil {
				return err
			}

			ocrCfg := ocr.Config{
				OnnxRuntimeLibPath:  appCfg.OCR.OnnxLibPath,
				DetModelPath:        appCfg.OCR.DetModel,
				RecModelPath:        appCfg.OCR.RecModel,
				DictPath:            appCfg.OCR.DictPath,
				UseCuda:             useCuda,
				NumThreads:          numThreads,
				DetMaxSideLen:       detMaxSideLen,
				DetOutsideExpandPix: detExpandPix,
				RecHeight:           recHeight,
				RecModelNumClasses:  recModelNumClasses,
				HeatmapThreshold:    heatmapThreshold,
			}

			engine, err := ocr.NewPaddleOcrEngine(ocrCfg)
			if err != nil {
				return err
			}
			defer engine.Destroy()

			results, err := engine.RunOCR(img)
			if err != nil {
				return err
			}

			text := resultsToText(results)

			// Determine output file path. Default: <workDir>/ocr/<input-basename>.txt
			finalOut := strings.TrimSpace(outPath)
			if finalOut == "" {
				finalOut = strings.TrimSpace(outPathFile)
			}
			if finalOut == "" {
				base := deriveOutBaseName(args[0])
				finalOut = filepath.Join(appCfg.WorkDir, "ocr", base+".txt")
			}
			if err := ensureTxtPath(finalOut, "--out"); err != nil {
				return err
			}
			if err := os.MkdirAll(filepath.Dir(finalOut), 0o755); err != nil {
				return fmt.Errorf("create output dir: %w", err)
			}
			if err := os.WriteFile(finalOut, []byte(text), 0o600); err != nil {
				return fmt.Errorf("write %s: %w", finalOut, err)
			}

			if strings.TrimSpace(appendPath) != "" && strings.TrimSpace(text) != "" {
				if err := ensureTxtPath(appendPath, "--append"); err != nil {
					return err
				}
				if err := os.MkdirAll(filepath.Dir(appendPath), 0o755); err != nil {
					return fmt.Errorf("create append dir: %w", err)
				}
				f, err := os.OpenFile(appendPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
				if err != nil {
					return fmt.Errorf("open append file %s: %w", appendPath, err)
				}
				defer f.Close()
				if _, err := f.WriteString(text); err != nil {
					return fmt.Errorf("append %s: %w", appendPath, err)
				}
			}

			// Keep stdout clean (requested: output goes to file), but do confirm where it wrote.
			fmt.Fprintf(os.Stdout, "written=%s\n", finalOut)
			return nil
		},
	}

	cmd.Flags().BoolVar(&useCuda, "cuda", false, "Enable CUDA (if supported by your onnxruntime build)")
	cmd.Flags().IntVar(&numThreads, "threads", 0, "ONNX runtime threads (0 = default)")
	cmd.Flags().IntVar(&detMaxSideLen, "det-max-side-len", 960, "Detection preproc max side length")
	cmd.Flags().IntVar(&detExpandPix, "det-expand", 10, "Detection box expand pixels")
	cmd.Flags().IntVar(&recHeight, "rec-height", 48, "Recognition preproc height")
	cmd.Flags().Int64Var(&recModelNumClasses, "rec-num-classes", 18385, "Recognition model num classes")
	cmd.Flags().Float32Var(&heatmapThreshold, "threshold", 0.3, "Detection heatmap threshold")

	cmd.Flags().StringVarP(&outPath, "out", "o", "", "Write OCR text to this .txt file (default: <workDir>/ocr/<input>.txt)")
	cmd.Flags().StringVar(&outPathFile, "file", "", "Alias for --out (write OCR text to this .txt file)")
	cmd.Flags().StringVar(&appendPath, "append", "", "Append OCR text to this .txt file if any text was found")
	return cmd
}

func loadImagePathOrURL(pathOrURL string) (image.Image, error) {
	if strings.HasPrefix(pathOrURL, "http://") || strings.HasPrefix(pathOrURL, "https://") {
		return loadImageFromURL(pathOrURL)
	}
	return loadImageFromFile(pathOrURL)
}

func loadImageFromFile(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	img, _, err := image.Decode(f)
	if err != nil {
		return nil, fmt.Errorf("decode image %s: %w", path, err)
	}
	return img, nil
}

func loadImageFromURL(url string) (image.Image, error) {
	client := &http.Client{Timeout: 45 * time.Second}
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "papercli/ocr")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("fetch %s: HTTP %d", url, resp.StatusCode)
	}

	const maxBytes = 25 << 20 // 25 MiB
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBytes))
	if err != nil {
		return nil, err
	}
	img, _, err := image.Decode(bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("decode image from url %s: %w", url, err)
	}
	return img, nil
}

func flagOrEnv(c *cobra.Command, flagName, currentValue, envName string) string {
	// If the user explicitly set the flag, respect it.
	if c.Flags().Changed(flagName) {
		return currentValue
	}
	if v := strings.TrimSpace(os.Getenv(envName)); v != "" {
		return v
	}
	return currentValue
}

func requireFile(path, label string) error {
	if strings.TrimSpace(path) == "" {
		return fmt.Errorf("%s path is required", label)
	}
	if _, err := os.Stat(path); err != nil {
		return fmt.Errorf("%s not found at %s: %w", label, path, err)
	}
	return nil
}

func ensureTxtPath(path, flagLabel string) error {
	p := strings.TrimSpace(path)
	if p == "" {
		return nil
	}
	if strings.ToLower(filepath.Ext(p)) != ".txt" {
		return fmt.Errorf("%s must be a .txt file path", flagLabel)
	}
	return nil
}

func deriveOutBaseName(input string) string {
	// For URLs, use last path segment if available; otherwise fallback to a timestamp.
	if strings.HasPrefix(input, "http://") || strings.HasPrefix(input, "https://") {
		u := strings.SplitN(input, "?", 2)[0]
		base := filepath.Base(u)
		base = strings.TrimSpace(base)
		base = strings.TrimSuffix(base, filepath.Ext(base))
		if base != "" && base != "." && base != "/" {
			return base
		}
		return time.Now().UTC().Format("20060102_150405")
	}
	base := filepath.Base(input)
	base = strings.TrimSuffix(base, filepath.Ext(base))
	if base == "" || base == "." || base == "/" {
		return time.Now().UTC().Format("20060102_150405")
	}
	return base
}

func resultsToText(results []ocr.RecResult) string {
	// Output is a plain .txt: one line per recognized snippet.
	var lines []string
	for _, r := range results {
		t := strings.TrimSpace(r.Text)
		if t == "" {
			continue
		}
		lines = append(lines, t)
	}
	if len(lines) == 0 {
		return ""
	}
	return strings.Join(lines, "\n") + "\n"
}
