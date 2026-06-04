//go:build tools
// +build tools

// This file ensures required dependencies remain in go.mod
// even before they are imported in application code.
// These will be used in subsequent implementation tasks.
package tools

import (
	_ "github.com/golang-jwt/jwt/v5"
	_ "github.com/jackc/pgx/v5"
	_ "github.com/redis/go-redis/v9"
)
