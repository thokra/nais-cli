// Package tools provides MCP tool implementations for Nais operations.
package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// registerCostTools registers cost-related tools.
func registerCostTools(s *server.MCPServer, ctx *toolContext) {
	// get_team_cost tool
	getTeamCostTool := mcp.NewTool("get_team_cost",
		mcp.WithDescription("Get monthly cost summary for a team including total cost and daily cost series. Use this for high-level team cost overview."),
		mcp.WithString("team_slug",
			mcp.Required(),
			mcp.Description("The team slug to get cost information for"),
		),
	)
	s.AddTool(getTeamCostTool, ctx.handleGetTeamCost)

	// get_workload_costs tool
	getWorkloadCostsTool := mcp.NewTool("get_workload_costs",
		mcp.WithDescription("Get cost breakdown by individual workload (app or job) for a team, sorted by cost descending. Returns each workload's name, type, environment, and total cost for the period. Use this to identify the most expensive applications or jobs."),
		mcp.WithString("team_slug",
			mcp.Required(),
			mcp.Description("The team slug to get workload costs for"),
		),
		mcp.WithString("from",
			mcp.Description("Start date for cost period (YYYY-MM-DD). Defaults to 30 days ago."),
		),
		mcp.WithString("to",
			mcp.Description("End date for cost period (YYYY-MM-DD). Defaults to today."),
		),
		mcp.WithString("environment",
			mcp.Description("Filter by environment name (optional)"),
		),
	)
	s.AddTool(getWorkloadCostsTool, ctx.handleGetWorkloadCosts)
}

// handleGetTeamCost handles the get_team_cost tool.
func (ctx *toolContext) handleGetTeamCost(reqCtx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if !ctx.rateLimiter.Allow() {
		return mcp.NewToolResultError("rate limit exceeded, please try again later"), nil
	}

	teamSlug, err := req.RequireString("team_slug")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	ctx.logger.Debug("Executing get_team_cost tool", "team_slug", teamSlug)

	// Check if team is in allowed list (if restricted)
	if len(ctx.teams) > 0 && !slices.Contains(ctx.teams, teamSlug) {
		return mcp.NewToolResultError(fmt.Sprintf("team %q is not accessible", teamSlug)), nil
	}

	resp, err := ctx.client.GetTeamCost(reqCtx, teamSlug)
	if err != nil {
		ctx.logger.Error("Failed to get team cost", "team_slug", teamSlug, "error", err)
		return mcp.NewToolResultError(fmt.Sprintf("failed to get team cost: %v", err)), nil
	}

	// Get console URLs helper
	consoleURLs := ctx.getConsoleURLs(reqCtx)

	cost := resp.Team.Cost
	result := map[string]any{
		"team_slug":     teamSlug,
		"monthly_total": cost.MonthlySummary.Sum,
	}

	if consoleURLs != nil {
		result["console_url"] = consoleURLs.TeamCost(teamSlug)
	}

	// Add monthly series if available
	if len(cost.MonthlySummary.Series) > 0 {
		var series []map[string]any
		for _, sample := range cost.MonthlySummary.Series {
			series = append(series, map[string]any{
				"date": sample.Date,
				"cost": sample.Cost,
			})
		}
		result["monthly_series"] = series
	}

	jsonData, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("failed to marshal result: %v", err)), nil
	}

	return mcp.NewToolResultText(string(jsonData)), nil
}

// handleGetWorkloadCosts handles the get_workload_costs tool.
func (ctx *toolContext) handleGetWorkloadCosts(reqCtx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if !ctx.rateLimiter.Allow() {
		return mcp.NewToolResultError("rate limit exceeded, please try again later"), nil
	}

	teamSlug, err := req.RequireString("team_slug")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	// Parse date range (default to last 30 days)
	now := time.Now().UTC()
	to := now
	from := now.AddDate(0, 0, -30)

	if fromStr := req.GetString("from", ""); fromStr != "" {
		parsed, err := time.Parse("2006-01-02", fromStr)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("invalid 'from' date format, expected YYYY-MM-DD: %v", err)), nil
		}
		from = parsed
	}

	if toStr := req.GetString("to", ""); toStr != "" {
		parsed, err := time.Parse("2006-01-02", toStr)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("invalid 'to' date format, expected YYYY-MM-DD: %v", err)), nil
		}
		to = parsed
	}

	envFilter := req.GetString("environment", "")

	ctx.logger.Debug("Executing get_workload_costs tool",
		"team_slug", teamSlug,
		"from", from.Format("2006-01-02"),
		"to", to.Format("2006-01-02"),
		"environment", envFilter,
	)

	// Check if team is in allowed list (if restricted)
	if len(ctx.teams) > 0 && !slices.Contains(ctx.teams, teamSlug) {
		return mcp.NewToolResultError(fmt.Sprintf("team %q is not accessible", teamSlug)), nil
	}

	resp, err := ctx.client.GetTeamWorkloadCosts(reqCtx, teamSlug, from, to)
	if err != nil {
		ctx.logger.Error("Failed to get workload costs", "team_slug", teamSlug, "error", err)
		return mcp.NewToolResultError(fmt.Sprintf("failed to get workload costs: %v", err)), nil
	}

	// Aggregate costs per workload across all days
	type workloadCost struct {
		Name        string
		Type        string
		Environment string
		TotalCost   float64
	}

	// Map key: "env/type/name"
	workloadMap := make(map[string]*workloadCost)
	var totalCost float64

	for _, env := range resp.Team.Environments {
		envName := env.Environment.Name

		// Apply environment filter if specified
		if envFilter != "" && envName != envFilter {
			continue
		}

		for _, daySeries := range env.Cost.Daily.Series {
			for _, wl := range daySeries.Workloads {
				// Skip if workload is nil (can happen if workload data is unavailable)
				if wl.Workload == nil {
					totalCost += wl.Cost
					continue
				}

				key := fmt.Sprintf("%s/%s/%s", envName, wl.Workload.GetTypename(), wl.Workload.GetName())

				if existing, ok := workloadMap[key]; ok {
					existing.TotalCost += wl.Cost
				} else {
					workloadMap[key] = &workloadCost{
						Name:        wl.Workload.GetName(),
						Type:        wl.Workload.GetTypename(),
						Environment: envName,
						TotalCost:   wl.Cost,
					}
				}
				totalCost += wl.Cost
			}
		}
	}

	// Convert to slice and sort by cost (descending)
	workloads := make([]*workloadCost, 0, len(workloadMap))
	for _, wl := range workloadMap {
		workloads = append(workloads, wl)
	}
	sort.Slice(workloads, func(i, j int) bool {
		return workloads[i].TotalCost > workloads[j].TotalCost
	})

	// Get console URLs helper
	consoleURLs := ctx.getConsoleURLs(reqCtx)

	// Build result
	var workloadResults []map[string]any
	for _, wl := range workloads {
		workloadData := map[string]any{
			"name":        wl.Name,
			"type":        wl.Type,
			"environment": wl.Environment,
			"cost":        wl.TotalCost,
		}
		if consoleURLs != nil {
			if wl.Type == "Application" {
				workloadData["console_url"] = consoleURLs.ApplicationCost(teamSlug, wl.Environment, wl.Name)
			} else if wl.Type == "Job" {
				workloadData["console_url"] = consoleURLs.JobCost(teamSlug, wl.Environment, wl.Name)
			}
		}
		workloadResults = append(workloadResults, workloadData)
	}

	result := map[string]any{
		"team_slug":  teamSlug,
		"from":       from.Format("2006-01-02"),
		"to":         to.Format("2006-01-02"),
		"total_cost": totalCost,
		"workloads":  workloadResults,
	}

	if consoleURLs != nil {
		result["console_url"] = consoleURLs.TeamCost(teamSlug)
	}

	jsonData, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("failed to marshal result: %v", err)), nil
	}

	return mcp.NewToolResultText(string(jsonData)), nil
}
