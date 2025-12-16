// Package tools provides MCP tool implementations for Nais operations.
package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/nais/cli/internal/naisapi/gql"
)

// registerAlertTools registers alert-related tools.
func registerAlertTools(s *server.MCPServer, ctx *toolContext) {
	// list_alerts tool
	listAlertsTool := mcp.NewTool("list_alerts",
		mcp.WithDescription("List Prometheus alerts for a team including firing, pending, and inactive alerts. Returns alert name, state, environment, query, duration, and alarm details for firing alerts. Use this to monitor team health and identify active issues."),
		mcp.WithString("team_slug",
			mcp.Required(),
			mcp.Description("The team slug to list alerts for"),
		),
		mcp.WithString("environment",
			mcp.Description("Filter by environment name (optional)"),
		),
		mcp.WithString("state",
			mcp.Description("Filter by alert state: FIRING, PENDING, or INACTIVE (optional)"),
		),
		mcp.WithNumber("limit",
			mcp.Description("Maximum number of alerts to return (default: 50)"),
		),
	)
	s.AddTool(listAlertsTool, ctx.handleListAlerts)
}

// handleListAlerts handles the list_alerts tool.
func (ctx *toolContext) handleListAlerts(reqCtx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if !ctx.rateLimiter.Allow() {
		return mcp.NewToolResultError("rate limit exceeded, please try again later"), nil
	}

	teamSlug, err := req.RequireString("team_slug")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	environment := req.GetString("environment", "")
	stateStr := req.GetString("state", "")

	limit := 50
	if l := req.GetString("limit", ""); l != "" {
		var n float64
		if _, err := fmt.Sscanf(l, "%f", &n); err == nil && n > 0 {
			limit = int(n)
		}
	}

	// Parse state filter
	var stateFilter []gql.AlertState
	if stateStr != "" {
		state := gql.AlertState(stateStr)
		stateFilter = []gql.AlertState{state}
	}

	ctx.logger.Debug("Executing list_alerts tool",
		"team_slug", teamSlug,
		"environment", environment,
		"state", stateStr,
		"limit", limit,
	)

	// Check if team is in allowed list (if restricted)
	if len(ctx.teams) > 0 && !slices.Contains(ctx.teams, teamSlug) {
		return mcp.NewToolResultError(fmt.Sprintf("team %q is not accessible", teamSlug)), nil
	}

	resp, err := ctx.client.GetTeamAlerts(reqCtx, teamSlug, limit, environment, stateFilter)
	if err != nil {
		ctx.logger.Error("Failed to get team alerts", "team_slug", teamSlug, "error", err)
		return mcp.NewToolResultError(fmt.Sprintf("failed to get team alerts: %v", err)), nil
	}

	// Get console URLs helper
	consoleURLs := ctx.getConsoleURLs(reqCtx)

	// Build alerts list
	var alerts []map[string]any
	for _, node := range resp.Team.Alerts.Nodes {
		alert := map[string]any{
			"id":       node.GetId(),
			"name":     node.GetName(),
			"state":    string(node.GetState()),
			"query":    node.GetQuery(),
			"duration": node.GetDuration(),
		}

		// Get environment from teamEnvironment
		alert["environment"] = node.GetTeamEnvironment().Environment.Name

		// Type assert to PrometheusAlert to get additional fields
		if pa, ok := node.(*gql.GetTeamAlertsTeamAlertsAlertConnectionNodesPrometheusAlert); ok {
			alert["rule_group"] = pa.RuleGroup

			// Add alarms if present (only for firing alerts)
			if len(pa.Alarms) > 0 {
				var alarms []map[string]any
				for _, alarm := range pa.Alarms {
					alarmData := map[string]any{
						"action":      alarm.Action,
						"consequence": alarm.Consequence,
						"summary":     alarm.Summary,
						"state":       string(alarm.State),
						"value":       alarm.Value,
						"since":       alarm.Since,
					}
					alarms = append(alarms, alarmData)
				}
				alert["alarms"] = alarms
			}
		}

		alerts = append(alerts, alert)
	}

	result := map[string]any{
		"team_slug":   teamSlug,
		"alerts":      alerts,
		"total_count": resp.Team.Alerts.PageInfo.TotalCount,
	}

	if resp.Team.Alerts.PageInfo.HasNextPage {
		result["has_next_page"] = true
		result["next_cursor"] = resp.Team.Alerts.PageInfo.EndCursor
	}

	if consoleURLs != nil {
		result["console_url"] = consoleURLs.TeamAlerts(teamSlug)
	}

	jsonData, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("failed to marshal result: %v", err)), nil
	}

	return mcp.NewToolResultText(string(jsonData)), nil
}
