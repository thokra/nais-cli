// Package tools provides MCP tool implementations for Nais operations.
package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/nais/cli/internal/naisapi/gql"
)

// registerApplicationTools registers application-related tools.
func registerApplicationTools(s *server.MCPServer, ctx *toolContext) {
	// list_applications tool
	listApplicationsTool := mcp.NewTool("list_applications",
		mcp.WithDescription("List applications for a team"),
		mcp.WithString("team_slug",
			mcp.Required(),
			mcp.Description("The team slug to list applications for"),
		),
		mcp.WithString("environment",
			mcp.Description("Filter by environment name (optional)"),
		),
	)
	s.AddTool(listApplicationsTool, ctx.handleListApplications)

	// get_application tool
	getApplicationTool := mcp.NewTool("get_application",
		mcp.WithDescription("Get detailed information about a specific application"),
		mcp.WithString("team_slug",
			mcp.Required(),
			mcp.Description("The team slug that owns the application"),
		),
		mcp.WithString("name",
			mcp.Required(),
			mcp.Description("The application name"),
		),
		mcp.WithString("environment",
			mcp.Required(),
			mcp.Description("The environment name"),
		),
	)
	s.AddTool(getApplicationTool, ctx.handleGetApplication)
}

// handleListApplications handles the list_applications tool.
func (ctx *toolContext) handleListApplications(reqCtx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if !ctx.rateLimiter.Allow() {
		return mcp.NewToolResultError("rate limit exceeded, please try again later"), nil
	}

	teamSlug, err := req.RequireString("team_slug")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	environment := req.GetString("environment", "")

	ctx.logger.Debug("Executing list_applications tool", "team_slug", teamSlug, "environment", environment)

	// Check if team is in allowed list (if restricted)
	if len(ctx.teams) > 0 && !contains(ctx.teams, teamSlug) {
		return mcp.NewToolResultError(fmt.Sprintf("team %q is not accessible", teamSlug)), nil
	}

	// Build filter (use zero-value if no environment filter)
	filter := gql.TeamApplicationsFilter{}
	if environment != "" {
		filter.Environments = []string{environment}
	}

	resp, err := ctx.client.ListApplications(reqCtx, teamSlug, gql.ApplicationOrder{}, filter)
	if err != nil {
		ctx.logger.Error("Failed to list applications", "team_slug", teamSlug, "error", err)
		return mcp.NewToolResultError(fmt.Sprintf("failed to list applications: %v", err)), nil
	}

	var result []map[string]interface{}
	for _, app := range resp.Team.Applications.Nodes {
		appData := map[string]interface{}{
			"name":        app.Name,
			"environment": app.TeamEnvironment.Environment.Name,
			"state":       string(app.State),
		}

		// Add deployment info if available
		if len(app.Deployments.Nodes) > 0 {
			appData["last_deployed"] = app.Deployments.Nodes[0].CreatedAt
		}

		// Add instance status
		instanceStates := make(map[string]int)
		for _, inst := range app.Instances.Nodes {
			state := string(inst.Status.State)
			instanceStates[state]++
		}
		if len(instanceStates) > 0 {
			appData["instance_states"] = instanceStates
		}

		result = append(result, appData)
	}

	jsonData, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("failed to marshal result: %v", err)), nil
	}

	return mcp.NewToolResultText(string(jsonData)), nil
}

// handleGetApplication handles the get_application tool.
func (ctx *toolContext) handleGetApplication(reqCtx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if !ctx.rateLimiter.Allow() {
		return mcp.NewToolResultError("rate limit exceeded, please try again later"), nil
	}

	teamSlug, err := req.RequireString("team_slug")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	name, err := req.RequireString("name")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	environment, err := req.RequireString("environment")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	ctx.logger.Debug("Executing get_application tool", "team_slug", teamSlug, "name", name, "environment", environment)

	// Check if team is in allowed list (if restricted)
	if len(ctx.teams) > 0 && !contains(ctx.teams, teamSlug) {
		return mcp.NewToolResultError(fmt.Sprintf("team %q is not accessible", teamSlug)), nil
	}

	app, err := ctx.client.GetApplication(reqCtx, teamSlug, name, environment)
	if err != nil {
		ctx.logger.Error("Failed to get application", "team_slug", teamSlug, "name", name, "environment", environment, "error", err)
		return mcp.NewToolResultError(fmt.Sprintf("failed to get application: %v", err)), nil
	}

	if app == nil {
		return mcp.NewToolResultError(fmt.Sprintf("application %q not found in team %q environment %q", name, teamSlug, environment)), nil
	}

	result := map[string]interface{}{
		"name":        app.Name,
		"team_slug":   app.TeamSlug,
		"environment": app.Environment,
		"state":       string(app.State),
		"image":       app.Image,
	}

	if len(app.Ingresses) > 0 {
		result["ingresses"] = app.Ingresses
	}

	// Add instance information
	if len(app.Instances) > 0 {
		var instances []map[string]interface{}
		for _, inst := range app.Instances {
			instances = append(instances, map[string]interface{}{
				"name":     inst.Name,
				"status":   string(inst.Status),
				"restarts": inst.Restarts,
				"created":  inst.Created,
				"message":  inst.Message,
			})
		}
		result["instances"] = instances
	}

	jsonData, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("failed to marshal result: %v", err)), nil
	}

	return mcp.NewToolResultText(string(jsonData)), nil
}
