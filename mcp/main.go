// Command papercli-mcp is a Model Context Protocol server that exposes the
// papercli CLI as MCP tools over stdio or streamable HTTP.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	mcpsdk "github.com/mark3labs/mcp-go/server"
	"github.com/hesdx/papercli-mcp/internal/mcpserver"
)

const version = "1.0.0"

func main() {
	if err := run(); err != nil {
		log.Fatalf("papercli-mcp: %v", err)
	}
}

func run() error {
	var (
		transport = flag.String("transport", envOr("PAPERCLI_MCP_TRANSPORT", "stdio"), "MCP transport: stdio or http")
		addr      = flag.String("addr", envOr("PAPERCLI_MCP_ADDR", "127.0.0.1:8099"), "listen address for the http transport")
		binFlag   = flag.String("bin", "", "path to the papercli binary (default: PAPERCLI_BIN, sibling binary, or PATH)")
		cwdFlag   = flag.String("cwd", "", "working directory for papercli commands (default: PAPERCLI_MCP_CWD or papercli project root)")
		showVer   = flag.Bool("version", false, "print version and exit")
	)
	flag.Parse()
	if *showVer {
		fmt.Println("papercli-mcp " + version)
		return nil
	}

	bin, err := resolveBin(*binFlag)
	if err != nil {
		return err
	}
	cwd := resolveCwd(*cwdFlag, bin)
	runner := mcpserver.NewRunner(bin, cwd)
	srv := mcpserver.New(mcpserver.Config{Runner: runner})

	log.Printf("papercli-mcp %s starting (transport=%s, bin=%s, cwd=%s)", version, *transport, bin, cwd)

	switch strings.ToLower(strings.TrimSpace(*transport)) {
	case "stdio", "":
		return mcpsdk.ServeStdio(srv.MCP())
	case "http", "streamable-http", "streamable_http":
		return serveHTTP(*addr, srv)
	default:
		return fmt.Errorf("unsupported transport %q (use stdio or http)", *transport)
	}
}

func resolveBin(flagVal string) (string, error) {
	if p := strings.TrimSpace(flagVal); p != "" {
		return p, nil
	}
	if p := strings.TrimSpace(os.Getenv("PAPERCLI_BIN")); p != "" {
		return p, nil
	}
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		candidates := []string{
			filepath.Join(dir, "papercli"),
			filepath.Join(dir, "..", "bin", "papercli"),
		}
		for _, c := range candidates {
			if st, err := os.Stat(c); err == nil && !st.IsDir() {
				return c, nil
			}
		}
	}
	if p, err := exec.LookPath("papercli"); err == nil {
		return p, nil
	}
	return "", errors.New("papercli binary not found; pass --bin or set PAPERCLI_BIN")
}

func resolveCwd(flagVal, bin string) string {
	if p := strings.TrimSpace(flagVal); p != "" {
		return p
	}
	if p := strings.TrimSpace(os.Getenv("PAPERCLI_MCP_CWD")); p != "" {
		return p
	}
	// Prefer the directory containing the papercli project (so config.json and
	// docs/exports/openapi.json resolve), when the binary lives in its bin/.
	if bin != "" {
		dir := filepath.Dir(bin)
		if filepath.Base(dir) == "bin" {
			root := filepath.Dir(dir)
			if _, err := os.Stat(filepath.Join(root, "go.mod")); err == nil {
				return root
			}
		}
	}
	if cwd, err := os.Getwd(); err == nil {
		return cwd
	}
	return ""
}

func serveHTTP(addr string, srv *mcpserver.Server) error {
	mux := http.NewServeMux()
	streamable := mcpsdk.NewStreamableHTTPServer(srv.MCP())
	mux.Handle("/mcp", streamable)
	mux.Handle("/mcp/", streamable)
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	httpSrv := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Printf("papercli-mcp streamable HTTP endpoint listening on http://%s/mcp", addr)
		if err := httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	select {
	case err := <-errCh:
		return err
	case <-sigCh:
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return httpSrv.Shutdown(ctx)
	}
}

func envOr(name, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(name)); v != "" {
		return v
	}
	return fallback
}
