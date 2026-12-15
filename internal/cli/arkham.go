package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/morpheum-labs/purewalletcli/internal"
	"github.com/spf13/cobra"
)

type arkhamOpenAPI struct {
	Servers []struct {
		URL string `json:"url"`
	} `json:"servers"`
	Paths map[string]map[string]arkhamOperation `json:"paths"`
}

type arkhamOperation struct {
	OperationID string           `json:"operationId"`
	Summary     string           `json:"summary"`
	Tags        []string         `json:"tags"`
	Parameters  []arkhamParamRef `json:"parameters"`
}

type arkhamParamRef struct {
	Name     string `json:"name"`
	In       string `json:"in"` // "path" | "query" | "header" | "cookie"
	Required bool   `json:"required"`
}

type arkhamOpIndexEntry struct {
	Method string
	Path   string
	Op     arkhamOperation
}

func arkhamCmd() *cobra.Command {
	var (
		flagSpecPath string
		flagBaseURL  string
		flagAPIKey   string
		flagTimeout  time.Duration
	)

	cmd := &cobra.Command{
		Use:     "arkham",
		Aliases: []string{"ark"},
		Short:   "Arkham Intel API client",
	}
	cmd.PersistentFlags().StringVar(&flagSpecPath, "spec", "docs/exports/openapi.json", "Path to Arkham OpenAPI spec JSON (default: docs/exports/openapi.json)")
	cmd.PersistentFlags().StringVar(&flagBaseURL, "base-url", "", "Override Arkham API base URL (defaults to config.json, then OpenAPI server)")
	cmd.PersistentFlags().StringVar(&flagAPIKey, "api-key", "", "Override Arkham API key (defaults to config.json)")
	cmd.PersistentFlags().DurationVar(&flagTimeout, "timeout", 30*time.Second, "HTTP timeout")

	cmd.AddCommand(newArkhamOpsCmd(&flagSpecPath))
	cmd.AddCommand(newArkhamCallCmd(&flagSpecPath, &flagBaseURL, &flagAPIKey, &flagTimeout))

	return cmd
}

func parseArkhamOpenAPI(specPath string) (*arkhamOpenAPI, error) {
	b, err := os.ReadFile(specPath)
	if err != nil {
		return nil, fmt.Errorf("read Arkham OpenAPI spec %q: %w", specPath, err)
	}
	var spec arkhamOpenAPI
	if err := json.Unmarshal(b, &spec); err != nil {
		return nil, fmt.Errorf("parse Arkham OpenAPI spec %q: %w", specPath, err)
	}
	if len(spec.Paths) == 0 {
		return nil, fmt.Errorf("Arkham OpenAPI spec %q has no paths", specPath)
	}
	return &spec, nil
}

func arkhamDefaultBaseURL(spec *arkhamOpenAPI) string {
	if spec != nil && len(spec.Servers) > 0 && strings.TrimSpace(spec.Servers[0].URL) != "" {
		return strings.TrimSpace(spec.Servers[0].URL)
	}
	return "https://api.arkm.com"
}

func indexArkhamOps(spec *arkhamOpenAPI) (byID map[string]arkhamOpIndexEntry) {
	byID = map[string]arkhamOpIndexEntry{}
	for path, methods := range spec.Paths {
		for method, op := range methods {
			if strings.TrimSpace(op.OperationID) == "" {
				continue
			}
			byID[op.OperationID] = arkhamOpIndexEntry{
				Method: strings.ToUpper(method),
				Path:   path,
				Op:     op,
			}
		}
	}
	return byID
}

func newArkhamOpsCmd(flagSpecPath *string) *cobra.Command {
	var (
		tag    string
		search string
	)
	c := &cobra.Command{
		Use:   "ops",
		Short: "List available Arkham operations (from OpenAPI spec)",
		RunE: func(cmd *cobra.Command, args []string) error {
			spec, err := parseArkhamOpenAPI(strings.TrimSpace(*flagSpecPath))
			if err != nil {
				return err
			}
			byID := indexArkhamOps(spec)
			ids := make([]string, 0, len(byID))
			for id := range byID {
				ids = append(ids, id)
			}
			sort.Strings(ids)

			for _, id := range ids {
				e := byID[id]
				if tag != "" {
					ok := false
					for _, t := range e.Op.Tags {
						if strings.EqualFold(t, tag) {
							ok = true
							break
						}
					}
					if !ok {
						continue
					}
				}
				if search != "" {
					hay := strings.ToLower(id + " " + e.Method + " " + e.Path + " " + e.Op.Summary + " " + strings.Join(e.Op.Tags, " "))
					if !strings.Contains(hay, strings.ToLower(search)) {
						continue
					}
				}

				if strings.TrimSpace(e.Op.Summary) != "" {
					fmt.Fprintf(cmd.OutOrStdout(), "%s\t%s\t%s\t%s\n", id, e.Method, e.Path, strings.TrimSpace(e.Op.Summary))
				} else {
					fmt.Fprintf(cmd.OutOrStdout(), "%s\t%s\t%s\n", id, e.Method, e.Path)
				}
			}
			return nil
		},
		Args: cobra.NoArgs,
	}
	c.Flags().StringVar(&tag, "tag", "", "Filter by tag (case-insensitive match)")
	c.Flags().StringVar(&search, "search", "", "Substring filter across operationId/method/path/tags/summary")
	return c
}

func newArkhamCallCmd(flagSpecPath, flagBaseURL, flagAPIKey *string, flagTimeout *time.Duration) *cobra.Command {
	var (
		argKV      []string
		queryKV    []string
		pathKV     []string
		headerKV   []string
		body       string
		pretty     bool
		showStatus bool
	)

	cmd := &cobra.Command{
		Use:   "call <operationId>",
		Short: "Call an Arkham operation by operationId (from OpenAPI spec)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			opID := strings.TrimSpace(args[0])
			if opID == "" {
				return errors.New("operationId is required")
			}
			spec, err := parseArkhamOpenAPI(strings.TrimSpace(*flagSpecPath))
			if err != nil {
				return err
			}
			entry, ok := indexArkhamOps(spec)[opID]
			if !ok {
				return fmt.Errorf("unknown operationId %q (try `papercli ark ops`)", opID)
			}

			cfg, cfgPath, err := internal.LoadConfigFromResolvedPath()
			if err != nil {
				if errors.Is(err, internal.ErrConfigNotFound) {
					return fmt.Errorf("%w (looked at %s). Create one like:\n\n%s\n", err, cfgPath, internal.SampleConfigJSON())
				}
				return err
			}

			apiKey := strings.TrimSpace(*flagAPIKey)
			if apiKey == "" {
				apiKey = cfg.Arkham.APIKey
			}
			if apiKey == "" {
				return fmt.Errorf("missing Arkham API key. Set config.json `arkham.apiKey` (or pass --api-key)")
			}

			baseURL := strings.TrimSpace(*flagBaseURL)
			if baseURL == "" {
				baseURL = cfg.Arkham.BaseURL
			}
			if baseURL == "" {
				baseURL = arkhamDefaultBaseURL(spec)
			}

			pathMap := parseKVList(pathKV)
			queryMap := parseKVList(queryKV)
			for k, vals := range parseKVList(argKV) {
				// "arg" is a convenience flag: route based on OpenAPI param location.
				loc := arkhamParamLocation(entry.Op.Parameters, k)
				switch loc {
				case "path":
					if _, exists := pathMap[k]; !exists {
						pathMap[k] = vals
					}
				case "query":
					if _, exists := queryMap[k]; !exists {
						queryMap[k] = vals
					}
				default:
					// If unknown/ambiguous, treat as query by default.
					if _, exists := queryMap[k]; !exists {
						queryMap[k] = vals
					}
				}
			}

			hdrs := parseKVList(headerKV)
			expandedPath, err := expandPathParams(entry.Path, pathMap, entry.Op.Parameters)
			if err != nil {
				return err
			}

			fullURL, err := buildURL(baseURL, expandedPath, queryMap)
			if err != nil {
				return err
			}

			var bodyReader io.Reader
			if strings.TrimSpace(body) != "" {
				b, err := readBodyValue(body)
				if err != nil {
					return err
				}
				bodyReader = bytes.NewReader(b)
			}

			ctx, cancel := context.WithTimeout(cmd.Context(), *flagTimeout)
			defer cancel()

			req, err := http.NewRequestWithContext(ctx, entry.Method, fullURL, bodyReader)
			if err != nil {
				return err
			}
			req.Header.Set("API-Key", apiKey)
			req.Header.Set("Accept", "application/json")
			if bodyReader != nil && req.Header.Get("Content-Type") == "" {
				req.Header.Set("Content-Type", "application/json")
			}
			for k, vals := range hdrs {
				for _, v := range vals {
					req.Header.Add(k, v)
				}
			}

			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				return err
			}
			defer resp.Body.Close()

			respBody, err := io.ReadAll(resp.Body)
			if err != nil {
				return err
			}

			if showStatus {
				fmt.Fprintf(cmd.ErrOrStderr(), "HTTP %d\n", resp.StatusCode)
			}

			out := respBody
			if pretty && looksLikeJSON(resp.Header.Get("Content-Type"), respBody) {
				var v any
				if err := json.Unmarshal(respBody, &v); err == nil {
					if b, err := json.MarshalIndent(v, "", "  "); err == nil {
						out = append(b, '\n')
					}
				}
			}
			_, _ = cmd.OutOrStdout().Write(out)

			if resp.StatusCode >= 400 {
				return fmt.Errorf("arkham API error (HTTP %d)", resp.StatusCode)
			}
			return nil
		},
	}

	cmd.Flags().StringArrayVar(&argKV, "arg", nil, "Convenience param assignment name=value (routed to path/query based on OpenAPI; unknown defaults to query)")
	cmd.Flags().StringArrayVar(&pathKV, "path", nil, "Path parameter name=value (repeats allowed)")
	cmd.Flags().StringArrayVar(&queryKV, "query", nil, "Query parameter name=value (repeats allowed)")
	cmd.Flags().StringArrayVar(&headerKV, "header", nil, "Additional header name=value (repeats allowed)")
	cmd.Flags().StringVar(&body, "body", "", "Request body JSON, or @/path/to/file.json to read body from file")
	cmd.Flags().BoolVar(&pretty, "pretty", true, "Pretty-print JSON responses when possible")
	cmd.Flags().BoolVar(&showStatus, "status", false, "Print HTTP status code to stderr")

	return cmd
}

func parseKVList(items []string) map[string][]string {
	out := map[string][]string{}
	for _, s := range items {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		k, v, ok := strings.Cut(s, "=")
		if !ok {
			// allow "Header: value" style too
			k2, v2, ok2 := strings.Cut(s, ":")
			if !ok2 {
				continue
			}
			k = k2
			v = v2
		}
		k = strings.TrimSpace(k)
		v = strings.TrimSpace(v)
		if k == "" {
			continue
		}
		out[k] = append(out[k], v)
	}
	return out
}

func arkhamParamLocation(params []arkhamParamRef, name string) string {
	for _, p := range params {
		if p.Name == name {
			return p.In
		}
	}
	return ""
}

func expandPathParams(pathTemplate string, pathParams map[string][]string, params []arkhamParamRef) (string, error) {
	out := pathTemplate
	// Validate required path params from OpenAPI and expand placeholders.
	for _, p := range params {
		if p.In != "path" {
			continue
		}
		ph := "{" + p.Name + "}"
		if !strings.Contains(out, ph) {
			continue
		}
		vals, ok := pathParams[p.Name]
		if !ok || len(vals) == 0 || strings.TrimSpace(vals[0]) == "" {
			if p.Required {
				return "", fmt.Errorf("missing required path param %q (use --path %s=... or --arg %s=...)", p.Name, p.Name, p.Name)
			}
			continue
		}
		out = strings.ReplaceAll(out, ph, url.PathEscape(vals[0]))
	}
	// If placeholders remain, fail fast with a helpful message.
	if strings.Contains(out, "{") && strings.Contains(out, "}") {
		return "", fmt.Errorf("unexpanded path params in %q (provide required --path/--arg values)", out)
	}
	return out, nil
}

func buildURL(baseURL, path string, query map[string][]string) (string, error) {
	u, err := url.Parse(strings.TrimRight(baseURL, "/") + path)
	if err != nil {
		return "", err
	}
	q := u.Query()
	for k, vals := range query {
		for _, v := range vals {
			q.Add(k, v)
		}
	}
	u.RawQuery = q.Encode()
	return u.String(), nil
}

func readBodyValue(body string) ([]byte, error) {
	body = strings.TrimSpace(body)
	if body == "" {
		return nil, nil
	}
	if strings.HasPrefix(body, "@") {
		p := strings.TrimSpace(strings.TrimPrefix(body, "@"))
		if p == "" {
			return nil, errors.New("body file path is empty")
		}
		return os.ReadFile(p)
	}
	return []byte(body), nil
}

func looksLikeJSON(contentType string, b []byte) bool {
	ct := strings.ToLower(strings.TrimSpace(strings.Split(contentType, ";")[0]))
	if ct == "application/json" || strings.HasSuffix(ct, "+json") {
		return true
	}
	s := strings.TrimSpace(string(b))
	return strings.HasPrefix(s, "{") || strings.HasPrefix(s, "[")
}
