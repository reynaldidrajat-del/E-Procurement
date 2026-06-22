package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/nicofx/e-procurement/backend/pkg/config"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: applymigration <migration.sql> [migration.sql...]")
		os.Exit(2)
	}

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "load config: %v\n", err)
		os.Exit(1)
	}

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, cfg.Database.DSN())
	if err != nil {
		fmt.Fprintf(os.Stderr, "connect database: %v\n", err)
		os.Exit(1)
	}
	defer conn.Close(ctx)

	paths := append([]string(nil), os.Args[1:]...)
	sort.Strings(paths)

	for _, path := range paths {
		sql, err := os.ReadFile(path)
		if err != nil {
			fmt.Fprintf(os.Stderr, "read %s: %v\n", path, err)
			os.Exit(1)
		}

		script := strings.TrimSpace(string(sql))
		if script == "" {
			fmt.Printf("skipped empty migration %s\n", filepath.Clean(path))
			continue
		}

		if _, err := conn.PgConn().Exec(ctx, "BEGIN;\n"+script+"\nCOMMIT;").ReadAll(); err != nil {
			fmt.Fprintf(os.Stderr, "apply %s: %v\n", path, err)
			os.Exit(1)
		}

		fmt.Printf("applied %s\n", filepath.Clean(path))
	}
}
