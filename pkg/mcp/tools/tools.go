// Package tools provides MCP tool implementations for Nais operations.
package tools

import (
	"context"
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
	logger.Debug("Starting tool registration")

	ctx := &toolContext{
		client:      c,
		rateLimiter: rateLimiter,
		teams:       teams,
		logger:      logger,
	}

	// Register user tools
	logger.Debug("Registering user tools")
	registerUserTools(s, ctx)

	// Register team tools
	logger.Debug("Registering team tools")
	registerTeamTools(s, ctx)

	// Register application tools
	logger.Debug("Registering application tools")
	registerApplicationTools(s, ctx)

	// Register job tools
	logger.Debug("Registering job tools")
	registerJobTools(s, ctx)

	// Register environment tools
	logger.Debug("Registering environment tools")
	registerEnvironmentTools(s, ctx)

	// Register deployment tools
	logger.Debug("Registering deployment tools")
	registerDeploymentTools(s, ctx)

	// Register vulnerability tools
	logger.Debug("Registering vulnerability tools")
	registerVulnerabilityTools(s, ctx)

	// Register alert tools
	logger.Debug("Registering alert tools")
	registerAlertTools(s, ctx)

	// Register issue tools
	logger.Debug("Registering issue tools")
	registerIssueTools(s, ctx)

	// Register cost tools
	logger.Debug("Registering cost tools")
	registerCostTools(s, ctx)

	// Register search tools
	logger.Debug("Registering search tools")
	registerSearchTools(s, ctx)

	// Register utilization tools
	logger.Debug("Registering utilization tools")
	registerUtilizationTools(s, ctx)

	// Register schema exploration tools
	logger.Debug("Registering schema tools")
	registerSchemaTools(s, ctx)

	logger.Debug("All tools registered successfully")
}

// toolContext holds shared dependencies for tool handlers.
type toolContext struct {
	client      client.Client
	rateLimiter RateLimiter
	teams       []string
	logger      *slog.Logger
}

// getConsoleURLs returns a ConsoleURLs helper for generating console links.
// Returns nil if the console URL cannot be determined.
func (ctx *toolContext) getConsoleURLs(reqCtx context.Context) *client.ConsoleURLs {
	baseURL, err := ctx.client.GetConsoleURL(reqCtx)
	if err != nil {
		ctx.logger.Debug("Failed to get console URL", "error", err)
		return nil
	}
	return &client.ConsoleURLs{BaseURL: baseURL}
}
