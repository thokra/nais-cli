// Package tools provides MCP tool implementations for Nais operations.
package tools

import (
	"log/slog"

	"github.com/mark3labs/mcp-go/server"
	"github.com/nais/cli/pkg/mcp/client"
)

// RateLimiter defines the interface for rate limiting.
type RateLimiter interface {
	Allow() bool
}

// RegisterTools registers all MCP tools with the server.
func RegisterTools(s *server.MCPServer, c client.Client, rateLimiter RateLimiter, teams []string, logger *slog.Logger) {
	ctx := &toolContext{
		client:      c,
		rateLimiter: rateLimiter,
		teams:       teams,
		logger:      logger,
	}

	// Register user tools
	registerUserTools(s, ctx)

	// Register team tools
	registerTeamTools(s, ctx)

	// Register application tools
	registerApplicationTools(s, ctx)

	// Register environment tools
	registerEnvironmentTools(s, ctx)
}

// toolContext holds shared dependencies for tool handlers.
type toolContext struct {
	client      client.Client
	rateLimiter RateLimiter
	teams       []string
	logger      *slog.Logger
}
