package internal

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ConfigEnvVar points to an explicit config.json path.
const ConfigEnvVar = "PAPERCLI_CONFIG"

var ErrConfigNotFound = errors.New("papercli config.json not found")

// Config is the top-level papercli configuration file schema.
type Config struct {
	// WorkDir is the default working directory for commands that write files.
	WorkDir string `json:"workDir"`

	OCR OCRConfig `json:"ocr"`

	Arkham ArkhamConfig `json:"arkham"`

	// Scans holds API configuration for Etherscan-like explorers (etherscan, polygonscan, bscscan, arbiscan, ...).
	// Keyed by provider name (e.g. "etherscan").
	Scans map[string]ScanAPIConfig `json:"scans"`

	// RPC holds JSON-RPC endpoints for chains (e.g. solana mainnet).
	RPC RPCConfig `json:"rpc"`
}

type OCRConfig struct {
	OnnxLibPath string `json:"onnxLibPath"`
	DetModel    string `json:"detModel"`
	RecModel    string `json:"recModel"`
	DictPath    string `json:"dictPath"`
}

type ArkhamConfig struct {
	// APIKey is the Arkham Intel API key used as the `API-Key` request header.
	APIKey string `json:"apiKey"`
	// BaseURL overrides the default Arkham API base URL (usually https://api.arkm.com).
	BaseURL string `json:"baseURL"`
}

type ScanAPIConfig struct {
	// BaseURL is the API base URL, typically ending with "/api".
	BaseURL string `json:"baseURL"`
	// APIKey is the provider API key.
	APIKey string `json:"apiKey"`
}

type RPCConfig struct {
	Solana RPCURLConfig `json:"solana"`

	// EVM holds optional RPC endpoints keyed by chain name (e.g. "ethereum", "polygon", "bsc", "arbitrum").
	EVM map[string]RPCURLConfig `json:"evm"`
}

type RPCURLConfig struct {
	URL string `json:"url"`
}

// ResolveConfigPath returns an existing config.json path, or a suggested default path if not found.
func ResolveConfigPath() (path string, suggested string) {
	if p := strings.TrimSpace(os.Getenv(ConfigEnvVar)); p != "" {
		return p, ""
	}
	// Local project config (if present)
	if _, err := os.Stat("config.json"); err == nil {
		return "config.json", ""
	}
	// User config
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		p := filepath.Join(home, ".papercli", "config.json")
		if _, err := os.Stat(p); err == nil {
			return p, ""
		}
		return "", p
	}
	return "", "config.json"
}

func LoadConfigFromResolvedPath() (*Config, string, error) {
	path, suggested := ResolveConfigPath()
	if strings.TrimSpace(path) == "" {
		return nil, suggested, ErrConfigNotFound
	}
	cfg, err := LoadConfig(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			// If user explicitly set env var to a non-existing path, keep the path for messaging.
			return nil, path, ErrConfigNotFound
		}
		return nil, path, err
	}
	return cfg, path, nil
}

func LoadConfig(path string) (*Config, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cfg Config
	if err := json.Unmarshal(b, &cfg); err != nil {
		return nil, fmt.Errorf("parse config %s: %w", path, err)
	}
	cfg.WorkDir = strings.TrimSpace(cfg.WorkDir)
	cfg.OCR.OnnxLibPath = strings.TrimSpace(cfg.OCR.OnnxLibPath)
	cfg.OCR.DetModel = strings.TrimSpace(cfg.OCR.DetModel)
	cfg.OCR.RecModel = strings.TrimSpace(cfg.OCR.RecModel)
	cfg.OCR.DictPath = strings.TrimSpace(cfg.OCR.DictPath)
	cfg.Arkham.APIKey = strings.TrimSpace(cfg.Arkham.APIKey)
	cfg.Arkham.BaseURL = strings.TrimSpace(cfg.Arkham.BaseURL)

	if cfg.Scans != nil {
		normalized := make(map[string]ScanAPIConfig, len(cfg.Scans))
		for k, v := range cfg.Scans {
			k = strings.TrimSpace(k)
			v.BaseURL = strings.TrimSpace(v.BaseURL)
			v.APIKey = strings.TrimSpace(v.APIKey)
			if k != "" {
				normalized[k] = v
			}
		}
		cfg.Scans = normalized
	}
	cfg.RPC.Solana.URL = strings.TrimSpace(cfg.RPC.Solana.URL)
	if cfg.RPC.EVM != nil {
		normalizedEVM := make(map[string]RPCURLConfig, len(cfg.RPC.EVM))
		for k, v := range cfg.RPC.EVM {
			k = strings.TrimSpace(k)
			v.URL = strings.TrimSpace(v.URL)
			if k != "" {
				normalizedEVM[k] = v
			}
		}
		cfg.RPC.EVM = normalizedEVM
	}
	return &cfg, nil
}

// SampleConfigJSON returns a minimal config.json example to print to users.
func SampleConfigJSON() string {
	return `{
  "workDir": "./data",
  "ocr": {
    "onnxLibPath": "./lib/onnxruntime_arm64.dylib",
    "detModel": "./paddle_weights/det.onnx",
    "recModel": "./paddle_weights/rec.onnx",
    "dictPath": "./paddle_weights/dict.txt"
  },
  "arkham": {
    "apiKey": "YOUR_ARKHAM_API_KEY",
    "baseURL": "https://api.arkm.com"
  },
  "scans": {
    "etherscan": { "baseURL": "https://api.etherscan.io/api", "apiKey": "YOUR_ETHERSCAN_API_KEY" },
    "polygonscan": { "baseURL": "https://api.polygonscan.com/api", "apiKey": "YOUR_POLYGONSCAN_API_KEY" },
    "bscscan": { "baseURL": "https://api.bscscan.com/api", "apiKey": "YOUR_BSCSCAN_API_KEY" },
    "arbiscan": { "baseURL": "https://api.arbiscan.io/api", "apiKey": "YOUR_ARBISCAN_API_KEY" }
  },
  "rpc": {
    "solana": { "url": "https://api.mainnet-beta.solana.com" },
    "evm": {
      "ethereum": { "url": "https://YOUR_ETH_RPC" },
      "polygon": { "url": "https://YOUR_POLYGON_RPC" },
      "bsc": { "url": "https://YOUR_BSC_RPC" },
      "arbitrum": { "url": "https://YOUR_ARBITRUM_RPC" }
    }
  }
}`
}
