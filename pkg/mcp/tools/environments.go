// Package tools provides MCP tool implementations for Nais operations.
package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// registerEnvironmentTools registers environment-related tools.
func registerEnvironmentTools(s *server.MCPServer, ctx *toolContext) {
	// list_environments tool
	listEnvironmentsTool := mcp.NewTool("list_environments",
		mcp.WithDescription("List all available Nais environments (e.g., dev, prod). Environments are clusters where applications and jobs can be deployed."),
	)
	s.AddTool(listEnvironmentsTool, ctx.handleListEnvironments)
}

// handleListEnvironments handles the list_environments tool.
func (ctx *toolContext) handleListEnvironments(reqCtx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if !ctx.rateLimiter.Allow() {
		return mcp.NewToolResultError("rate limit exceeded, please try again later"), nil
	}

	ctx.logger.Debug("Executing list_environments tool")

	resp, err := ctx.client.ListEnvironments(reqCtx)
	if err != nil {
		ctx.logger.Error("Failed to list environments", "error", err)
		return mcp.NewToolResultError(fmt.Sprintf("failed to list environments: %v", err)), nil
	}

	var result []map[string]any
	for _, env := range resp.Environments.Nodes {
		result = append(result, map[string]any{
			"name": env.Name,
		})
	}

	jsonData, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("failed to marshal result: %v", err)), nil
	}

	return mcp.NewToolResultText(string(jsonData)), nil
}
