// Package tools provides MCP tool implementations for Nais operations.
package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// registerDeploymentTools registers deployment-related tools.
func registerDeploymentTools(s *server.MCPServer, ctx *toolContext) {
	// list_deployments tool
	listDeploymentsTool := mcp.NewTool("list_deployments",
		mcp.WithDescription("List recent deployments for a team with deployment ID, timestamp, environment, repository, commit SHA, and deployer. Supports pagination. Use this to track deployment history and identify who deployed what."),
		mcp.WithString("team_slug",
			mcp.Required(),
			mcp.Description("The team slug to list deployments for"),
		),
		mcp.WithNumber("limit",
			mcp.Description("Maximum number of deployments to return (default: 20)"),
		),
		mcp.WithString("cursor",
			mcp.Description("Pagination cursor for fetching next page"),
		),
	)
	s.AddTool(listDeploymentsTool, ctx.handleListDeployments)
}

// handleListDeployments handles the list_deployments tool.
func (ctx *toolContext) handleListDeployments(reqCtx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if !ctx.rateLimiter.Allow() {
		return mcp.NewToolResultError("rate limit exceeded, please try again later"), nil
	}

	teamSlug, err := req.RequireString("team_slug")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	cursor := req.GetString("cursor", "")

	limit := 20
	if l := req.GetString("limit", ""); l != "" {
		var n float64
		if _, err := fmt.Sscanf(l, "%f", &n); err == nil && n > 0 {
			limit = int(n)
		}
	}

	ctx.logger.Debug("Executing list_deployments tool",
		"team_slug", teamSlug,
		"limit", limit,
		"cursor", cursor,
	)

	// Check if team is in allowed list (if restricted)
	if len(ctx.teams) > 0 && !slices.Contains(ctx.teams, teamSlug) {
		return mcp.NewToolResultError(fmt.Sprintf("team %q is not accessible", teamSlug)), nil
	}

	resp, err := ctx.client.ListDeploymentsPaginated(reqCtx, teamSlug, limit, cursor)
	if err != nil {
		ctx.logger.Error("Failed to list deployments", "team_slug", teamSlug, "error", err)
		return mcp.NewToolResultError(fmt.Sprintf("failed to list deployments: %v", err)), nil
	}

	// Get console URLs helper
	consoleURLs := ctx.getConsoleURLs(reqCtx)

	var deployments []map[string]any
	for _, dep := range resp.Team.Deployments.Nodes {
		depData := map[string]any{
			"id":          dep.Id,
			"created_at":  dep.CreatedAt,
			"environment": dep.EnvironmentName,
			"repository":  dep.Repository,
			"commit_sha":  dep.CommitSha,
		}
		if dep.DeployerUsername != "" {
			depData["deployer"] = dep.DeployerUsername
		}
		deployments = append(deployments, depData)
	}

	result := map[string]any{
		"team_slug":   teamSlug,
		"deployments": deployments,
		"total_count": resp.Team.Deployments.PageInfo.TotalCount,
	}

	if resp.Team.Deployments.PageInfo.HasNextPage {
		result["has_next_page"] = true
		result["next_cursor"] = resp.Team.Deployments.PageInfo.EndCursor
	}

	if consoleURLs != nil {
		result["console_url"] = consoleURLs.TeamDeployments(teamSlug)
	}

	jsonData, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("failed to marshal result: %v", err)), nil
	}

	return mcp.NewToolResultText(string(jsonData)), nil
}
