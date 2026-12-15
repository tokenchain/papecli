package internal

import (
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"strings"

	ocr "github.com/getcharzp/go-ocr"
)

func newOCREngineFromConfig(cfg OCRConfig) (*ocr.PaddleOcrEngine, error) {
	if strings.TrimSpace(cfg.OnnxLibPath) == "" ||
		strings.TrimSpace(cfg.DetModel) == "" ||
		strings.TrimSpace(cfg.RecModel) == "" ||
		strings.TrimSpace(cfg.DictPath) == "" {
		return nil, fmt.Errorf("OCR config incomplete (need ocr.onnxLibPath, ocr.detModel, ocr.recModel, ocr.dictPath)")
	}
	// Ensure paths exist to fail fast with a clear message.
	for label, p := range map[string]string{
		"onnx runtime library": cfg.OnnxLibPath,
		"det model":            cfg.DetModel,
		"rec model":            cfg.RecModel,
		"dict":                 cfg.DictPath,
	} {
		if _, err := os.Stat(p); err != nil {
			return nil, fmt.Errorf("OCR %s not found at %s: %w", label, p, err)
		}
	}

	ocrCfg := ocr.Config{
		OnnxRuntimeLibPath: cfg.OnnxLibPath,
		DetModelPath:       cfg.DetModel,
		RecModelPath:       cfg.RecModel,
		DictPath:           cfg.DictPath,

		// Keep scrape OCR settings simple (same defaults as `papercli ocr`).
		UseCuda:             false,
		NumThreads:          0,
		DetMaxSideLen:       960,
		DetOutsideExpandPix: 10,
		RecHeight:           48,
		RecModelNumClasses:  18385,
		HeatmapThreshold:    0.3,
	}

	return ocr.NewPaddleOcrEngine(ocrCfg)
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

func ocrResultsToText(results []ocr.RecResult) string {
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
