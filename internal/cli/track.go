package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/morpheum-labs/purewalletcli/internal"
	"github.com/spf13/cobra"
)

func trackCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "track",
		Short: "Track blockchain addresses (EVM via scan APIs; Solana via JSON-RPC)",
	}
	cmd.AddCommand(trackEthCmd())
	cmd.AddCommand(trackSolCmd())
	cmd.AddCommand(trackPortfolioCmd())
	return cmd
}

// -----------------------------
// Ethereum / scan-style APIs
// -----------------------------

func trackEthCmd() *cobra.Command {
	var (
		scanName   string
		apiKey     string
		apiKeyEnv  string
		baseURL    string
		timeout    time.Duration
		limit      int
		sort       string
		startBlock int64
		endBlock   int64
		withTXs    bool
		withERC20  bool
		withBal    bool
		prettyJSON bool
		asJSON     bool
	)

	cmd := &cobra.Command{
		Use:   "eth <0xAddress>",
		Short: "Track an EVM address via Etherscan-like APIs (txs, ERC20 transfers, balance)",
		Args:  cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			addr := strings.TrimSpace(args[0])
			if !looksLikeEVMAddress(addr) {
				return fmt.Errorf("invalid EVM address %q (expected 0x + 40 hex chars)", addr)
			}

			cfg, _, cfgErr := loadConfigOptional()
			if cfgErr != nil && !errors.Is(cfgErr, internal.ErrConfigNotFound) {
				return cfgErr
			}
			resolvedBaseURL := strings.TrimSpace(baseURL)
			resolvedKey := strings.TrimSpace(apiKey)

			// Resolve from config if not provided.
			if cfg != nil {
				if resolvedBaseURL == "" || resolvedKey == "" {
					if sc := scanFromConfig(cfg, scanName); sc != nil {
						if resolvedBaseURL == "" {
							resolvedBaseURL = sc.BaseURL
						}
						if resolvedKey == "" {
							resolvedKey = sc.APIKey
						}
					}
				}
			}

			// Resolve from env var (only when --api-key not explicitly provided).
			if resolvedKey == "" && !c.Flags().Changed("api-key") {
				if v := strings.TrimSpace(os.Getenv(apiKeyEnv)); v != "" {
					resolvedKey = v
				}
			}

			if resolvedBaseURL == "" {
				resolvedBaseURL = defaultScanBaseURL(scanName)
			}
			if resolvedKey == "" {
				return missingScanKeyError(scanName, apiKeyEnv)
			}

			client := &http.Client{Timeout: timeout}

			type out struct {
				Address    string             `json:"address"`
				Scan       string             `json:"scan"`
				BaseURL    string             `json:"baseURL"`
				BalanceWei string             `json:"balanceWei,omitempty"`
				BalanceETH string             `json:"balanceEth,omitempty"`
				TXs        []etherscanTx      `json:"txs,omitempty"`
				ERC20      []etherscanTokenTx `json:"erc20,omitempty"`
				Meta       map[string]any     `json:"meta,omitempty"`
			}
			o := out{
				Address: addr,
				Scan:    scanName,
				BaseURL: resolvedBaseURL,
				Meta: map[string]any{
					"sort":       strings.TrimSpace(sort),
					"startBlock": startBlock,
					"endBlock":   endBlock,
					"limit":      limit,
				},
			}

			if withBal {
				wei, err := scanGetBalance(c.Context(), client, resolvedBaseURL, resolvedKey, addr)
				if err != nil {
					return err
				}
				o.BalanceWei = wei.String()
				o.BalanceETH = formatETHFromWei(wei)
			}
			if withTXs {
				txs, err := scanGetTXList(c.Context(), client, resolvedBaseURL, resolvedKey, addr, startBlock, endBlock, sort)
				if err != nil {
					return err
				}
				if limit > 0 && len(txs) > limit {
					txs = txs[:limit]
				}
				o.TXs = txs
			}
			if withERC20 {
				ttx, err := scanGetTokenTXList(c.Context(), client, resolvedBaseURL, resolvedKey, addr, sort)
				if err != nil {
					return err
				}
				if limit > 0 && len(ttx) > limit {
					ttx = ttx[:limit]
				}
				o.ERC20 = ttx
			}

			if asJSON {
				var b []byte
				if prettyJSON {
					b, _ = json.MarshalIndent(o, "", "  ")
				} else {
					b, _ = json.Marshal(o)
				}
				_, _ = c.OutOrStdout().Write(append(b, '\n'))
				return nil
			}

			// Text output (skill-style).
			w := c.OutOrStdout()
			if withBal {
				fmt.Fprintf(w, "balance=%s ETH (wei=%s)\n", o.BalanceETH, o.BalanceWei)
			}
			if withTXs {
				for _, tx := range o.TXs {
					val := formatETHFromWeiString(tx.Value)
					fmt.Fprintf(w, "%s... | %s ETH | to=%s... | block=%s\n", tx.HashPrefix(), val, trimAddr(tx.To), tx.BlockNumber)
				}
			}
			if withERC20 {
				for _, tx := range o.ERC20 {
					amt := formatTokenAmount(tx.Value, tx.TokenDecimal)
					fmt.Fprintf(w, "%s: %s | to=%s... | tx=%s...\n", tx.TokenSymbol, amt, trimAddr(tx.To), tx.HashPrefix())
				}
			}
			return nil
		},
	}

	cmd.PersistentFlags().StringVar(&scanName, "scan", "etherscan", "Scan provider name: etherscan, polygonscan, bscscan, arbiscan (config.scans key)")
	cmd.PersistentFlags().StringVar(&apiKey, "api-key", "", "Override scan API key (prefer config.json or --api-key-env)")
	cmd.PersistentFlags().StringVar(&apiKeyEnv, "api-key-env", "PAPERCLI_SCAN_API_KEY", "Env var name for scan API key (used only when --api-key not set)")
	cmd.PersistentFlags().StringVar(&baseURL, "base-url", "", "Override scan API base URL (default depends on --scan; can come from config.json)")
	cmd.PersistentFlags().DurationVar(&timeout, "timeout", 20*time.Second, "HTTP timeout")
	cmd.Flags().IntVar(&limit, "limit", 10, "Max rows to print (0 means no limit)")
	cmd.Flags().StringVar(&sort, "sort", "desc", "Sort order: asc or desc")
	cmd.Flags().Int64Var(&startBlock, "startblock", 0, "Start block (txlist)")
	cmd.Flags().Int64Var(&endBlock, "endblock", 99999999, "End block (txlist)")
	cmd.Flags().BoolVar(&withBal, "balance", true, "Include native balance")
	cmd.Flags().BoolVar(&withTXs, "txs", true, "Include normal transactions (txlist)")
	cmd.Flags().BoolVar(&withERC20, "erc20", true, "Include ERC-20 transfers (tokentx)")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Output JSON instead of text")
	cmd.Flags().BoolVar(&prettyJSON, "pretty", true, "Pretty-print JSON when --json is set")
	cmd.AddCommand(trackEthWatchCmd(&scanName, &apiKey, &apiKeyEnv, &baseURL, &timeout))
	return cmd
}

func trackEthWatchCmd(scanName, apiKey, apiKeyEnv, baseURL *string, timeout *time.Duration) *cobra.Command {
	var (
		interval   time.Duration
		startBlock int64
		whaleETH   float64
	)
	cmd := &cobra.Command{
		Use:   "watch <0xAddress>",
		Short: "Poll for new EVM transactions and print direction/value",
		Args:  cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			addr := strings.TrimSpace(args[0])
			if !looksLikeEVMAddress(addr) {
				return fmt.Errorf("invalid EVM address %q (expected 0x + 40 hex chars)", addr)
			}

			cfg, _, cfgErr := loadConfigOptional()
			if cfgErr != nil && !errors.Is(cfgErr, internal.ErrConfigNotFound) {
				return cfgErr
			}
			resolvedBaseURL := strings.TrimSpace(*baseURL)
			resolvedKey := strings.TrimSpace(*apiKey)

			if cfg != nil {
				if resolvedBaseURL == "" || resolvedKey == "" {
					if sc := scanFromConfig(cfg, *scanName); sc != nil {
						if resolvedBaseURL == "" {
							resolvedBaseURL = sc.BaseURL
						}
						if resolvedKey == "" {
							resolvedKey = sc.APIKey
						}
					}
				}
			}

			if resolvedKey == "" && !c.Flags().Changed("api-key") {
				if v := strings.TrimSpace(os.Getenv(*apiKeyEnv)); v != "" {
					resolvedKey = v
				}
			}
			if resolvedBaseURL == "" {
				resolvedBaseURL = defaultScanBaseURL(*scanName)
			}
			if resolvedKey == "" {
				return missingScanKeyError(*scanName, *apiKeyEnv)
			}

			client := &http.Client{Timeout: *timeout}
			lastBlock := startBlock

			ticker := time.NewTicker(interval)
			defer ticker.Stop()

			for {
				select {
				case <-c.Context().Done():
					return nil
				default:
				}

				// Ascending to process from lastBlock forward.
				txs, err := scanGetTXList(c.Context(), client, resolvedBaseURL, resolvedKey, addr, lastBlock, 99999999, "asc")
				if err != nil {
					return err
				}
				for _, tx := range txs {
					bn, _ := strconv.ParseInt(strings.TrimSpace(tx.BlockNumber), 10, 64)
					if bn < lastBlock {
						continue
					}
					valWei, ok := new(big.Int).SetString(strings.TrimSpace(tx.Value), 10)
					if !ok {
						valWei = big.NewInt(0)
					}
					valETH := weiToETHFloat(valWei)
					dir := "OUT"
					if strings.EqualFold(strings.TrimSpace(tx.To), addr) {
						dir = "IN"
					}
					if whaleETH > 0 && valETH < whaleETH {
						// Not a whale transfer; still update lastBlock.
						if bn+1 > lastBlock {
							lastBlock = bn + 1
						}
						continue
					}
					fmt.Fprintf(c.OutOrStdout(), "[%s] %.4f ETH | TX: %s...\n", dir, valETH, tx.HashPrefixLong())
					if bn+1 > lastBlock {
						lastBlock = bn + 1
					}
				}

				select {
				case <-c.Context().Done():
					return nil
				case <-ticker.C:
				}
			}
		},
	}
	cmd.Flags().DurationVar(&interval, "interval", 60*time.Second, "Polling interval")
	cmd.Flags().Int64Var(&startBlock, "startblock", 0, "Start block (inclusive)")
	cmd.Flags().Float64Var(&whaleETH, "whale-eth", 0, "If set, only print txs with ETH value >= this threshold")
	return cmd
}

type etherscanEnvelope struct {
	Status  string          `json:"status"`
	Message string          `json:"message"`
	Result  json.RawMessage `json:"result"`
}

type etherscanTx struct {
	BlockNumber string `json:"blockNumber"`
	TimeStamp   string `json:"timeStamp"`
	Hash        string `json:"hash"`
	From        string `json:"from"`
	To          string `json:"to"`
	Value       string `json:"value"`
}

func (t etherscanTx) HashPrefix() string {
	return prefix(t.Hash, 16)
}

func (t etherscanTx) HashPrefixLong() string {
	return prefix(t.Hash, 20)
}

type etherscanTokenTx struct {
	Hash         string `json:"hash"`
	From         string `json:"from"`
	To           string `json:"to"`
	Contract     string `json:"contractAddress"`
	TokenName    string `json:"tokenName"`
	TokenSymbol  string `json:"tokenSymbol"`
	TokenDecimal string `json:"tokenDecimal"`
	Value        string `json:"value"`
}

func (t etherscanTokenTx) HashPrefix() string {
	return prefix(t.Hash, 16)
}

func scanGetBalance(ctx context.Context, client *http.Client, baseURL, apiKey, address string) (*big.Int, error) {
	u, err := scanURL(baseURL, map[string]string{
		"module":  "account",
		"action":  "balance",
		"address": address,
		"tag":     "latest",
		"apikey":  apiKey,
	})
	if err != nil {
		return nil, err
	}
	env, err := httpGetJSON[etherscanEnvelope](ctx, client, u)
	if err != nil {
		return nil, err
	}
	var resultStr string
	if err := json.Unmarshal(env.Result, &resultStr); err != nil {
		return nil, fmt.Errorf("parse balance result: %w", err)
	}
	wei, ok := new(big.Int).SetString(strings.TrimSpace(resultStr), 10)
	if !ok {
		return nil, fmt.Errorf("invalid balance wei %q", resultStr)
	}
	return wei, nil
}

func scanGetTXList(ctx context.Context, client *http.Client, baseURL, apiKey, address string, startBlock, endBlock int64, sort string) ([]etherscanTx, error) {
	u, err := scanURL(baseURL, map[string]string{
		"module":     "account",
		"action":     "txlist",
		"address":    address,
		"startblock": strconv.FormatInt(startBlock, 10),
		"endblock":   strconv.FormatInt(endBlock, 10),
		"sort":       strings.TrimSpace(sort),
		"apikey":     apiKey,
	})
	if err != nil {
		return nil, err
	}
	env, err := httpGetJSON[etherscanEnvelope](ctx, client, u)
	if err != nil {
		return nil, err
	}
	// Etherscan-like APIs often return status=0, message="No transactions found", result=[].
	var txs []etherscanTx
	if bytes.Equal(bytes.TrimSpace(env.Result), []byte(`"No transactions found"`)) {
		return nil, nil
	}
	if err := json.Unmarshal(env.Result, &txs); err != nil {
		// Some providers return result as a string error.
		var s string
		if err2 := json.Unmarshal(env.Result, &s); err2 == nil && strings.TrimSpace(s) != "" {
			return nil, fmt.Errorf("scan txlist error: %s", strings.TrimSpace(s))
		}
		return nil, fmt.Errorf("parse txlist result: %w", err)
	}
	return txs, nil
}

func scanGetTokenTXList(ctx context.Context, client *http.Client, baseURL, apiKey, address string, sort string) ([]etherscanTokenTx, error) {
	u, err := scanURL(baseURL, map[string]string{
		"module":  "account",
		"action":  "tokentx",
		"address": address,
		"sort":    strings.TrimSpace(sort),
		"apikey":  apiKey,
	})
	if err != nil {
		return nil, err
	}
	env, err := httpGetJSON[etherscanEnvelope](ctx, client, u)
	if err != nil {
		return nil, err
	}
	var txs []etherscanTokenTx
	if bytes.Equal(bytes.TrimSpace(env.Result), []byte(`"No transactions found"`)) {
		return nil, nil
	}
	if err := json.Unmarshal(env.Result, &txs); err != nil {
		var s string
		if err2 := json.Unmarshal(env.Result, &s); err2 == nil && strings.TrimSpace(s) != "" {
			return nil, fmt.Errorf("scan tokentx error: %s", strings.TrimSpace(s))
		}
		return nil, fmt.Errorf("parse tokentx result: %w", err)
	}
	return txs, nil
}

func scanURL(base string, q map[string]string) (string, error) {
	base = strings.TrimSpace(base)
	if base == "" {
		return "", errors.New("empty scan base URL")
	}
	u, err := url.Parse(base)
	if err != nil {
		return "", err
	}
	qq := u.Query()
	for k, v := range q {
		qq.Set(k, v)
	}
	u.RawQuery = qq.Encode()
	return u.String(), nil
}

// -----------------------------
// Solana JSON-RPC
// -----------------------------

func trackSolCmd() *cobra.Command {
	var (
		rpcURL     string
		timeout    time.Duration
		limit      int
		withSigs   bool
		withBal    bool
		withTokens bool
		asJSON     bool
		prettyJSON bool
	)
	cmd := &cobra.Command{
		Use:   "sol <address>",
		Short: "Track a Solana address via JSON-RPC (signatures, balance, token accounts)",
		Args:  cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			addr := strings.TrimSpace(args[0])
			if addr == "" {
				return fmt.Errorf("address required")
			}

			cfg, _, cfgErr := loadConfigOptional()
			if cfgErr != nil && !errors.Is(cfgErr, internal.ErrConfigNotFound) {
				return cfgErr
			}
			resolvedRPC := strings.TrimSpace(rpcURL)
			if resolvedRPC == "" && cfg != nil {
				if v := strings.TrimSpace(cfg.RPC.Solana.URL); v != "" {
					resolvedRPC = v
				}
			}
			if resolvedRPC == "" {
				resolvedRPC = "https://api.mainnet-beta.solana.com"
			}

			client := &http.Client{Timeout: timeout}

			type out struct {
				Address    string                `json:"address"`
				RPC        string                `json:"rpc"`
				BalanceSOL *float64              `json:"balanceSol,omitempty"`
				Signatures []solSig              `json:"signatures,omitempty"`
				Tokens     []solTokenAccountView `json:"tokens,omitempty"`
			}
			o := out{Address: addr, RPC: resolvedRPC}

			if withBal {
				lamports, err := solGetBalance(c.Context(), client, resolvedRPC, addr)
				if err != nil {
					return err
				}
				b := float64(lamports) / 1e9
				o.BalanceSOL = &b
			}
			if withSigs {
				sigs, err := solGetSignaturesForAddress(c.Context(), client, resolvedRPC, addr, limit)
				if err != nil {
					return err
				}
				o.Signatures = sigs
			}
			if withTokens {
				toks, err := solGetTokenAccounts(c.Context(), client, resolvedRPC, addr)
				if err != nil {
					return err
				}
				o.Tokens = toks
			}

			if asJSON {
				var b []byte
				if prettyJSON {
					b, _ = json.MarshalIndent(o, "", "  ")
				} else {
					b, _ = json.Marshal(o)
				}
				_, _ = c.OutOrStdout().Write(append(b, '\n'))
				return nil
			}

			w := c.OutOrStdout()
			if withBal && o.BalanceSOL != nil {
				fmt.Fprintf(w, "balance=%.4f SOL\n", *o.BalanceSOL)
			}
			if withSigs {
				for _, s := range o.Signatures {
					fmt.Fprintf(w, "%s... | Block: %d\n", prefix(s.Signature, 32), s.Slot)
				}
			}
			if withTokens {
				for _, t := range o.Tokens {
					fmt.Fprintf(w, "%s... | %.4f\n", prefix(t.Mint, 16), t.Amount)
				}
			}
			return nil
		},
	}

	cmd.PersistentFlags().StringVar(&rpcURL, "rpc", "", "Solana RPC URL (default: config.rpc.solana.url, else mainnet-beta)")
	cmd.PersistentFlags().DurationVar(&timeout, "timeout", 20*time.Second, "HTTP timeout")
	cmd.Flags().IntVar(&limit, "limit", 10, "Max signatures to list")
	cmd.Flags().BoolVar(&withSigs, "signatures", true, "Include recent signatures")
	cmd.Flags().BoolVar(&withBal, "balance", true, "Include SOL balance")
	cmd.Flags().BoolVar(&withTokens, "tokens", false, "Include SPL token accounts snapshot")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Output JSON instead of text")
	cmd.Flags().BoolVar(&prettyJSON, "pretty", true, "Pretty-print JSON when --json is set")
	cmd.AddCommand(trackSolWatchCmd(&rpcURL, &timeout))
	return cmd
}

func trackSolWatchCmd(rpcURL *string, timeout *time.Duration) *cobra.Command {
	var (
		interval time.Duration
	)
	cmd := &cobra.Command{
		Use:   "watch <address>",
		Short: "Poll SOL balance and print changes",
		Args:  cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			addr := strings.TrimSpace(args[0])
			if addr == "" {
				return fmt.Errorf("address required")
			}

			cfg, _, cfgErr := loadConfigOptional()
			if cfgErr != nil && !errors.Is(cfgErr, internal.ErrConfigNotFound) {
				return cfgErr
			}
			resolvedRPC := strings.TrimSpace(*rpcURL)
			if resolvedRPC == "" && cfg != nil {
				if v := strings.TrimSpace(cfg.RPC.Solana.URL); v != "" {
					resolvedRPC = v
				}
			}
			if resolvedRPC == "" {
				resolvedRPC = "https://api.mainnet-beta.solana.com"
			}

			client := &http.Client{Timeout: *timeout}
			var lastBalance float64
			var haveLast bool

			ticker := time.NewTicker(interval)
			defer ticker.Stop()

			for {
				select {
				case <-c.Context().Done():
					return nil
				default:
				}

				lamports, err := solGetBalance(c.Context(), client, resolvedRPC, addr)
				if err != nil {
					return err
				}
				bal := float64(lamports) / 1e9
				if !haveLast || bal != lastBalance {
					diff := bal - lastBalance
					if !haveLast {
						diff = 0
					}
					fmt.Fprintf(c.OutOrStdout(), "Balance: %.4f SOL | Change: %+0.4f\n", bal, diff)
					lastBalance = bal
					haveLast = true
				}

				select {
				case <-c.Context().Done():
					return nil
				case <-ticker.C:
				}
			}
		},
	}
	cmd.Flags().DurationVar(&interval, "interval", 30*time.Second, "Polling interval")
	return cmd
}

type solRPCResponse[T any] struct {
	JSONRPC string `json:"jsonrpc"`
	ID      int    `json:"id"`
	Result  T      `json:"result"`
	Error   *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

type solBalanceResult struct {
	Context struct {
		Slot int64 `json:"slot"`
	} `json:"context"`
	Value int64 `json:"value"`
}

func solGetBalance(ctx context.Context, client *http.Client, rpcURL, address string) (int64, error) {
	body := map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "getBalance",
		"params":  []any{address},
	}
	var resp solRPCResponse[solBalanceResult]
	if err := httpPostJSON(ctx, client, rpcURL, body, &resp); err != nil {
		return 0, err
	}
	if resp.Error != nil {
		return 0, fmt.Errorf("solana rpc error: %s", strings.TrimSpace(resp.Error.Message))
	}
	return resp.Result.Value, nil
}

type solSig struct {
	Signature string `json:"signature"`
	Slot      int64  `json:"slot"`
}

func solGetSignaturesForAddress(ctx context.Context, client *http.Client, rpcURL, address string, limit int) ([]solSig, error) {
	if limit <= 0 {
		limit = 10
	}
	body := map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "getSignaturesForAddress",
		"params": []any{
			address,
			map[string]any{"limit": limit},
		},
	}
	var resp solRPCResponse[[]solSig]
	if err := httpPostJSON(ctx, client, rpcURL, body, &resp); err != nil {
		return nil, err
	}
	if resp.Error != nil {
		return nil, fmt.Errorf("solana rpc error: %s", strings.TrimSpace(resp.Error.Message))
	}
	return resp.Result, nil
}

type solTokenAccountsByOwnerResult struct {
	Value []struct {
		Account struct {
			Data struct {
				Parsed struct {
					Info struct {
						Mint        string `json:"mint"`
						TokenAmount struct {
							UIAmount *float64 `json:"uiAmount"`
						} `json:"tokenAmount"`
					} `json:"info"`
				} `json:"parsed"`
			} `json:"data"`
		} `json:"account"`
	} `json:"value"`
}

type solTokenAccountView struct {
	Mint   string  `json:"mint"`
	Amount float64 `json:"amount"`
}

func solGetTokenAccounts(ctx context.Context, client *http.Client, rpcURL, address string) ([]solTokenAccountView, error) {
	body := map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "getTokenAccountsByOwner",
		"params": []any{
			address,
			map[string]any{"programId": "TokenkegQfeZyiNwAJbNbGKPFXCWuBvf9Ss623VQ5DA"},
			map[string]any{"encoding": "jsonParsed"},
		},
	}
	var resp solRPCResponse[solTokenAccountsByOwnerResult]
	if err := httpPostJSON(ctx, client, rpcURL, body, &resp); err != nil {
		return nil, err
	}
	if resp.Error != nil {
		return nil, fmt.Errorf("solana rpc error: %s", strings.TrimSpace(resp.Error.Message))
	}
	out := make([]solTokenAccountView, 0, len(resp.Result.Value))
	for _, v := range resp.Result.Value {
		mint := v.Account.Data.Parsed.Info.Mint
		amt := 0.0
		if v.Account.Data.Parsed.Info.TokenAmount.UIAmount != nil {
			amt = *v.Account.Data.Parsed.Info.TokenAmount.UIAmount
		}
		out = append(out, solTokenAccountView{Mint: mint, Amount: amt})
	}
	return out, nil
}

// -----------------------------
// Multi-chain portfolio
// -----------------------------

func trackPortfolioCmd() *cobra.Command {
	var (
		ethAddrs  []string
		solAddrs  []string
		scanName  string
		apiKey    string
		apiKeyEnv string
		baseURL   string
		solRPC    string
		timeout   time.Duration
		asJSON    bool
		pretty    bool
	)
	cmd := &cobra.Command{
		Use:   "portfolio",
		Short: "Print balances for a list of ETH/SOL addresses",
		RunE: func(c *cobra.Command, args []string) error {
			cfg, _, cfgErr := loadConfigOptional()
			if cfgErr != nil && !errors.Is(cfgErr, internal.ErrConfigNotFound) {
				return cfgErr
			}

			// Resolve scan config.
			resolvedBaseURL := strings.TrimSpace(baseURL)
			resolvedKey := strings.TrimSpace(apiKey)
			if cfg != nil {
				if resolvedBaseURL == "" || resolvedKey == "" {
					if sc := scanFromConfig(cfg, scanName); sc != nil {
						if resolvedBaseURL == "" {
							resolvedBaseURL = sc.BaseURL
						}
						if resolvedKey == "" {
							resolvedKey = sc.APIKey
						}
					}
				}
			}
			if resolvedKey == "" && !c.Flags().Changed("api-key") {
				if v := strings.TrimSpace(os.Getenv(apiKeyEnv)); v != "" {
					resolvedKey = v
				}
			}
			if resolvedBaseURL == "" {
				resolvedBaseURL = defaultScanBaseURL(scanName)
			}

			// Resolve Solana RPC.
			resolvedSolRPC := strings.TrimSpace(solRPC)
			if resolvedSolRPC == "" && cfg != nil {
				if v := strings.TrimSpace(cfg.RPC.Solana.URL); v != "" {
					resolvedSolRPC = v
				}
			}
			if resolvedSolRPC == "" {
				resolvedSolRPC = "https://api.mainnet-beta.solana.com"
			}

			client := &http.Client{Timeout: timeout}

			type entry struct {
				Chain      string `json:"chain"`
				Address    string `json:"address"`
				Balance    string `json:"balance"`
				BalanceWei string `json:"balanceWei,omitempty"`
			}
			var out []entry

			for _, a := range ethAddrs {
				a = strings.TrimSpace(a)
				if a == "" {
					continue
				}
				if !looksLikeEVMAddress(a) {
					return fmt.Errorf("invalid EVM address %q", a)
				}
				if resolvedKey == "" {
					return missingScanKeyError(scanName, apiKeyEnv)
				}
				wei, err := scanGetBalance(c.Context(), client, resolvedBaseURL, resolvedKey, a)
				if err != nil {
					return err
				}
				out = append(out, entry{
					Chain:      "eth",
					Address:    a,
					Balance:    formatETHFromWei(wei) + " ETH",
					BalanceWei: wei.String(),
				})
			}
			for _, a := range solAddrs {
				a = strings.TrimSpace(a)
				if a == "" {
					continue
				}
				lamports, err := solGetBalance(c.Context(), client, resolvedSolRPC, a)
				if err != nil {
					return err
				}
				bal := float64(lamports) / 1e9
				out = append(out, entry{
					Chain:   "sol",
					Address: a,
					Balance: fmt.Sprintf("%.4f SOL", bal),
				})
			}

			if asJSON {
				var b []byte
				if pretty {
					b, _ = json.MarshalIndent(out, "", "  ")
				} else {
					b, _ = json.Marshal(out)
				}
				_, _ = c.OutOrStdout().Write(append(b, '\n'))
				return nil
			}

			w := c.OutOrStdout()
			fmt.Fprintln(w, "=== Portfolio ===")
			for _, e := range out {
				fmt.Fprintf(w, "%s %s...: %s\n", strings.ToUpper(e.Chain), prefix(e.Address, 10), e.Balance)
			}
			return nil
		},
	}

	cmd.Flags().StringArrayVar(&ethAddrs, "eth", nil, "Ethereum/EVM address to include (repeatable)")
	cmd.Flags().StringArrayVar(&solAddrs, "sol", nil, "Solana address to include (repeatable)")
	cmd.Flags().StringVar(&scanName, "scan", "etherscan", "Scan provider name for EVM balances (config.scans key)")
	cmd.Flags().StringVar(&apiKey, "api-key", "", "Override scan API key (prefer config.json or --api-key-env)")
	cmd.Flags().StringVar(&apiKeyEnv, "api-key-env", "PAPERCLI_SCAN_API_KEY", "Env var name for scan API key (used only when --api-key not set)")
	cmd.Flags().StringVar(&baseURL, "base-url", "", "Override scan API base URL (default depends on --scan; can come from config.json)")
	cmd.Flags().StringVar(&solRPC, "sol-rpc", "", "Override Solana RPC URL (default: config.rpc.solana.url)")
	cmd.Flags().DurationVar(&timeout, "timeout", 20*time.Second, "HTTP timeout")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Output JSON instead of text")
	cmd.Flags().BoolVar(&pretty, "pretty", true, "Pretty-print JSON when --json is set")
	return cmd
}

// -----------------------------
// Shared helpers
// -----------------------------

func loadConfigOptional() (*internal.Config, string, error) {
	cfg, path, err := internal.LoadConfigFromResolvedPath()
	if err != nil {
		return nil, path, err
	}
	return cfg, path, nil
}

func scanFromConfig(cfg *internal.Config, scanName string) *internal.ScanAPIConfig {
	if cfg == nil || cfg.Scans == nil {
		return nil
	}
	k := strings.ToLower(strings.TrimSpace(scanName))
	if k == "" {
		k = "etherscan"
	}
	if v, ok := cfg.Scans[k]; ok {
		return &v
	}
	return nil
}

func defaultScanBaseURL(scanName string) string {
	switch strings.ToLower(strings.TrimSpace(scanName)) {
	case "polygonscan":
		return "https://api.polygonscan.com/api"
	case "bscscan":
		return "https://api.bscscan.com/api"
	case "arbiscan":
		return "https://api.arbiscan.io/api"
	case "etherscan", "":
		fallthrough
	default:
		return "https://api.etherscan.io/api"
	}
}

func missingScanKeyError(scanName, envVar string) error {
	scanName = strings.TrimSpace(scanName)
	if scanName == "" {
		scanName = "etherscan"
	}
	msg := fmt.Sprintf("missing %s API key: set config.json `scans.%s.apiKey` (or pass --api-key / --api-key-env %s)", scanName, strings.ToLower(scanName), envVar)
	// If config is missing entirely, include a helpful sample.
	if _, _, err := internal.LoadConfigFromResolvedPath(); err != nil && errors.Is(err, internal.ErrConfigNotFound) {
		return fmt.Errorf("%s\n\nconfig.json example:\n\n%s\n", msg, internal.SampleConfigJSON())
	}
	return errors.New(msg)
}

func looksLikeEVMAddress(s string) bool {
	s = strings.TrimSpace(s)
	if len(s) != 42 || !strings.HasPrefix(s, "0x") {
		return false
	}
	hex := s[2:]
	for _, r := range hex {
		switch {
		case r >= '0' && r <= '9':
		case r >= 'a' && r <= 'f':
		case r >= 'A' && r <= 'F':
		default:
			return false
		}
	}
	return true
}

func prefix(s string, n int) string {
	s = strings.TrimSpace(s)
	if n <= 0 {
		return ""
	}
	if len(s) <= n {
		return s
	}
	return s[:n]
}

func trimAddr(s string) string {
	s = strings.TrimSpace(s)
	if len(s) <= 16 {
		return s
	}
	return s[:16]
}

func httpGetJSON[T any](ctx context.Context, client *http.Client, url string) (T, error) {
	var zero T
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return zero, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return zero, err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return zero, err
	}
	if resp.StatusCode >= 400 {
		return zero, fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(b)))
	}
	if err := json.Unmarshal(b, &zero); err != nil {
		return zero, fmt.Errorf("parse JSON: %w", err)
	}
	return zero, nil
}

func httpPostJSON(ctx context.Context, client *http.Client, url string, body any, out any) error {
	b, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	rb, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode >= 400 {
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(rb)))
	}
	if err := json.Unmarshal(rb, out); err != nil {
		return fmt.Errorf("parse JSON: %w", err)
	}
	return nil
}

func formatETHFromWei(wei *big.Int) string {
	return fmt.Sprintf("%.6f", weiToETHFloat(wei))
}

func formatETHFromWeiString(weiStr string) string {
	wei, ok := new(big.Int).SetString(strings.TrimSpace(weiStr), 10)
	if !ok {
		return "0"
	}
	return formatETHFromWei(wei)
}

func weiToETHFloat(wei *big.Int) float64 {
	if wei == nil {
		return 0
	}
	// best-effort float conversion (sufficient for CLI display)
	f := new(big.Float).SetInt(wei)
	den := new(big.Float).SetFloat64(1e18)
	f.Quo(f, den)
	val, _ := f.Float64()
	return val
}

func formatTokenAmount(valueStr, decimalsStr string) string {
	value, ok := new(big.Int).SetString(strings.TrimSpace(valueStr), 10)
	if !ok {
		return "0"
	}
	dec, err := strconv.Atoi(strings.TrimSpace(decimalsStr))
	if err != nil || dec < 0 || dec > 36 {
		dec = 0
	}
	f := new(big.Float).SetInt(value)
	den := new(big.Float).SetFloat64(pow10Float(dec))
	f.Quo(f, den)
	out, _ := f.Float64()
	return fmt.Sprintf("%.4f", out)
}

func pow10Float(n int) float64 {
	if n <= 0 {
		return 1
	}
	x := 1.0
	for i := 0; i < n; i++ {
		x *= 10
	}
	return x
}
