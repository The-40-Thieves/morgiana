package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"

	"github.com/The-40-Thieves/morgiana/internal/agent"
	"github.com/The-40-Thieves/morgiana/internal/auth"
	"github.com/The-40-Thieves/morgiana/internal/config"
	"github.com/The-40-Thieves/morgiana/internal/core"
	"github.com/The-40-Thieves/morgiana/internal/hub"
	mcpserver "github.com/The-40-Thieves/morgiana/internal/mcp"
	"github.com/The-40-Thieves/morgiana/internal/policy"
	"github.com/The-40-Thieves/morgiana/internal/provenance"
	"github.com/The-40-Thieves/morgiana/internal/redact"
	"github.com/The-40-Thieves/morgiana/internal/store/sqlite"
	"github.com/The-40-Thieves/morgiana/internal/tools"
	"github.com/google/uuid"
)

const version = "1.0.0-dev"

func main() {
	if len(os.Args) < 2 || strings.HasPrefix(os.Args[1], "-") {
		runServer(true, os.Args[1:])
		return
	}

	switch os.Args[1] {
	case "hub":
		runServer(false, os.Args[2:])
	case "agent":
		runAgent(os.Args[2:])
	case "init":
		runInit(os.Args[2:])
	case "tools":
		runTools(os.Args[2:])
	case "token":
		runToken(os.Args[2:])
	case "audit":
		runAudit(os.Args[2:])
	case "mcp":
		runMCP(os.Args[2:])
	case "version":
		fmt.Printf("morgiana %s (%s/%s, %s)\n", version, runtime.GOOS, runtime.GOARCH, runtime.Version())
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\nusage: morgiana [hub|agent|init|tools|token|audit|mcp|version]\n", os.Args[1])
		os.Exit(1)
	}
}

func defaultDataDir() string {
	if base, err := os.UserConfigDir(); err == nil {
		return filepath.Join(base, "morgiana")
	}
	return ".morgiana"
}

func runServer(withLocalAgent bool, args []string) {
	fs := flag.NewFlagSet("morgiana", flag.ExitOnError)
	listen := fs.String("listen", "127.0.0.1:8132", "HTTP listen address")
	dataDir := fs.String("data-dir", defaultDataDir(), "config and identity directory")
	dbPath := fs.String("db", "", "SQLite database path (defaults to <data-dir>/state.db)")
	authMode := fs.String("auth", "none", "auth mode: none | header | token")
	_ = fs.Parse(args)

	if *dbPath == "" {
		*dbPath = filepath.Join(*dataDir, "state.db")
	}
	cfg := config.DefaultHubConfig()
	cfg.Server.Listen = *listen
	cfg.Server.DBPath = *dbPath
	cfg.Auth.Mode = *authMode

	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := sqlite.Open(*dbPath)
	if err != nil {
		logger.Error("open db failed", "err", err)
		os.Exit(1)
	}
	defer db.Close()

	h, err := hub.New(ctx, cfg, config.DefaultPolicyConfig(), db, version, logger)
	if err != nil {
		logger.Error("hub init failed", "err", err)
		os.Exit(1)
	}

	httpSrv := &http.Server{
		Addr:              cfg.Server.Listen,
		Handler:           h.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	if withLocalAgent {
		id, err := agent.LoadOrCreateIdentity(*dataDir)
		if err != nil {
			logger.Error("load local agent identity failed", "err", err)
			os.Exit(1)
		}
		wsURL := "ws://" + cfg.Server.Listen + "/ws/node"
		a := agent.New(config.DefaultAgentConfig(wsURL, ""), id, config.DefaultTargetsConfig(), version, logger)
		go func() { _ = a.Run(ctx) }()
	}

	go func() {
		<-ctx.Done()
		sctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = httpSrv.Shutdown(sctx)
	}()

	logger.Info("morgiana listening", "url", "http://"+cfg.Server.Listen, "db", *dbPath, "local_agent", withLocalAgent)
	if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Error("server exited", "err", err)
		os.Exit(1)
	}
}

func runAgent(args []string) {
	fs := flag.NewFlagSet("agent", flag.ExitOnError)
	hubURL := fs.String("hub", "ws://127.0.0.1:8132/ws/node", "Hub WebSocket URL")
	name := fs.String("name", "", "node display name (defaults to hostname)")
	dataDir := fs.String("data-dir", defaultDataDir(), "agent identity/config directory")
	_ = fs.Parse(args)

	id, err := agent.LoadOrCreateIdentity(*dataDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "identity error: %v\n", err)
		os.Exit(1)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	a := agent.New(config.DefaultAgentConfig(*hubURL, *name), id, config.DefaultTargetsConfig(), version, nil)
	if err := a.Run(ctx); err != nil && ctx.Err() == nil {
		fmt.Fprintf(os.Stderr, "agent error: %v\n", err)
		os.Exit(1)
	}
}

func runInit(args []string) {
	fs := flag.NewFlagSet("init", flag.ExitOnError)
	dir := fs.String("dir", defaultDataDir(), "directory to write starter YAML configs")
	_ = fs.Parse(args)

	written, err := config.GenerateDefaultConfigs(*dir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "init error: %v\n", err)
		os.Exit(1)
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(map[string]any{"dir": *dir, "created": written})
}

func runTools(args []string) {
	fs := flag.NewFlagSet("tools", flag.ExitOnError)
	asJSON := fs.Bool("json", true, "emit JSON schema list")
	_ = fs.Parse(args)

	reg := tools.NewRegistry(nil, policy.New(config.DefaultPolicyConfig()), nil, redact.New())
	list := reg.List()
	if *asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(list)
		return
	}
	for _, t := range list {
		fmt.Printf("%-20s %-8s %s\n", t.Name, t.Tier, t.Description)
	}
}

func runToken(args []string) {
	if len(args) == 0 || args[0] != "create" {
		fmt.Fprintln(os.Stderr, "usage: morgiana token create --name <name> --scopes <read:*,...> [--db <path>]")
		os.Exit(1)
	}
	fs := flag.NewFlagSet("token create", flag.ExitOnError)
	name := fs.String("name", "", "token label")
	scopes := fs.String("scopes", "read:*", "comma-separated scopes")
	kind := fs.String("kind", "agent", "principal kind: agent | human")
	dbPath := fs.String("db", filepath.Join(defaultDataDir(), "state.db"), "SQLite path")
	_ = fs.Parse(args[1:])
	if *name == "" {
		fmt.Fprintln(os.Stderr, "--name is required")
		os.Exit(1)
	}
	db, err := sqlite.Open(*dbPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "open db: %v\n", err)
		os.Exit(1)
	}
	defer db.Close()

	raw, digest, err := auth.RandomToken("mrg_")
	if err != nil {
		fmt.Fprintf(os.Stderr, "token gen: %v\n", err)
		os.Exit(1)
	}
	tok := core.APIToken{
		ID:            uuid.NewString(),
		WorkspaceID:   core.DefaultWorkspaceID,
		Name:          *name,
		TokenSHA256:   digest,
		PrincipalKind: *kind,
		Scopes:        strings.Split(*scopes, ","),
		CreatedAt:     time.Now().Unix(),
	}
	if err := db.CreateAPIToken(context.Background(), tok); err != nil {
		fmt.Fprintf(os.Stderr, "save token: %v\n", err)
		os.Exit(1)
	}
	fmt.Println(raw)
}

func runAudit(args []string) {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage: morgiana audit [verify|export] [--db <path>]")
		os.Exit(1)
	}
	sub := args[0]
	fs := flag.NewFlagSet("audit", flag.ExitOnError)
	dbPath := fs.String("db", filepath.Join(defaultDataDir(), "state.db"), "SQLite path")
	limit := fs.Int("limit", 500, "max rows to export")
	_ = fs.Parse(args[1:])

	db, err := sqlite.Open(*dbPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "open db: %v\n", err)
		os.Exit(1)
	}
	defer db.Close()
	ctx := context.Background()
	prov, err := provenance.New(ctx, db, redact.New())
	if err != nil {
		fmt.Fprintf(os.Stderr, "provenance init: %v\n", err)
		os.Exit(1)
	}

	switch sub {
	case "verify":
		ok, brokenAt, count, err := prov.Verify(ctx)
		if err != nil {
			fmt.Fprintf(os.Stderr, "verify error: %v\n", err)
			os.Exit(1)
		}
		_ = json.NewEncoder(os.Stdout).Encode(map[string]any{"ok": ok, "broken_at": brokenAt, "count": count})
		if !ok {
			os.Exit(2)
		}
	case "export":
		if err := prov.ExportJSONL(ctx, os.Stdout, *limit); err != nil {
			fmt.Fprintf(os.Stderr, "export error: %v\n", err)
			os.Exit(1)
		}
	default:
		fmt.Fprintf(os.Stderr, "unknown audit subcommand %q\n", sub)
		os.Exit(1)
	}
}

func runMCP(args []string) {
	fs := flag.NewFlagSet("mcp", flag.ExitOnError)
	dbPath := fs.String("db", filepath.Join(defaultDataDir(), "state.db"), "SQLite path")
	_ = fs.Parse(args)

	db, err := sqlite.Open(*dbPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "open db: %v\n", err)
		os.Exit(1)
	}
	defer db.Close()
	ctx := auth.WithPrincipal(context.Background(), auth.Principal{
		UserID:      "mcp-stdio",
		WorkspaceID: core.DefaultWorkspaceID,
		Kind:        "agent",
		Scopes:      []string{"read:*"},
	})
	red := redact.New()
	prov, err := provenance.New(ctx, db, red)
	if err != nil {
		fmt.Fprintf(os.Stderr, "provenance init: %v\n", err)
		os.Exit(1)
	}
	reg := tools.NewRegistry(db, policy.New(config.DefaultPolicyConfig()), prov, red)
	if err := mcpserver.RunStdio(ctx, reg, version); err != nil {
		fmt.Fprintf(os.Stderr, "mcp stdio error: %v\n", err)
		os.Exit(1)
	}
}
