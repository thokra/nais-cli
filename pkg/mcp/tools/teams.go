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

// registerTeamTools registers team-related tools.
func registerTeamTools(s *server.MCPServer, ctx *toolContext) {
	// list_teams tool
	listTeamsTool := mcp.NewTool("list_teams",
		mcp.WithDescription("List all Nais teams with their slug and purpose. If the server was started with --team flags, only those teams are returned. Returns an array of teams."),
	)
	s.AddTool(listTeamsTool, ctx.handleListTeams)

	// get_team tool
	getTeamTool := mcp.NewTool("get_team",
		mcp.WithDescription("Get detailed team information including purpose, Slack channel, membership status, and inventory counts (applications, jobs, databases, buckets, Kafka topics, etc)."),
		mcp.WithString("team_slug",
			mcp.Required(),
			mcp.Description("The team slug (unique identifier)"),
		),
	)
	s.AddTool(getTeamTool, ctx.handleGetTeam)

	// get_team_members tool
	getTeamMembersTool := mcp.NewTool("get_team_members",
		mcp.WithDescription("Get all members of a team with their name, email, and role (OWNER or MEMBER)."),
		mcp.WithString("team_slug",
			mcp.Required(),
			mcp.Description("The team slug (unique identifier)"),
		),
		mcp.WithNumber("limit",
			mcp.Description("Maximum number of members to return (default: 100)"),
		),
		mcp.WithString("cursor",
			mcp.Description("Pagination cursor for fetching next page"),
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

	// Get console URLs helper
	consoleURLs := ctx.getConsoleURLs(reqCtx)

	// If teams are restricted via flag, return only those
	if len(ctx.teams) > 0 {
		var result []map[string]any
		for _, slug := range ctx.teams {
			resp, err := ctx.client.GetTeam(reqCtx, slug)
			if err != nil {
				ctx.logger.Error("Failed to get team", "slug", slug, "error", err)
				continue
			}
			if resp != nil {
				team := map[string]any{
					"slug":    resp.Team.Slug,
					"purpose": resp.Team.Purpose,
				}
				if consoleURLs != nil {
					team["console_url"] = consoleURLs.Team(resp.Team.Slug)
				}
				result = append(result, team)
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

	var result []map[string]any
	for _, t := range resp.Teams.Nodes {
		team := map[string]any{
			"slug":    t.Slug,
			"purpose": t.Purpose,
		}
		if consoleURLs != nil {
			team["console_url"] = consoleURLs.Team(t.Slug)
		}
		result = append(result, team)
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

	teamSlug, err := req.RequireString("team_slug")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	ctx.logger.Debug("Executing get_team tool", "team_slug", teamSlug)

	// Check if team is in allowed list (if restricted)
	if len(ctx.teams) > 0 && !slices.Contains(ctx.teams, teamSlug) {
		return mcp.NewToolResultError(fmt.Sprintf("team %q is not accessible", teamSlug)), nil
	}

	resp, err := ctx.client.GetTeam(reqCtx, teamSlug)
	if err != nil {
		ctx.logger.Error("Failed to get team", "team_slug", teamSlug, "error", err)
		return mcp.NewToolResultError(fmt.Sprintf("failed to get team: %v", err)), nil
	}

	if resp == nil {
		return mcp.NewToolResultError(fmt.Sprintf("team %q not found", teamSlug)), nil
	}

	// Get console URLs helper
	consoleURLs := ctx.getConsoleURLs(reqCtx)

	team := resp.Team
	result := map[string]any{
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

	if consoleURLs != nil {
		result["console_url"] = consoleURLs.Team(team.Slug)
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

	teamSlug, err := req.RequireString("team_slug")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	cursor := req.GetString("cursor", "")
	limit := req.GetInt("limit", 100)

	ctx.logger.Debug("Executing get_team_members tool",
		"team_slug", teamSlug,
		"limit", limit,
		"cursor", cursor,
	)

	// Check if team is in allowed list (if restricted)
	if len(ctx.teams) > 0 && !slices.Contains(ctx.teams, teamSlug) {
		return mcp.NewToolResultError(fmt.Sprintf("team %q is not accessible", teamSlug)), nil
	}

	resp, err := ctx.client.GetTeamMembersPaginated(reqCtx, teamSlug, limit, cursor)
	if err != nil {
		ctx.logger.Error("Failed to get team members", "team_slug", teamSlug, "error", err)
		return mcp.NewToolResultError(fmt.Sprintf("failed to get team members: %v", err)), nil
	}

	var members []map[string]any
	for _, m := range resp.Team.Members.Nodes {
		members = append(members, map[string]any{
			"name":  m.User.Name,
			"email": m.User.Email,
			"role":  string(m.Role),
		})
	}

	result := map[string]any{
		"team_slug":   teamSlug,
		"members":     members,
		"total_count": resp.Team.Members.PageInfo.TotalCount,
	}

	if resp.Team.Members.PageInfo.HasNextPage {
		result["has_next_page"] = true
		result["next_cursor"] = resp.Team.Members.PageInfo.EndCursor
	}

	jsonData, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("failed to marshal result: %v", err)), nil
	}

	return mcp.NewToolResultText(string(jsonData)), nil
}
