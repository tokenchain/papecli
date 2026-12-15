// Package mcpserver exposes papercli commands as Model Context Protocol tools.
package mcpserver

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
	mcpsdk "github.com/mark3labs/mcp-go/server"
)

// Version is the reported MCP server version.
const Version = "1.0.0"

// Config configures the MCP server.
type Config struct {
	Runner *Runner
}

// Server bundles the MCP server with its CLI runner.
type Server struct {
	runner *Runner
	mcp    *mcpsdk.MCPServer
}

// New creates and registers all papercli MCP tools.
func New(cfg Config) *Server {
	if cfg.Runner == nil {
		cfg.Runner = NewRunner("", "")
	}
	s := &Server{runner: cfg.Runner}
	s.mcp = mcpsdk.NewMCPServer(
		"papercli",
		Version,
		mcpsdk.WithToolCapabilities(true),
		mcpsdk.WithInstructions(
			"papercli MCP wraps the local papercli CLI (mnemonics/wallets, secret scanning, OCR, file split/join, stego, Arkham API, address tracking). "+
				"Every tool invokes the matching papercli command and returns its stdout/stderr plus any written file paths. "+
				"Prefer passing file paths (the `file` / `input_file` arguments) over inline mnemonics, private keys and passwords to limit secret exposure. "+
				"Private keys are hidden by default; set show_private_key=true only when the user explicitly asks for them. "+
				"Secret-bearing tool output should not be echoed back to the user unless requested.",
		),
	)
	s.registerTools()
	return s
}

// MCP returns the underlying MCP server for stdio or HTTP transports.
func (s *Server) MCP() *mcpsdk.MCPServer { return s.mcp }

// --- argument parsing helpers -------------------------------------------------

func optString(m map[string]any, key string) (string, bool) {
	v, ok := m[key]
	if !ok || v == nil {
		return "", false
	}
	s, ok := v.(string)
	if !ok {
		return fmt.Sprint(v), true
	}
	return s, true
}

func optInt(m map[string]any, key string) (int64, bool) {
	v, ok := m[key]
	if !ok || v == nil {
		return 0, false
	}
	switch n := v.(type) {
	case float64:
		return int64(n), true
	case float32:
		return int64(n), true
	case int:
		return int64(n), true
	case int64:
		return n, true
	case json.Number:
		if i, err := n.Int64(); err == nil {
			return i, true
		}
		if f, err := n.Float64(); err == nil {
			return int64(f), true
		}
	case string:
		if i, err := strconv.ParseInt(strings.TrimSpace(n), 10, 64); err == nil {
			return i, true
		}
	}
	return 0, false
}

func optFloat(m map[string]any, key string) (float64, bool) {
	v, ok := m[key]
	if !ok || v == nil {
		return 0, false
	}
	switch n := v.(type) {
	case float64:
		return n, true
	case float32:
		return float64(n), true
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	case json.Number:
		if f, err := n.Float64(); err == nil {
			return f, true
		}
	case string:
		if f, err := strconv.ParseFloat(strings.TrimSpace(n), 64); err == nil {
			return f, true
		}
	}
	return 0, false
}

func optBool(m map[string]any, key string) (bool, bool) {
	v, ok := m[key]
	if !ok || v == nil {
		return false, false
	}
	switch b := v.(type) {
	case bool:
		return b, true
	case string:
		if p, err := strconv.ParseBool(strings.TrimSpace(b)); err == nil {
			return p, true
		}
	}
	return false, false
}

func optStringSlice(m map[string]any, key string) []string {
	v, ok := m[key]
	if !ok || v == nil {
		return nil
	}
	switch t := v.(type) {
	case []string:
		return t
	case []any:
		out := make([]string, 0, len(t))
		for _, item := range t {
			if item == nil {
				continue
			}
			out = append(out, fmt.Sprint(item))
		}
		return out
	}
	return nil
}

func optObject(m map[string]any, key string) map[string]any {
	v, ok := m[key]
	if !ok || v == nil {
		return nil
	}
	switch t := v.(type) {
	case map[string]any:
		return t
	case string:
		var out map[string]any
		if err := json.Unmarshal([]byte(t), &out); err == nil {
			return out
		}
	}
	return nil
}

// argBuilder builds a papercli argument vector. Flags always use the
// --name=value form, and positional arguments are placed after "--".
type argBuilder struct {
	parts []string
	flags []string
	pos   []string
}

func newArgs(prefix ...string) *argBuilder {
	return &argBuilder{parts: append([]string(nil), prefix...)}
}

func (b *argBuilder) str(flag, value string) {
	if value != "" {
		b.flags = append(b.flags, "--"+flag+"="+value)
	}
}

func (b *argBuilder) strAlways(flag, value string) {
	if value != "" {
		b.str(flag, value)
	}
}

func (b *argBuilder) boolean(flag string, value bool) {
	b.flags = append(b.flags, "--"+flag+"="+strconv.FormatBool(value))
}

func (b *argBuilder) integer(flag string, value int64) {
	b.flags = append(b.flags, "--"+flag+"="+strconv.FormatInt(value, 10))
}

func (b *argBuilder) floating(flag string, value float64) {
	b.flags = append(b.flags, "--"+flag+"="+strconv.FormatFloat(value, 'g', -1, 64))
}

// passBool passes the flag only when the request provided it.
func (b *argBuilder) passBool(m map[string]any, argName, flag string) {
	if v, ok := optBool(m, argName); ok {
		b.boolean(flag, v)
	}
}

// passInt passes the flag only when the request provided it.
func (b *argBuilder) passInt(m map[string]any, argName, flag string) {
	if v, ok := optInt(m, argName); ok {
		b.integer(flag, v)
	}
}

// passFloat passes the flag only when the request provided it.
func (b *argBuilder) passFloat(m map[string]any, argName, flag string) {
	if v, ok := optFloat(m, argName); ok {
		b.floating(flag, v)
	}
}

// passString passes the flag only when the request provided a non-empty value.
func (b *argBuilder) passString(m map[string]any, argName, flag string) {
	if v, ok := optString(m, argName); ok && v != "" {
		b.str(flag, v)
	}
}

func (b *argBuilder) arg(values ...string) {
	for _, v := range values {
		if v != "" {
			b.pos = append(b.pos, v)
		}
	}
}

func (b *argBuilder) build() []string {
	out := append([]string(nil), b.parts...)
	out = append(out, b.flags...)
	if len(b.pos) > 0 {
		out = append(out, "--")
		out = append(out, b.pos...)
	}
	return out
}

// errorResult builds an MCP tool error result.
func errorResult(msg string) *mcp.CallToolResult {
	return mcp.NewToolResultError(msg)
}

// run invokes papercli and converts its output into an MCP tool result.
func (s *Server) run(ctx context.Context, args []string) (*mcp.CallToolResult, error) {
	stdout, stderr, err := s.runner.Run(ctx, args)
	if err != nil {
		var b strings.Builder
		fmt.Fprintf(&b, "papercli failed: %v", err)
		if stderr = strings.TrimSpace(stderr); stderr != "" {
			b.WriteString("\nstderr:\n")
			b.WriteString(stderr)
		}
		if stdout = strings.TrimSpace(stdout); stdout != "" {
			b.WriteString("\nstdout:\n")
			b.WriteString(stdout)
		}
		return mcp.NewToolResultError(b.String()), nil
	}

	var b strings.Builder
	if strings.TrimSpace(stdout) != "" {
		b.WriteString(strings.TrimRight(stdout, "\n"))
	}
	if strings.TrimSpace(stderr) != "" {
		if b.Len() > 0 {
			b.WriteString("\n")
		}
		b.WriteString(strings.TrimRight(stderr, "\n"))
	}
	if b.Len() == 0 {
		return mcp.NewToolResultText("ok (no output)"), nil
	}
	return mcp.NewToolResultText(b.String()), nil
}

func (s *Server) handleVersion(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return s.run(ctx, []string{"version"})
}

// --- mnemonic tools -----------------------------------------------------------

func (s *Server) handleMnemonicGenerate(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	m := request.GetArguments()
	b := newArgs("mnemonic", "generate")
	b.passInt(m, "words", "words")
	b.passBool(m, "random_length", "random-length")
	b.passString(m, "passphrase", "passphrase")
	b.passString(m, "out", "out")
	return s.run(ctx, b.build())
}

func (s *Server) handleMnemonicValidate(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	m := request.GetArguments()
	b := newArgs("mnemonic", "validate")
	phrase, _ := optString(m, "mnemonic")
	file, _ := optString(m, "file")
	if phrase == "" && file == "" {
		return errorResult("either mnemonic or file is required"), nil
	}
	b.str("mnemonic", phrase)
	b.str("file", file)
	return s.run(ctx, b.build())
}

func (s *Server) handleMnemonicInfo(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	m := request.GetArguments()
	b := newArgs("mnemonic", "info")
	phrase, _ := optString(m, "mnemonic")
	file, _ := optString(m, "file")
	if phrase == "" && file == "" {
		return errorResult("either mnemonic or file is required"), nil
	}
	b.str("mnemonic", phrase)
	b.str("file", file)
	return s.run(ctx, b.build())
}

func (s *Server) handleMnemonicCount(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	m := request.GetArguments()
	file, _ := optString(m, "file")
	if file == "" {
		return errorResult("file is required"), nil
	}
	b := newArgs("mnemonic", "count")
	b.str("file", file)
	b.passBool(m, "show_invalid", "show-invalid")
	return s.run(ctx, b.build())
}

// --- wallet tools -------------------------------------------------------------

func (s *Server) handleWalletDerive(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	m := request.GetArguments()
	phrase, _ := optString(m, "mnemonic")
	file, _ := optString(m, "file")
	if phrase == "" && file == "" {
		return errorResult("either mnemonic or file is required"), nil
	}
	b := newArgs("wallet", "derive")
	b.passString(m, "chain", "chain")
	b.passInt(m, "index", "index")
	b.str("mnemonic", phrase)
	b.str("file", file)
	b.boolean("show-private-key", boolOr(m, "show_private_key", false))
	return s.run(ctx, b.build())
}

func (s *Server) handleWalletDeriveList(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	m := request.GetArguments()
	phrase, _ := optString(m, "mnemonic")
	file, _ := optString(m, "file")
	if phrase == "" && file == "" {
		return errorResult("either mnemonic or file is required"), nil
	}
	b := newArgs("wallet", "derive", "list")
	b.passString(m, "chain", "chain")
	b.passInt(m, "start", "start")
	b.passInt(m, "count", "count")
	b.str("mnemonic", phrase)
	b.str("file", file)
	b.boolean("show-private-key", boolOr(m, "show_private_key", false))
	return s.run(ctx, b.build())
}

func (s *Server) handleWalletRole(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	m := request.GetArguments()
	phrase, _ := optString(m, "mnemonic")
	file, _ := optString(m, "file")
	if phrase == "" && file == "" {
		return errorResult("either mnemonic or file is required"), nil
	}
	b := newArgs("wallet", "role")
	b.passString(m, "role", "role")
	b.passInt(m, "rotation", "rotation")
	b.str("mnemonic", phrase)
	b.str("file", file)
	b.boolean("show-private-key", boolOr(m, "show_private_key", false))
	return s.run(ctx, b.build())
}

func (s *Server) handleWalletMnemonicImport(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	m := request.GetArguments()
	b := newArgs("wallet", "mnemonic", "import")
	b.passString(m, "mnemonic", "mnemonic")
	b.passString(m, "file", "file")
	b.passString(m, "encrypt_to", "encrypt-to")
	b.passString(m, "password", "password")
	b.passString(m, "password_env", "password-env")
	return s.run(ctx, b.build())
}

func (s *Server) handleWalletMnemonicExport(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	m := request.GetArguments()
	fromFile, _ := optString(m, "from_file")
	if fromFile == "" {
		return errorResult("from_file is required"), nil
	}
	b := newArgs("wallet", "mnemonic", "export")
	b.str("from-file", fromFile)
	b.passString(m, "out", "out")
	b.passString(m, "password", "password")
	b.passString(m, "password_env", "password-env")
	return s.run(ctx, b.build())
}

func (s *Server) handleWalletErcImport(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	m := request.GetArguments()
	b := newArgs("wallet", "erc", "import")
	b.passString(m, "mnemonic", "mnemonic")
	b.passString(m, "file", "file")
	b.passString(m, "private_key", "private-key")
	b.passInt(m, "index", "index")
	b.passString(m, "encrypt_to", "encrypt-to")
	b.passString(m, "password", "password")
	b.passString(m, "password_env", "password-env")
	return s.run(ctx, b.build())
}

func (s *Server) handleWalletErcExport(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	m := request.GetArguments()
	b := newArgs("wallet", "erc", "export")
	b.passString(m, "from_file", "from-file")
	b.passString(m, "private_key", "private-key")
	b.passString(m, "password", "password")
	b.passString(m, "password_env", "password-env")
	b.boolean("show-private-key", boolOr(m, "show_private_key", false))
	return s.run(ctx, b.build())
}

func (s *Server) handleWalletSolanaImport(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	m := request.GetArguments()
	key, _ := optString(m, "private_key")
	if key == "" {
		return errorResult("private_key is required"), nil
	}
	b := newArgs("wallet", "solana", "import")
	b.str("private-key", key)
	b.passString(m, "encrypt_to", "encrypt-to")
	b.passString(m, "password", "password")
	b.passString(m, "password_env", "password-env")
	return s.run(ctx, b.build())
}

func (s *Server) handleWalletSolanaExport(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	m := request.GetArguments()
	b := newArgs("wallet", "solana", "export")
	b.passString(m, "from_file", "from-file")
	b.passString(m, "private_key", "private-key")
	b.passString(m, "format", "format")
	b.passString(m, "password", "password")
	b.passString(m, "password_env", "password-env")
	b.boolean("show-private-key", boolOr(m, "show_private_key", false))
	return s.run(ctx, b.build())
}

func boolOr(m map[string]any, key string, fallback bool) bool {
	if v, ok := optBool(m, key); ok {
		return v
	}
	return fallback
}

// --- split/join ---------------------------------------------------------------

func (s *Server) handleSplit(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	m := request.GetArguments()
	input, _ := optString(m, "input_file")
	if input == "" {
		return errorResult("input_file is required"), nil
	}
	b := newArgs("split")
	b.passInt(m, "lines", "lines")
	b.passString(m, "format", "format")
	b.passString(m, "out_dir", "out-dir")
	b.passBool(m, "encrypt", "encrypt")
	b.passString(m, "key", "key")
	b.passString(m, "key_env", "key-env")
	b.passBool(m, "validate_12w", "validate-12w")
	b.arg(input)
	return s.run(ctx, b.build())
}

func (s *Server) handleJoin(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	m := request.GetArguments()
	inputs := optStringSlice(m, "inputs")
	if len(inputs) == 0 {
		return errorResult("inputs is required and must contain at least one file or directory"), nil
	}
	b := newArgs("join")
	b.passString(m, "format", "format")
	b.passString(m, "out", "out")
	b.passBool(m, "decrypt", "decrypt")
	b.passString(m, "key", "key")
	b.passString(m, "key_env", "key-env")
	b.passBool(m, "validate_12w", "validate-12w")
	b.arg(inputs...)
	return s.run(ctx, b.build())
}

// --- OCR / scrape -------------------------------------------------------------

func (s *Server) handleOCR(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	m := request.GetArguments()
	input, _ := optString(m, "input")
	if input == "" {
		return errorResult("input is required (local image path or PNG/JPG URL)"), nil
	}
	b := newArgs("ocr")
	b.passString(m, "out", "out")
	b.passString(m, "append", "append")
	b.passInt(m, "det_expand", "det-expand")
	b.passInt(m, "det_max_side_len", "det-max-side-len")
	b.passInt(m, "rec_height", "rec-height")
	b.passFloat(m, "threshold", "threshold")
	b.passInt(m, "threads", "threads")
	b.passBool(m, "cuda", "cuda")
	b.arg(input)
	return s.run(ctx, b.build())
}

func (s *Server) handleScrape(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	m := request.GetArguments()
	inputs := optStringSlice(m, "inputs")
	if len(inputs) == 0 {
		return errorResult("inputs is required and must contain at least one text file, directory, or image"), nil
	}
	b := newArgs("scrape")
	b.passString(m, "out", "out")
	b.passString(m, "name", "name")
	b.passInt(m, "index", "index")
	b.passBool(m, "ocr", "ocr")
	b.passInt(m, "max_bytes", "max-bytes")
	b.passString(m, "timestamp", "timestamp")
	b.arg(inputs...)
	return s.run(ctx, b.build())
}

// --- Arkham -------------------------------------------------------------------

func (s *Server) addArkhamGlobalFlags(m map[string]any, b *argBuilder) {
	b.passString(m, "spec", "spec")
	b.passString(m, "base_url", "base-url")
	b.passString(m, "api_key", "api-key")
	b.passString(m, "timeout", "timeout")
}

func (s *Server) handleArkhamOps(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	m := request.GetArguments()
	b := newArgs("arkham", "ops")
	b.passString(m, "search", "search")
	b.passString(m, "tag", "tag")
	s.addArkhamGlobalFlags(m, b)
	return s.run(ctx, b.build())
}

func appendKeyValues(b *argBuilder, flag string, obj map[string]any) {
	if len(obj) == 0 {
		return
	}
	keys := make([]string, 0, len(obj))
	for k := range obj {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		v := obj[k]
		var sv string
		if v != nil {
			sv = fmt.Sprint(v)
		}
		b.flags = append(b.flags, "--"+flag+"="+k+"="+sv)
	}
}

func (s *Server) handleArkhamCall(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	m := request.GetArguments()
	opID, _ := optString(m, "operation_id")
	if opID == "" {
		return errorResult("operation_id is required"), nil
	}
	b := newArgs("arkham", "call")
	appendKeyValues(b, "arg", optObject(m, "args"))
	appendKeyValues(b, "path", optObject(m, "path"))
	appendKeyValues(b, "query", optObject(m, "query"))
	appendKeyValues(b, "header", optObject(m, "headers"))
	b.passString(m, "body", "body")
	b.passBool(m, "pretty", "pretty")
	b.passBool(m, "status", "status")
	s.addArkhamGlobalFlags(m, b)
	b.arg(opID)
	return s.run(ctx, b.build())
}

// --- tracking -----------------------------------------------------------------

func (s *Server) handleTrackEth(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	m := request.GetArguments()
	address, _ := optString(m, "address")
	if address == "" {
		return errorResult("address is required"), nil
	}
	b := newArgs("track", "eth")
	b.passString(m, "scan", "scan")
	b.passString(m, "api_key", "api-key")
	b.passString(m, "api_key_env", "api-key-env")
	b.passString(m, "base_url", "base-url")
	b.passBool(m, "txs", "txs")
	b.passBool(m, "erc20", "erc20")
	b.passBool(m, "balance", "balance")
	b.passBool(m, "json", "json")
	b.passBool(m, "pretty", "pretty")
	b.passInt(m, "limit", "limit")
	b.passString(m, "sort", "sort")
	b.passInt(m, "startblock", "startblock")
	b.passInt(m, "endblock", "endblock")
	b.passString(m, "timeout", "timeout")
	b.arg(address)
	return s.run(ctx, b.build())
}

func (s *Server) handleTrackSol(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	m := request.GetArguments()
	address, _ := optString(m, "address")
	if address == "" {
		return errorResult("address is required"), nil
	}
	b := newArgs("track", "sol")
	b.passBool(m, "balance", "balance")
	b.passBool(m, "signatures", "signatures")
	b.passBool(m, "tokens", "tokens")
	b.passInt(m, "limit", "limit")
	b.passString(m, "rpc", "rpc")
	b.passBool(m, "json", "json")
	b.passBool(m, "pretty", "pretty")
	b.passString(m, "timeout", "timeout")
	b.arg(address)
	return s.run(ctx, b.build())
}

func (s *Server) handleTrackPortfolio(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	m := request.GetArguments()
	ethAddrs := optStringSlice(m, "eth")
	solAddrs := optStringSlice(m, "sol")
	if len(ethAddrs) == 0 && len(solAddrs) == 0 {
		return errorResult("at least one eth or sol address is required"), nil
	}
	b := newArgs("track", "portfolio")
	for _, a := range ethAddrs {
		b.flags = append(b.flags, "--eth="+a)
	}
	for _, a := range solAddrs {
		b.flags = append(b.flags, "--sol="+a)
	}
	b.passString(m, "scan", "scan")
	b.passString(m, "api_key", "api-key")
	b.passString(m, "api_key_env", "api-key-env")
	b.passString(m, "base_url", "base-url")
	b.passString(m, "sol_rpc", "sol-rpc")
	b.passBool(m, "json", "json")
	b.passBool(m, "pretty", "pretty")
	b.passString(m, "timeout", "timeout")
	return s.run(ctx, b.build())
}

// --- stego --------------------------------------------------------------------

func (s *Server) handleStegoEncode(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	m := request.GetArguments()
	input, _ := optString(m, "input")
	if input == "" {
		return errorResult("input is required (carrier image path)"), nil
	}
	b := newArgs("stego", "encode")
	b.str("input", input)
	b.passString(m, "output", "output")
	b.passString(m, "message_file", "message")
	b.passString(m, "message_str", "message-str")
	b.passString(m, "mnemonic_file", "mnemonic-file")
	b.passBool(m, "encrypt", "encrypt")
	b.passString(m, "key", "key")
	b.passString(m, "password", "password")
	b.passString(m, "password_env", "password-env")
	return s.run(ctx, b.build())
}

func (s *Server) handleStegoDecode(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	m := request.GetArguments()
	input, _ := optString(m, "input")
	if input == "" {
		return errorResult("input is required (stego image path)"), nil
	}
	b := newArgs("stego", "decode")
	b.str("input", input)
	b.passString(m, "output", "output")
	b.passBool(m, "decrypt", "decrypt")
	b.passString(m, "key", "key")
	b.passString(m, "password", "password")
	b.passString(m, "password_env", "password-env")
	b.passBool(m, "validate_12w", "validate-12w")
	return s.run(ctx, b.build())
}

// --- registration -------------------------------------------------------------

func (s *Server) registerTools() {
	s.mcp.AddTool(mcp.NewTool("version",
		mcp.WithDescription("Show the papercli version and current commit."),
		mcp.WithReadOnlyHintAnnotation(true),
		mcp.WithDestructiveHintAnnotation(false),
		mcp.WithIdempotentHintAnnotation(true),
		mcp.WithOpenWorldHintAnnotation(false),
	), s.handleVersion)

	s.mcp.AddTool(mcp.NewTool("mnemonic_generate",
		mcp.WithDescription("Generate a BIP-39 mnemonic phrase (prints to stdout, or writes to `out` when provided)."),
		mcp.WithInteger("words",
			mcp.Description("Word count: 12, 15, 18, 21, or 24. Defaults to 12."),
			mcp.DefaultNumber(12),
		),
		mcp.WithBoolean("random_length",
			mcp.Description("Use a random valid length instead of `words`. Defaults to false."),
		),
		mcp.WithString("passphrase",
			mcp.Description("Optional BIP-39 passphrase; seed derived but not printed."),
		),
		mcp.WithString("out",
			mcp.Description("Optional file path to write the mnemonic to (mnemonic-only content)."),
		),
		mcp.WithReadOnlyHintAnnotation(false),
		mcp.WithDestructiveHintAnnotation(false),
		mcp.WithIdempotentHintAnnotation(false),
		mcp.WithOpenWorldHintAnnotation(false),
	), s.handleMnemonicGenerate)

	s.mcp.AddTool(mcp.NewTool("mnemonic_validate",
		mcp.WithDescription("Validate a BIP-39 mnemonic supplied inline or via a file."),
		mcp.WithString("mnemonic",
			mcp.Description("Mnemonic phrase. Prefer `file` to avoid exposing the phrase in tool calls."),
		),
		mcp.WithString("file",
			mcp.Description("Path to a file containing the mnemonic."),
		),
		mcp.WithReadOnlyHintAnnotation(true),
		mcp.WithDestructiveHintAnnotation(false),
		mcp.WithIdempotentHintAnnotation(true),
		mcp.WithOpenWorldHintAnnotation(false),
	), s.handleMnemonicValidate)

	s.mcp.AddTool(mcp.NewTool("mnemonic_info",
		mcp.WithDescription("Show word count and entropy bits for a BIP-39 mnemonic supplied inline or via a file."),
		mcp.WithString("mnemonic",
			mcp.Description("Mnemonic phrase. Prefer `file` to avoid exposing the phrase in tool calls."),
		),
		mcp.WithString("file",
			mcp.Description("Path to a file containing the mnemonic."),
		),
		mcp.WithReadOnlyHintAnnotation(true),
		mcp.WithDestructiveHintAnnotation(false),
		mcp.WithIdempotentHintAnnotation(true),
		mcp.WithOpenWorldHintAnnotation(false),
	), s.handleMnemonicInfo)

	s.mcp.AddTool(mcp.NewTool("mnemonic_count",
		mcp.WithDescription("Count valid mnemonics in a file (one phrase per line)."),
		mcp.WithString("file",
			mcp.Required(),
			mcp.Description("Path to a file containing one mnemonic per line."),
		),
		mcp.WithBoolean("show_invalid",
			mcp.Description("Report the number of invalid lines. Defaults to false."),
		),
		mcp.WithReadOnlyHintAnnotation(true),
		mcp.WithDestructiveHintAnnotation(false),
		mcp.WithIdempotentHintAnnotation(true),
		mcp.WithOpenWorldHintAnnotation(false),
	), s.handleMnemonicCount)

	s.mcp.AddTool(mcp.NewTool("wallet_derive",
		mcp.WithDescription("Derive an address (and optionally a private key) from a mnemonic at a derivation index. Private keys are hidden unless show_private_key=true."),
		mcp.WithString("mnemonic",
			mcp.Description("Mnemonic phrase. Prefer `file`."),
		),
		mcp.WithString("file",
			mcp.Description("Path to a file containing the mnemonic."),
		),
		mcp.WithString("chain",
			mcp.Description("Chain: erc (EVM), solana, or tron. Defaults to erc."),
			mcp.Enum("erc", "solana", "tron"),
			mcp.DefaultString("erc"),
		),
		mcp.WithInteger("index",
			mcp.Description("Address index. Defaults to 0."),
			mcp.DefaultNumber(0),
			mcp.Min(0),
		),
		mcp.WithBoolean("show_private_key",
			mcp.Description("Include the derived private key in the output. Defaults to false; only set when explicitly requested."),
			mcp.DefaultBool(false),
		),
		mcp.WithReadOnlyHintAnnotation(true),
		mcp.WithDestructiveHintAnnotation(false),
		mcp.WithIdempotentHintAnnotation(true),
		mcp.WithOpenWorldHintAnnotation(false),
	), s.handleWalletDerive)

	s.mcp.AddTool(mcp.NewTool("wallet_derive_list",
		mcp.WithDescription("Batch-derive addresses (and optionally private keys) from a single mnemonic. Private keys are hidden unless show_private_key=true."),
		mcp.WithString("mnemonic",
			mcp.Description("Mnemonic phrase. Prefer `file`."),
		),
		mcp.WithString("file",
			mcp.Description("Path to a file containing the mnemonic."),
		),
		mcp.WithString("chain",
			mcp.Description("Chain: erc (EVM), solana, or tron. Defaults to erc."),
			mcp.Enum("erc", "solana", "tron"),
			mcp.DefaultString("erc"),
		),
		mcp.WithInteger("start",
			mcp.Description("First derivation index. Defaults to 0."),
			mcp.DefaultNumber(0),
			mcp.Min(0),
		),
		mcp.WithInteger("count",
			mcp.Description("Number of addresses to derive (1..1000000). Defaults to 100."),
			mcp.DefaultNumber(100),
			mcp.Min(1),
		),
		mcp.WithBoolean("show_private_key",
			mcp.Description("Include private keys in the output. Defaults to false; only set when explicitly requested."),
			mcp.DefaultBool(false),
		),
		mcp.WithReadOnlyHintAnnotation(true),
		mcp.WithDestructiveHintAnnotation(false),
		mcp.WithIdempotentHintAnnotation(true),
		mcp.WithOpenWorldHintAnnotation(false),
	), s.handleWalletDeriveList)

	s.mcp.AddTool(mcp.NewTool("wallet_role",
		mcp.WithDescription("Derive a wallet from a mnemonic using a role-based path (consensus, staking, treasure, sys). Private keys are hidden unless show_private_key=true."),
		mcp.WithString("mnemonic",
			mcp.Description("Mnemonic phrase. Prefer `file`."),
		),
		mcp.WithString("file",
			mcp.Description("Path to a file containing the mnemonic."),
		),
		mcp.WithString("role",
			mcp.Description("Role: consensus, staking, treasure, or sys. Defaults to consensus."),
			mcp.Enum("consensus", "staking", "treasure", "sys"),
			mcp.DefaultString("consensus"),
		),
		mcp.WithInteger("rotation",
			mcp.Description("Rotation index (m/44'/60'/{role}'/0/{rotation}). Defaults to 0."),
			mcp.DefaultNumber(0),
			mcp.Min(0),
		),
		mcp.WithBoolean("show_private_key",
			mcp.Description("Output private key hex. Defaults to false; only set when explicitly requested."),
			mcp.DefaultBool(false),
		),
		mcp.WithReadOnlyHintAnnotation(true),
		mcp.WithDestructiveHintAnnotation(false),
		mcp.WithIdempotentHintAnnotation(true),
		mcp.WithOpenWorldHintAnnotation(false),
	), s.handleWalletRole)

	s.mcp.AddTool(mcp.NewTool("wallet_mnemonic_import",
		mcp.WithDescription("Import a mnemonic from a string or file, optionally encrypting it to a wallet file (encrypt_to with password or password_env)."),
		mcp.WithString("mnemonic", mcp.Description("Mnemonic phrase. Prefer `file`.")),
		mcp.WithString("file", mcp.Description("Path to a file containing the mnemonic.")),
		mcp.WithString("encrypt_to", mcp.Description("Path to write the encrypted mnemonic file.")),
		mcp.WithString("password", mcp.Description("Password for encryption. Prefer `password_env`.")),
		mcp.WithString("password_env", mcp.Description("Environment variable name holding the encryption password.")),
		mcp.WithReadOnlyHintAnnotation(false),
		mcp.WithDestructiveHintAnnotation(false),
		mcp.WithIdempotentHintAnnotation(false),
		mcp.WithOpenWorldHintAnnotation(false),
	), s.handleWalletMnemonicImport)

	s.mcp.AddTool(mcp.NewTool("wallet_mnemonic_export",
		mcp.WithDescription("Export a mnemonic from an encrypted wallet file."),
		mcp.WithString("from_file", mcp.Required(), mcp.Description("Path to the encrypted wallet file.")),
		mcp.WithString("out", mcp.Description("Write the mnemonic to this file instead of stdout.")),
		mcp.WithString("password", mcp.Description("Password to decrypt. Prefer `password_env`.")),
		mcp.WithString("password_env", mcp.Description("Environment variable name holding the decryption password.")),
		mcp.WithReadOnlyHintAnnotation(true),
		mcp.WithDestructiveHintAnnotation(false),
		mcp.WithIdempotentHintAnnotation(true),
		mcp.WithOpenWorldHintAnnotation(false),
	), s.handleWalletMnemonicExport)

	s.mcp.AddTool(mcp.NewTool("wallet_erc_import",
		mcp.WithDescription("Import an ERC (Ethereum) key from a mnemonic or raw private key, optionally saving it to an encrypted wallet file."),
		mcp.WithString("mnemonic", mcp.Description("Mnemonic phrase. Prefer `file`.")),
		mcp.WithString("file", mcp.Description("Path to a file containing the mnemonic.")),
		mcp.WithString("private_key", mcp.Description("Raw ERC private key (0x-prefixed 64 hex chars).")),
		mcp.WithInteger("index", mcp.Description("Address index (ignored if private_key is set)."), mcp.Min(0)),
		mcp.WithString("encrypt_to", mcp.Description("Path to write the encrypted key file.")),
		mcp.WithString("password", mcp.Description("Password for encryption. Prefer `password_env`.")),
		mcp.WithString("password_env", mcp.Description("Environment variable name holding the encryption password.")),
		mcp.WithReadOnlyHintAnnotation(false),
		mcp.WithDestructiveHintAnnotation(false),
		mcp.WithIdempotentHintAnnotation(false),
		mcp.WithOpenWorldHintAnnotation(false),
	), s.handleWalletErcImport)

	s.mcp.AddTool(mcp.NewTool("wallet_erc_export",
		mcp.WithDescription("Export an ERC (Ethereum) address (and optionally private key) from an encrypted wallet file or raw private key. Private keys are hidden unless show_private_key=true."),
		mcp.WithString("from_file", mcp.Description("Path to the encrypted wallet file.")),
		mcp.WithString("private_key", mcp.Description("Raw ERC private key to export the address for.")),
		mcp.WithString("password", mcp.Description("Password to decrypt. Prefer `password_env`.")),
		mcp.WithString("password_env", mcp.Description("Environment variable name holding the decryption password.")),
		mcp.WithBoolean("show_private_key", mcp.Description("Output the private key hex. Defaults to false."), mcp.DefaultBool(false)),
		mcp.WithReadOnlyHintAnnotation(true),
		mcp.WithDestructiveHintAnnotation(false),
		mcp.WithIdempotentHintAnnotation(true),
		mcp.WithOpenWorldHintAnnotation(false),
	), s.handleWalletErcExport)

	s.mcp.AddTool(mcp.NewTool("wallet_solana_import",
		mcp.WithDescription("Import a Solana key from a raw private key (base58 or 0x-hex), optionally saving it to an encrypted wallet file."),
		mcp.WithString("private_key", mcp.Required(), mcp.Description("Solana private key (base58 or 0x-hex).")),
		mcp.WithString("encrypt_to", mcp.Description("Path to write the encrypted key file.")),
		mcp.WithString("password", mcp.Description("Password for encryption. Prefer `password_env`.")),
		mcp.WithString("password_env", mcp.Description("Environment variable name holding the encryption password.")),
		mcp.WithReadOnlyHintAnnotation(false),
		mcp.WithDestructiveHintAnnotation(false),
		mcp.WithIdempotentHintAnnotation(false),
		mcp.WithOpenWorldHintAnnotation(false),
	), s.handleWalletSolanaImport)

	s.mcp.AddTool(mcp.NewTool("wallet_solana_export",
		mcp.WithDescription("Export a Solana address (and optionally key) from an encrypted wallet file or raw private key. Keys are hidden unless show_private_key=true."),
		mcp.WithString("from_file", mcp.Description("Path to the encrypted wallet file.")),
		mcp.WithString("private_key", mcp.Description("Solana private key to export the address for.")),
		mcp.WithString("format", mcp.Description("Key format: base58 or hex. Defaults to base58."), mcp.Enum("base58", "hex"), mcp.DefaultString("base58")),
		mcp.WithString("password", mcp.Description("Password to decrypt. Prefer `password_env`.")),
		mcp.WithString("password_env", mcp.Description("Environment variable name holding the decryption password.")),
		mcp.WithBoolean("show_private_key", mcp.Description("Output the private key. Defaults to false."), mcp.DefaultBool(false)),
		mcp.WithReadOnlyHintAnnotation(true),
		mcp.WithDestructiveHintAnnotation(false),
		mcp.WithIdempotentHintAnnotation(true),
		mcp.WithOpenWorldHintAnnotation(false),
	), s.handleWalletSolanaExport)

	s.mcp.AddTool(mcp.NewTool("split_file",
		mcp.WithDescription("Split a text file into smaller files by line count. Optionally encrypt each chunk (AES-CFB) with a key or key_env, and validate 12-word lines."),
		mcp.WithString("input_file", mcp.Required(), mcp.Description("Path to the input text file.")),
		mcp.WithInteger("lines", mcp.Description("Maximum lines per split file. Defaults to 5000."), mcp.DefaultNumber(5000), mcp.Min(1)),
		mcp.WithString("format", mcp.Description("Output filename format; must include {COUNT_INDEX}. Defaults to split_{COUNT_INDEX}.txt.")),
		mcp.WithString("out_dir", mcp.Description("Output directory (default: config workDir if set, else the input file's directory).")),
		mcp.WithBoolean("encrypt", mcp.Description("Encrypt each split file after writing. Defaults to false.")),
		mcp.WithString("key", mcp.Description("Encryption key (16/24/32 bytes). Prefer `key_env`.")),
		mcp.WithString("key_env", mcp.Description("Environment variable name holding the encryption key. Defaults to PAPERCLI_SPLIT_KEY.")),
		mcp.WithBoolean("validate_12w", mcp.Description("After encryption, decrypt and ensure each non-empty line has exactly 12 words. Defaults to false.")),
		mcp.WithReadOnlyHintAnnotation(false),
		mcp.WithDestructiveHintAnnotation(false),
		mcp.WithIdempotentHintAnnotation(false),
		mcp.WithOpenWorldHintAnnotation(false),
	), s.handleSplit)

	s.mcp.AddTool(mcp.NewTool("join_files",
		mcp.WithDescription("Join split text files (or a directory of split files) into a single file, optionally decrypting chunks (AES-CFB base64) and validating 12-word lines."),
		mcp.WithArray("inputs",
			mcp.Required(),
			mcp.Description("One or more split files, or a single directory containing split files."),
			mcp.WithStringItems(),
		),
		mcp.WithString("format", mcp.Description("Split filename format used for ordering (required for directory input). Defaults to split_{COUNT_INDEX}.txt.")),
		mcp.WithString("out", mcp.Description("Output file path (default: auto-generated name).")),
		mcp.WithBoolean("decrypt", mcp.Description("Decrypt each split file before joining. Defaults to false.")),
		mcp.WithString("key", mcp.Description("Decryption key (16/24/32 bytes). Prefer `key_env`.")),
		mcp.WithString("key_env", mcp.Description("Environment variable name holding the decryption key. Defaults to PAPERCLI_JOIN_KEY.")),
		mcp.WithBoolean("validate_12w", mcp.Description("Validate joined plaintext: each non-empty line has exactly 12 words. Defaults to false.")),
		mcp.WithReadOnlyHintAnnotation(false),
		mcp.WithDestructiveHintAnnotation(false),
		mcp.WithIdempotentHintAnnotation(false),
		mcp.WithOpenWorldHintAnnotation(false),
	), s.handleJoin)

	s.mcp.AddTool(mcp.NewTool("ocr_image",
		mcp.WithDescription("Run OCR on a local image path or PNG/JPG URL and write the text to a file (default <workDir>/ocr/<input>.txt). Requires config.json with OCR model paths."),
		mcp.WithString("input", mcp.Required(), mcp.Description("Local image path or PNG/JPG URL.")),
		mcp.WithString("out", mcp.Description("Write OCR text to this .txt file (default: <workDir>/ocr/<input>.txt).")),
		mcp.WithString("append", mcp.Description("Append OCR text to this .txt file if any text was found.")),
		mcp.WithInteger("det_expand", mcp.Description("Detection box expand pixels. Defaults to 10.")),
		mcp.WithInteger("det_max_side_len", mcp.Description("Detection preproc max side length. Defaults to 960.")),
		mcp.WithInteger("rec_height", mcp.Description("Recognition preproc height. Defaults to 48.")),
		mcp.WithNumber("threshold", mcp.Description("Detection heatmap threshold. Defaults to 0.3.")),
		mcp.WithInteger("threads", mcp.Description("ONNX runtime threads (0 = default).")),
		mcp.WithBoolean("cuda", mcp.Description("Enable CUDA (if supported by your onnxruntime build). Defaults to false.")),
		mcp.WithReadOnlyHintAnnotation(false),
		mcp.WithDestructiveHintAnnotation(false),
		mcp.WithIdempotentHintAnnotation(false),
		mcp.WithOpenWorldHintAnnotation(true),
	), s.handleOCR)

	s.mcp.AddTool(mcp.NewTool("scrape_secrets",
		mcp.WithDescription("Fuzz-scan text files or directories for mnemonics/private keys, optionally OCRing images, and write pk.txt, mnemonic.txt and wallet.txt outputs into a timestamped folder."),
		mcp.WithArray("inputs",
			mcp.Required(),
			mcp.Description("One or more text files, directories, or images (when ocr is enabled)."),
			mcp.WithStringItems(),
		),
		mcp.WithString("out", mcp.Description("Base output directory (default: config workDir if present, else current directory).")),
		mcp.WithString("name", mcp.Description("Scrape work name used in the output folder name.")),
		mcp.WithInteger("index", mcp.Description("Derivation index for found mnemonics (m/44'/60'/0'/0/index). Defaults to 0.")),
		mcp.WithBoolean("ocr", mcp.Description("Enable OCR for .png/.jpg/.jpeg inputs when config.json OCR paths are set. Defaults to true."), mcp.DefaultBool(true)),
		mcp.WithInteger("max_bytes", mcp.Description("Max bytes to read per file. Defaults to 10485760 (10 MiB).")),
		mcp.WithString("timestamp", mcp.Description("Timestamp override for the output folder name (default: now).")),
		mcp.WithReadOnlyHintAnnotation(false),
		mcp.WithDestructiveHintAnnotation(false),
		mcp.WithIdempotentHintAnnotation(false),
		mcp.WithOpenWorldHintAnnotation(true),
	), s.handleScrape)

	s.mcp.AddTool(mcp.NewTool("arkham_ops",
		mcp.WithDescription("List available Arkham Intel API operations from the OpenAPI spec, optionally filtered by search substring or tag."),
		mcp.WithString("search", mcp.Description("Substring filter across operationId/method/path/tags/summary.")),
		mcp.WithString("tag", mcp.Description("Filter by tag (case-insensitive match).")),
		mcp.WithString("spec", mcp.Description("Path to the Arkham OpenAPI spec JSON (default docs/exports/openapi.json).")),
		mcp.WithString("base_url", mcp.Description("Override the Arkham API base URL.")),
		mcp.WithString("api_key", mcp.Description("Override the Arkham API key (defaults to config.json).")),
		mcp.WithString("timeout", mcp.Description("HTTP timeout (e.g. 30s).")),
		mcp.WithReadOnlyHintAnnotation(true),
		mcp.WithDestructiveHintAnnotation(false),
		mcp.WithIdempotentHintAnnotation(true),
		mcp.WithOpenWorldHintAnnotation(false),
	), s.handleArkhamOps)

	s.mcp.AddTool(mcp.NewTool("arkham_call",
		mcp.WithDescription("Call an Arkham Intel API operation by operationId. Parameters can be routed via `args` (auto-routed by the OpenAPI spec) or explicitly via path/query/headers; optional JSON body."),
		mcp.WithString("operation_id", mcp.Required(), mcp.Description("Arkham operationId from arkham_ops.")),
		mcp.WithObject("args",
			mcp.Description("Convenience parameter assignments as a JSON object; routed to path/query by the OpenAPI spec (unknown defaults to query)."),
		),
		mcp.WithObject("path", mcp.Description("Explicit path parameters as a JSON object.")),
		mcp.WithObject("query", mcp.Description("Explicit query parameters as a JSON object.")),
		mcp.WithObject("headers", mcp.Description("Additional request headers as a JSON object.")),
		mcp.WithString("body", mcp.Description("Request body JSON, or @/path/to/file.json to read the body from a file.")),
		mcp.WithBoolean("pretty", mcp.Description("Pretty-print JSON responses when possible. Defaults to true.")),
		mcp.WithBoolean("status", mcp.Description("Print HTTP status code to stderr. Defaults to false.")),
		mcp.WithString("spec", mcp.Description("Path to the Arkham OpenAPI spec JSON (default docs/exports/openapi.json).")),
		mcp.WithString("base_url", mcp.Description("Override the Arkham API base URL.")),
		mcp.WithString("api_key", mcp.Description("Override the Arkham API key (defaults to config.json).")),
		mcp.WithString("timeout", mcp.Description("HTTP timeout (e.g. 30s).")),
		mcp.WithReadOnlyHintAnnotation(false),
		mcp.WithDestructiveHintAnnotation(false),
		mcp.WithIdempotentHintAnnotation(true),
		mcp.WithOpenWorldHintAnnotation(true),
	), s.handleArkhamCall)

	s.mcp.AddTool(mcp.NewTool("track_eth",
		mcp.WithDescription("Track an EVM address via Etherscan-like APIs: normal transactions, ERC-20 transfers and native balance. Requires a scan API key in config.json or api_key/api_key_env."),
		mcp.WithString("address", mcp.Required(), mcp.Description("EVM address (0x...).")),
		mcp.WithString("scan", mcp.Description("Scan provider name: etherscan, polygonscan, bscscan, arbiscan (config.scans key). Defaults to etherscan.")),
		mcp.WithString("api_key", mcp.Description("Override scan API key (prefer config.json or api_key_env).")),
		mcp.WithString("api_key_env", mcp.Description("Env var name for scan API key. Defaults to PAPERCLI_SCAN_API_KEY.")),
		mcp.WithString("base_url", mcp.Description("Override scan API base URL.")),
		mcp.WithBoolean("txs", mcp.Description("Include normal transactions. Defaults to true."), mcp.DefaultBool(true)),
		mcp.WithBoolean("erc20", mcp.Description("Include ERC-20 transfers. Defaults to true."), mcp.DefaultBool(true)),
		mcp.WithBoolean("balance", mcp.Description("Include native balance. Defaults to true."), mcp.DefaultBool(true)),
		mcp.WithBoolean("json", mcp.Description("Output JSON instead of text. Defaults to false.")),
		mcp.WithBoolean("pretty", mcp.Description("Pretty-print JSON when json is set. Defaults to true.")),
		mcp.WithInteger("limit", mcp.Description("Max rows to print (0 means no limit). Defaults to 10.")),
		mcp.WithString("sort", mcp.Description("Sort order: asc or desc. Defaults to desc."), mcp.Enum("asc", "desc")),
		mcp.WithInteger("startblock", mcp.Description("Start block for transaction list.")),
		mcp.WithInteger("endblock", mcp.Description("End block for transaction list. Defaults to 99999999.")),
		mcp.WithString("timeout", mcp.Description("HTTP timeout (e.g. 20s).")),
		mcp.WithReadOnlyHintAnnotation(true),
		mcp.WithDestructiveHintAnnotation(false),
		mcp.WithIdempotentHintAnnotation(true),
		mcp.WithOpenWorldHintAnnotation(true),
	), s.handleTrackEth)

	s.mcp.AddTool(mcp.NewTool("track_sol",
		mcp.WithDescription("Track a Solana address via JSON-RPC: recent signatures, SOL balance and SPL token accounts."),
		mcp.WithString("address", mcp.Required(), mcp.Description("Solana address.")),
		mcp.WithBoolean("balance", mcp.Description("Include SOL balance. Defaults to true."), mcp.DefaultBool(true)),
		mcp.WithBoolean("signatures", mcp.Description("Include recent signatures. Defaults to true."), mcp.DefaultBool(true)),
		mcp.WithBoolean("tokens", mcp.Description("Include SPL token accounts snapshot. Defaults to false.")),
		mcp.WithInteger("limit", mcp.Description("Max signatures to list. Defaults to 10.")),
		mcp.WithString("rpc", mcp.Description("Solana RPC URL (default: config.rpc.solana.url, else mainnet-beta).")),
		mcp.WithBoolean("json", mcp.Description("Output JSON instead of text. Defaults to false.")),
		mcp.WithBoolean("pretty", mcp.Description("Pretty-print JSON when json is set. Defaults to true.")),
		mcp.WithString("timeout", mcp.Description("HTTP timeout (e.g. 20s).")),
		mcp.WithReadOnlyHintAnnotation(true),
		mcp.WithDestructiveHintAnnotation(false),
		mcp.WithIdempotentHintAnnotation(true),
		mcp.WithOpenWorldHintAnnotation(true),
	), s.handleTrackSol)

	s.mcp.AddTool(mcp.NewTool("track_portfolio",
		mcp.WithDescription("Print balances for a list of ETH/SOL addresses."),
		mcp.WithArray("eth", mcp.Description("Ethereum/EVM addresses to include (repeatable)."), mcp.WithStringItems()),
		mcp.WithArray("sol", mcp.Description("Solana addresses to include (repeatable)."), mcp.WithStringItems()),
		mcp.WithString("scan", mcp.Description("Scan provider name for EVM balances. Defaults to etherscan.")),
		mcp.WithString("api_key", mcp.Description("Override scan API key.")),
		mcp.WithString("api_key_env", mcp.Description("Env var name for scan API key. Defaults to PAPERCLI_SCAN_API_KEY.")),
		mcp.WithString("base_url", mcp.Description("Override scan API base URL.")),
		mcp.WithString("sol_rpc", mcp.Description("Override Solana RPC URL.")),
		mcp.WithBoolean("json", mcp.Description("Output JSON instead of text. Defaults to false.")),
		mcp.WithBoolean("pretty", mcp.Description("Pretty-print JSON when json is set. Defaults to true.")),
		mcp.WithString("timeout", mcp.Description("HTTP timeout (e.g. 20s).")),
		mcp.WithReadOnlyHintAnnotation(true),
		mcp.WithDestructiveHintAnnotation(false),
		mcp.WithIdempotentHintAnnotation(true),
		mcp.WithOpenWorldHintAnnotation(true),
	), s.handleTrackPortfolio)

	s.mcp.AddTool(mcp.NewTool("stego_encode",
		mcp.WithDescription("Embed a message into a carrier image (PNG/JPEG/GIF) using LSB steganography, optionally encrypting it."),
		mcp.WithString("input", mcp.Required(), mcp.Description("Path to the carrier image.")),
		mcp.WithString("output", mcp.Description("Path to the output stego image. Defaults to encoded.png.")),
		mcp.WithString("message_file", mcp.Description("Path to a message file.")),
		mcp.WithString("message_str", mcp.Description("Message string. Prefer message_file or mnemonic_file.")),
		mcp.WithString("mnemonic_file", mcp.Description("Path to a mnemonic file (shortcut for message_file).")),
		mcp.WithBoolean("encrypt", mcp.Description("Encrypt message before embedding. Defaults to false.")),
		mcp.WithString("key", mcp.Description("Raw AES key (16/24/32 bytes); mutually exclusive with password. Prefer password_env.")),
		mcp.WithString("password", mcp.Description("Password for encryption. Prefer password_env.")),
		mcp.WithString("password_env", mcp.Description("Environment variable name holding the encryption password.")),
		mcp.WithReadOnlyHintAnnotation(false),
		mcp.WithDestructiveHintAnnotation(false),
		mcp.WithIdempotentHintAnnotation(false),
		mcp.WithOpenWorldHintAnnotation(false),
	), s.handleStegoEncode)

	s.mcp.AddTool(mcp.NewTool("stego_decode",
		mcp.WithDescription("Extract a message from a stego image, optionally decrypting it and validating 12-word lines."),
		mcp.WithString("input", mcp.Required(), mcp.Description("Path to the stego image.")),
		mcp.WithString("output", mcp.Description("Path to an output file (default: stdout).")),
		mcp.WithBoolean("decrypt", mcp.Description("Decrypt extracted bytes before output. Defaults to false.")),
		mcp.WithString("key", mcp.Description("Raw AES key; mutually exclusive with password. Prefer password_env.")),
		mcp.WithString("password", mcp.Description("Password for decryption. Prefer password_env.")),
		mcp.WithString("password_env", mcp.Description("Environment variable name holding the decryption password.")),
		mcp.WithBoolean("validate_12w", mcp.Description("Validate each non-empty line has exactly 12 words (BIP-39). Defaults to false.")),
		mcp.WithReadOnlyHintAnnotation(false),
		mcp.WithDestructiveHintAnnotation(false),
		mcp.WithIdempotentHintAnnotation(true),
		mcp.WithOpenWorldHintAnnotation(false),
	), s.handleStegoDecode)
}
