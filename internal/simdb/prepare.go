package simdb

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Simulator connection name in solpraia-rust (config/database.rs).
const SimulatorConnection = "solpraia_rust_simulator"

// Config drives migrate:fresh + seed core before a load run.
type Config struct {
	RustRoot     string
	DatabaseURL  string
	SimulatorURL string
}

// Prepare drops simulator schema (migrate:fresh) and seeds plan/provider rows (core).
func Prepare(ctx context.Context, cfg Config) error {
	if cfg.SimulatorURL == "" {
		return fmt.Errorf("SOLPRAIA_SIMULATOR_DATABASE_URL is required")
	}
	if cfg.RustRoot == "" {
		return fmt.Errorf("SOLPRAIA_RUST_ROOT is empty and solpraia-rust was not found next to solpraia-go")
	}
	if _, err := os.Stat(filepath.Join(cfg.RustRoot, "Cargo.toml")); err != nil {
		return fmt.Errorf("solpraia-rust project not found at %s: %w", cfg.RustRoot, err)
	}

	if cfg.DatabaseURL == "" {
		cfg.DatabaseURL = swapDatabaseName(cfg.SimulatorURL, "solpraia_rust")
	}

	fmt.Printf("simulator: reset %s (migrate:fresh + db:seed core) via %s\n",
		redactURL(cfg.SimulatorURL), cfg.RustRoot)

	if err := runRust(ctx, cfg, "migrate:fresh", "--database="+SimulatorConnection, "--force"); err != nil {
		return fmt.Errorf("migrate:fresh: %w", err)
	}
	if err := runRust(ctx, cfg, "db:seed", "core", "--database="+SimulatorConnection, "--force"); err != nil {
		return fmt.Errorf("db:seed core: %w", err)
	}

	fmt.Println("simulator: banco pronto")
	return nil
}

func runRust(ctx context.Context, cfg Config, args ...string) error {
	bin := filepath.Join(cfg.RustRoot, "target", "debug", "solpraia-rust")
	var cmd *exec.Cmd
	if st, err := os.Stat(bin); err == nil && !st.IsDir() {
		cmd = exec.CommandContext(ctx, bin, args...)
	} else {
		cargoArgs := append([]string{"run", "--quiet", "--"}, args...)
		cmd = exec.CommandContext(ctx, "cargo", cargoArgs...)
	}
	cmd.Dir = cfg.RustRoot
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Env = rustEnv(cfg)
	return cmd.Run()
}

func rustEnv(cfg Config) []string {
	base := os.Environ()
	extra := []string{
		"DATABASE_URL=" + cfg.DatabaseURL,
		"DATABASE_URL_SIMULATOR=" + cfg.SimulatorURL,
		"SOLPRAIA_GO=false",
	}
	return append(base, extra...)
}

// ResolveRustRoot returns SOLPRAIA_RUST_ROOT or a sibling ../solpraia-rust from cwd.
func ResolveRustRoot() string {
	if v := strings.TrimSpace(os.Getenv("SOLPRAIA_RUST_ROOT")); v != "" {
		return v
	}
	cwd, err := os.Getwd()
	if err != nil {
		return ""
	}
	for _, rel := range []string{"../solpraia-rust", "solpraia-rust", "../../solpraia-rust"} {
		p := filepath.Clean(filepath.Join(cwd, rel))
		if _, err := os.Stat(filepath.Join(p, "Cargo.toml")); err == nil {
			return p
		}
	}
	return ""
}

func swapDatabaseName(url, dbName string) string {
	if i := strings.LastIndex(url, "/"); i >= 0 {
		rest := url[i+1:]
		if j := strings.Index(rest, "?"); j >= 0 {
			return url[:i+1] + dbName + "?" + rest[j+1:]
		}
		return url[:i+1] + dbName
	}
	return url
}

func redactURL(u string) string {
	at := strings.Index(u, "@")
	if at < 0 {
		return u
	}
	scheme := strings.Index(u, "://")
	if scheme < 0 {
		return u
	}
	return u[:scheme+3] + "***@" + u[at+1:]
}

// DefaultPrepareTimeout is the max time for migrate:fresh + seed on simulator startup.
const DefaultPrepareTimeout = 10 * time.Minute