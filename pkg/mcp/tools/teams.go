// Package tools provides MCP tool implementations for Nais operations.
package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// registerTeamTools registers team-related tools.
func registerTeamTools(s *server.MCPServer, ctx *toolContext) {
	// list_teams tool
	listTeamsTool := mcp.NewTool("list_teams",
		mcp.WithDescription("List all Nais teams. If --team flag was provided to the server, only those teams are returned."),
	)
	s.AddTool(listTeamsTool, ctx.handleListTeams)

	// get_team tool
	getTeamTool := mcp.NewTool("get_team",
		mcp.WithDescription("Get detailed information about a specific team"),
		mcp.WithString("slug",
			mcp.Required(),
			mcp.Description("The team slug (unique identifier)"),
		),
	)
	s.AddTool(getTeamTool, ctx.handleGetTeam)

	// get_team_members tool
	getTeamMembersTool := mcp.NewTool("get_team_members",
		mcp.WithDescription("Get the members of a specific team"),
		mcp.WithString("slug",
			mcp.Required(),
			mcp.Description("The team slug (unique identifier)"),
		),
	)
	s.AddTool(getTeamMembersTool, ctx.handleGetTeamMembers)
}

// handleListTeams handles the list_teams tool.
func (ctx *toolContext) handleListTeams(reqCtx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if !ctx.rateLimiter.Allow() {
		return mcp.NewToolResultError("rate limit exceeded, please try again later"), nil
	}

	ctx.logger.Debug("Executing list_teams tool")

	// If teams are restricted via flag, return only those
	if len(ctx.teams) > 0 {
		var result []map[string]interface{}
		for _, slug := range ctx.teams {
			resp, err := ctx.client.GetTeam(reqCtx, slug)
			if err != nil {
				ctx.logger.Error("Failed to get team", "slug", slug, "error", err)
				continue
			}
			if resp != nil {
				result = append(result, map[string]interface{}{
					"slug":    resp.Team.Slug,
					"purpose": resp.Team.Purpose,
				})
			}
		}

		jsonData, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("failed to marshal result: %v", err)), nil
		}
		return mcp.NewToolResultText(string(jsonData)), nil
	}

	// Otherwise, get all teams
	resp, err := ctx.client.ListTeams(reqCtx)
	if err != nil {
		ctx.logger.Error("Failed to list teams", "error", err)
		return mcp.NewToolResultError(fmt.Sprintf("failed to list teams: %v", err)), nil
	}

	var result []map[string]interface{}
	for _, t := range resp.Teams.Nodes {
		result = append(result, map[string]interface{}{
			"slug":    t.Slug,
			"purpose": t.Purpose,
		})
	}

	jsonData, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("failed to marshal result: %v", err)), nil
	}

	return mcp.NewToolResultText(string(jsonData)), nil
}

// handleGetTeam handles the get_team tool.
func (ctx *toolContext) handleGetTeam(reqCtx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if !ctx.rateLimiter.Allow() {
		return mcp.NewToolResultError("rate limit exceeded, please try again later"), nil
	}

	slug, err := req.RequireString("slug")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	ctx.logger.Debug("Executing get_team tool", "slug", slug)

	// Check if team is in allowed list (if restricted)
	if len(ctx.teams) > 0 && !contains(ctx.teams, slug) {
		return mcp.NewToolResultError(fmt.Sprintf("team %q is not accessible", slug)), nil
	}

	resp, err := ctx.client.GetTeam(reqCtx, slug)
	if err != nil {
		ctx.logger.Error("Failed to get team", "slug", slug, "error", err)
		return mcp.NewToolResultError(fmt.Sprintf("failed to get team: %v", err)), nil
	}

	if resp == nil {
		return mcp.NewToolResultError(fmt.Sprintf("team %q not found", slug)), nil
	}

	team := resp.Team
	result := map[string]interface{}{
		"slug":                 team.Slug,
		"purpose":              team.Purpose,
		"slack_channel":        team.SlackChannel,
		"deletion_in_progress": team.DeletionInProgress,
		"viewer_is_owner":      team.ViewerIsOwner,
		"viewer_is_member":     team.ViewerIsMember,
		"inventory_counts": map[string]int{
			"applications":         team.InventoryCounts.Applications.Total,
			"jobs":                 team.InventoryCounts.Jobs.Total,
			"sql_instances":        team.InventoryCounts.SqlInstances.Total,
			"buckets":              team.InventoryCounts.Buckets.Total,
			"bigquery_datasets":    team.InventoryCounts.BigQueryDatasets.Total,
			"kafka_topics":         team.InventoryCounts.KafkaTopics.Total,
			"opensearch_instances": team.InventoryCounts.OpenSearches.Total,
			"valkey_instances":     team.InventoryCounts.Valkeys.Total,
		},
	}

	jsonData, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("failed to marshal result: %v", err)), nil
	}

	return mcp.NewToolResultText(string(jsonData)), nil
}

// handleGetTeamMembers handles the get_team_members tool.
func (ctx *toolContext) handleGetTeamMembers(reqCtx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if !ctx.rateLimiter.Allow() {
		return mcp.NewToolResultError("rate limit exceeded, please try again later"), nil
	}

	slug, err := req.RequireString("slug")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	ctx.logger.Debug("Executing get_team_members tool", "slug", slug)

	// Check if team is in allowed list (if restricted)
	if len(ctx.teams) > 0 && !contains(ctx.teams, slug) {
		return mcp.NewToolResultError(fmt.Sprintf("team %q is not accessible", slug)), nil
	}

	members, err := ctx.client.GetTeamMembers(reqCtx, slug)
	if err != nil {
		ctx.logger.Error("Failed to get team members", "slug", slug, "error", err)
		return mcp.NewToolResultError(fmt.Sprintf("failed to get team members: %v", err)), nil
	}

	var result []map[string]interface{}
	for _, m := range members {
		result = append(result, map[string]interface{}{
			"name":  m.User.Name,
			"email": m.User.Email,
			"role":  string(m.Role),
		})
	}

	jsonData, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("failed to marshal result: %v", err)), nil
	}

	return mcp.NewToolResultText(string(jsonData)), nil
}

// contains checks if a slice contains a string.
func contains(slice []string, str string) bool {
	for _, s := range slice {
		if s == str {
			return true
		}
	}
	return false
}
