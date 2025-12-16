// Package tools provides MCP tool implementations for Nais operations.
package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// registerUserTools registers user-related tools.
func registerUserTools(s *server.MCPServer, ctx *toolContext) {
	// whoami tool
	whoamiTool := mcp.NewTool("whoami",
		mcp.WithDescription("Get the currently authenticated user's name and email. Use this to verify authentication and understand the current user context."),
	)
	s.AddTool(whoamiTool, ctx.handleWhoami)

	// get_user_teams tool
	getUserTeamsTool := mcp.NewTool("get_user_teams",
		mcp.WithDescription("Get all teams the current user is a member of, including their role (owner or member) in each team. Use this to discover which teams the user has access to."),
	)
	s.AddTool(getUserTeamsTool, ctx.handleGetUserTeams)
}

// handleWhoami handles the whoami tool.
func (ctx *toolContext) handleWhoami(reqCtx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if !ctx.rateLimiter.Allow() {
		return mcp.NewToolResultError("rate limit exceeded, please try again later"), nil
	}

	ctx.logger.Debug("Executing whoami tool")

	user, err := ctx.client.GetCurrentUser(reqCtx)
	if err != nil {
		ctx.logger.Error("Failed to get current user", "error", err)
		return mcp.NewToolResultError(fmt.Sprintf("failed to get current user: %v", err)), nil
	}

	result := map[string]any{
		"name":  user.Name,
		"email": user.Email,
	}

	jsonData, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("failed to marshal result: %v", err)), nil
	}

	return mcp.NewToolResultText(string(jsonData)), nil
}

// handleGetUserTeams handles the get_user_teams tool.
func (ctx *toolContext) handleGetUserTeams(reqCtx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if !ctx.rateLimiter.Allow() {
		return mcp.NewToolResultError("rate limit exceeded, please try again later"), nil
	}

	ctx.logger.Debug("Executing get_user_teams tool")

	teams, err := ctx.client.GetUserTeams(reqCtx)
	if err != nil {
		ctx.logger.Error("Failed to get user teams", "error", err)
		return mcp.NewToolResultError(fmt.Sprintf("failed to get user teams: %v", err)), nil
	}

	// Transform to a simpler structure for output
	var result []map[string]any
	for _, tm := range teams {
		result = append(result, map[string]any{
			"slug":    tm.Team.Slug,
			"purpose": tm.Team.Purpose,
			"role":    string(tm.Role),
		})
	}

	jsonData, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("failed to marshal result: %v", err)), nil
	}

	return mcp.NewToolResultText(string(jsonData)), nil
}
