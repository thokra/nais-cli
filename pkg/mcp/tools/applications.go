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

// registerApplicationTools registers application-related tools.
func registerApplicationTools(s *server.MCPServer, ctx *toolContext) {
	// list_applications tool
	listAppsTool := mcp.NewTool("list_applications",
		mcp.WithDescription("List applications for a team with their name, environment, and state (RUNNING, FAILING, UNKNOWN, etc). Supports pagination and filtering by environment."),
		mcp.WithString("team_slug",
			mcp.Required(),
			mcp.Description("The team slug to list applications for"),
		),
		mcp.WithString("environment",
			mcp.Description("Filter by environment name (optional)"),
		),
		mcp.WithString("order_by",
			mcp.Description("Order by field: NAME, ENVIRONMENT, STATE, DEPLOYMENT_TIME, ISSUES (optional)"),
		),
		mcp.WithString("order_direction",
			mcp.Description("Order direction: ASC or DESC (default: ASC)"),
		),
		mcp.WithNumber("limit",
			mcp.Description("Maximum number of applications to return (default: 20)"),
		),
		mcp.WithString("cursor",
			mcp.Description("Pagination cursor for fetching next page"),
		),
	)
	s.AddTool(listAppsTool, ctx.handleListApplications)

	// get_application tool
	getAppTool := mcp.NewTool("get_application",
		mcp.WithDescription("Get detailed application information including image, ingresses, resource requests/limits, scaling configuration, vulnerability summary, running instances with their status, and recent deployments."),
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
	s.AddTool(getAppTool, ctx.handleGetApplication)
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
	orderBy := req.GetString("order_by", "")
	orderDirection := req.GetString("order_direction", "ASC")
	cursor := req.GetString("cursor", "")

	limit := 20
	if l := req.GetString("limit", ""); l != "" {
		// Try to parse as number
		var n float64
		if _, err := fmt.Sscanf(l, "%f", &n); err == nil && n > 0 {
			limit = int(n)
		}
	}

	ctx.logger.Debug("Executing list_applications tool",
		"team_slug", teamSlug,
		"environment", environment,
		"order_by", orderBy,
		"order_direction", orderDirection,
		"limit", limit,
		"cursor", cursor,
	)

	// Check if team is in allowed list (if restricted)
	if len(ctx.teams) > 0 && !slices.Contains(ctx.teams, teamSlug) {
		return mcp.NewToolResultError(fmt.Sprintf("team %q is not accessible", teamSlug)), nil
	}

	resp, err := ctx.client.ListApplicationsPaginated(reqCtx, teamSlug, limit, cursor, orderBy, orderDirection, environment)
	if err != nil {
		ctx.logger.Error("Failed to list applications", "team_slug", teamSlug, "error", err)
		return mcp.NewToolResultError(fmt.Sprintf("failed to list applications: %v", err)), nil
	}

	// Get console URLs helper
	consoleURLs := ctx.getConsoleURLs(reqCtx)

	var apps []map[string]any
	for _, app := range resp.Team.Applications.Nodes {
		appData := map[string]any{
			"name":        app.Name,
			"environment": app.TeamEnvironment.Environment.Name,
			"state":       string(app.State),
		}
		if consoleURLs != nil {
			appData["console_url"] = consoleURLs.Application(teamSlug, app.TeamEnvironment.Environment.Name, app.Name)
		}
		apps = append(apps, appData)
	}

	result := map[string]any{
		"team_slug":    teamSlug,
		"applications": apps,
		"total_count":  resp.Team.Applications.PageInfo.TotalCount,
	}

	if resp.Team.Applications.PageInfo.HasNextPage {
		result["has_next_page"] = true
		result["next_cursor"] = resp.Team.Applications.PageInfo.EndCursor
	}

	if consoleURLs != nil {
		result["console_url"] = consoleURLs.TeamApplications(teamSlug)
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
	if len(ctx.teams) > 0 && !slices.Contains(ctx.teams, teamSlug) {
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

	// Get console URLs helper
	consoleURLs := ctx.getConsoleURLs(reqCtx)

	result := map[string]any{
		"name":        app.Name,
		"team_slug":   app.TeamSlug,
		"environment": app.Environment,
		"state":       string(app.State),
	}

	if consoleURLs != nil {
		result["console_url"] = consoleURLs.Application(app.TeamSlug, app.Environment, app.Name)
		result["logs_url"] = consoleURLs.ApplicationLogs(app.TeamSlug, app.Environment, app.Name)
		result["manifest_url"] = consoleURLs.ApplicationManifest(app.TeamSlug, app.Environment, app.Name)
		result["deploys_url"] = consoleURLs.ApplicationDeploys(app.TeamSlug, app.Environment, app.Name)
	}

	// Add image info
	if app.Image != "" {
		result["image"] = map[string]any{
			"name": app.Image,
			"tag":  app.ImageTag,
		}
	}

	if len(app.Ingresses) > 0 {
		result["ingresses"] = app.Ingresses
	}

	// Add resource information
	if app.Resources != nil {
		result["resources"] = map[string]any{
			"requests": map[string]any{
				"cpu":    app.Resources.RequestsCPU,
				"memory": app.Resources.RequestsMemory,
			},
			"limits": map[string]any{
				"cpu":    app.Resources.LimitsCPU,
				"memory": app.Resources.LimitsMemory,
			},
			"scaling": map[string]any{
				"min_instances": app.Resources.MinInstances,
				"max_instances": app.Resources.MaxInstances,
			},
		}
	}

	// Add vulnerability information
	if app.Vulnerabilities != nil {
		vulnData := map[string]any{
			"total":      app.Vulnerabilities.Total,
			"critical":   app.Vulnerabilities.Critical,
			"high":       app.Vulnerabilities.High,
			"medium":     app.Vulnerabilities.Medium,
			"low":        app.Vulnerabilities.Low,
			"unassigned": app.Vulnerabilities.Unassigned,
			"risk_score": app.Vulnerabilities.RiskScore,
		}
		if consoleURLs != nil {
			vulnData["console_url"] = consoleURLs.ApplicationVulnerabilities(app.TeamSlug, app.Environment, app.Name)
		}
		result["vulnerabilities"] = vulnData
	}

	// Add instance information
	if len(app.Instances) > 0 {
		var instances []map[string]any
		for _, inst := range app.Instances {
			instData := map[string]any{
				"name":     inst.Name,
				"status":   string(inst.Status),
				"restarts": inst.Restarts,
				"created":  inst.Created,
			}
			if inst.Message != "" {
				instData["message"] = inst.Message
			}
			instances = append(instances, instData)
		}
		result["instances"] = instances
	}

	// Add deployment information
	if len(app.Deployments) > 0 {
		var deployments []map[string]any
		for _, dep := range app.Deployments {
			depData := map[string]any{
				"id":         dep.ID,
				"created_at": dep.CreatedAt,
				"repository": dep.Repository,
				"commit_sha": dep.CommitSha,
				"status":     dep.Status,
			}
			if dep.Deployer != "" {
				depData["deployer"] = dep.Deployer
			}
			deployments = append(deployments, depData)
		}
		result["recent_deployments"] = deployments
	}

	jsonData, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("failed to marshal result: %v", err)), nil
	}

	return mcp.NewToolResultText(string(jsonData)), nil
}
