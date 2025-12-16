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

// registerVulnerabilityTools registers vulnerability-related tools.
func registerVulnerabilityTools(s *server.MCPServer, ctx *toolContext) {
	// get_team_vulnerabilities tool
	getTeamVulnerabilitiesTool := mcp.NewTool("get_team_vulnerabilities",
		mcp.WithDescription("Get vulnerability summary for a team including counts by severity (critical, high, medium, low, unassigned), overall risk score, SBOM count, and coverage percentage."),
		mcp.WithString("team_slug",
			mcp.Required(),
			mcp.Description("The team slug to get vulnerabilities for"),
		),
	)
	s.AddTool(getTeamVulnerabilitiesTool, ctx.handleGetTeamVulnerabilities)

	// get_app_vulnerabilities tool
	getAppVulnerabilitiesTool := mcp.NewTool("get_app_vulnerabilities",
		mcp.WithDescription("Get detailed vulnerability information for an application's container image. Returns individual vulnerabilities with CVE identifiers, severity, description, affected package, and links to vulnerability details."),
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
			mcp.Description("The environment name (e.g., dev, prod)"),
		),
		mcp.WithNumber("limit",
			mcp.Description("Maximum number of vulnerabilities to return (default: 50)"),
		),
		mcp.WithString("severity",
			mcp.Description("Filter by severity: CRITICAL, HIGH, MEDIUM, LOW, or UNASSIGNED (optional)"),
		),
	)
	s.AddTool(getAppVulnerabilitiesTool, ctx.handleGetAppVulnerabilities)

	// get_job_vulnerabilities tool
	getJobVulnerabilitiesTool := mcp.NewTool("get_job_vulnerabilities",
		mcp.WithDescription("Get detailed vulnerability information for a job's container image. Returns individual vulnerabilities with CVE identifiers, severity, description, affected package, and links to vulnerability details."),
		mcp.WithString("team_slug",
			mcp.Required(),
			mcp.Description("The team slug that owns the job"),
		),
		mcp.WithString("name",
			mcp.Required(),
			mcp.Description("The job name"),
		),
		mcp.WithString("environment",
			mcp.Required(),
			mcp.Description("The environment name (e.g., dev, prod)"),
		),
		mcp.WithNumber("limit",
			mcp.Description("Maximum number of vulnerabilities to return (default: 50)"),
		),
		mcp.WithString("severity",
			mcp.Description("Filter by severity: CRITICAL, HIGH, MEDIUM, LOW, or UNASSIGNED (optional)"),
		),
	)
	s.AddTool(getJobVulnerabilitiesTool, ctx.handleGetJobVulnerabilities)
}

// handleGetTeamVulnerabilities handles the get_team_vulnerabilities tool.
func (ctx *toolContext) handleGetTeamVulnerabilities(reqCtx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if !ctx.rateLimiter.Allow() {
		return mcp.NewToolResultError("rate limit exceeded, please try again later"), nil
	}

	teamSlug, err := req.RequireString("team_slug")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	ctx.logger.Debug("Executing get_team_vulnerabilities tool", "team_slug", teamSlug)

	// Check if team is in allowed list (if restricted)
	if len(ctx.teams) > 0 && !slices.Contains(ctx.teams, teamSlug) {
		return mcp.NewToolResultError(fmt.Sprintf("team %q is not accessible", teamSlug)), nil
	}

	resp, err := ctx.client.GetTeamVulnerabilitySummary(reqCtx, teamSlug, gql.TeamVulnerabilitySummaryFilter{})
	if err != nil {
		ctx.logger.Error("Failed to get team vulnerabilities", "team_slug", teamSlug, "error", err)
		return mcp.NewToolResultError(fmt.Sprintf("failed to get team vulnerabilities: %v", err)), nil
	}

	// Get console URLs helper
	consoleURLs := ctx.getConsoleURLs(reqCtx)

	summary := resp.Team.VulnerabilitySummary
	result := map[string]any{
		"team_slug":  teamSlug,
		"critical":   summary.Critical,
		"high":       summary.High,
		"medium":     summary.Medium,
		"low":        summary.Low,
		"unassigned": summary.Unassigned,
		"risk_score": summary.RiskScore,
		"sbom_count": summary.SbomCount,
		"coverage":   summary.Coverage,
	}

	if consoleURLs != nil {
		result["console_url"] = consoleURLs.TeamVulnerabilities(teamSlug)
	}

	jsonData, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("failed to marshal result: %v", err)), nil
	}

	return mcp.NewToolResultText(string(jsonData)), nil
}

// handleGetAppVulnerabilities handles the get_app_vulnerabilities tool.
func (ctx *toolContext) handleGetAppVulnerabilities(reqCtx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if !ctx.rateLimiter.Allow() {
		return mcp.NewToolResultError("rate limit exceeded, please try again later"), nil
	}

	teamSlug, err := req.RequireString("team_slug")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	appName, err := req.RequireString("name")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	environment, err := req.RequireString("environment")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	// Optional parameters
	limit := 50
	if l := req.GetString("limit", ""); l != "" {
		var n float64
		if _, err := fmt.Sscanf(l, "%f", &n); err == nil && n > 0 {
			limit = int(n)
		}
	}

	var severity *gql.ImageVulnerabilitySeverity
	if s := req.GetString("severity", ""); s != "" {
		sev := gql.ImageVulnerabilitySeverity(s)
		severity = &sev
	}

	ctx.logger.Debug("Executing get_app_vulnerabilities tool",
		"team_slug", teamSlug,
		"name", appName,
		"environment", environment,
		"limit", limit,
		"severity", severity,
	)

	// Check if team is in allowed list (if restricted)
	if len(ctx.teams) > 0 && !slices.Contains(ctx.teams, teamSlug) {
		return mcp.NewToolResultError(fmt.Sprintf("team %q is not accessible", teamSlug)), nil
	}

	resp, err := ctx.client.GetAppVulnerabilities(reqCtx, teamSlug, appName, environment, limit, severity)
	if err != nil {
		ctx.logger.Error("Failed to get app vulnerabilities",
			"team_slug", teamSlug,
			"name", appName,
			"environment", environment,
			"error", err,
		)
		return mcp.NewToolResultError(fmt.Sprintf("failed to get app vulnerabilities: %v", err)), nil
	}

	// Get console URLs helper
	consoleURLs := ctx.getConsoleURLs(reqCtx)

	// Check if application was found
	if len(resp.Team.Applications.Nodes) == 0 {
		return mcp.NewToolResultError(fmt.Sprintf("application %q not found in environment %q for team %q", appName, environment, teamSlug)), nil
	}

	app := resp.Team.Applications.Nodes[0]
	vulns := app.Image.Vulnerabilities

	// Build vulnerability list
	vulnerabilities := make([]map[string]any, 0, len(vulns.Nodes))
	for _, v := range vulns.Nodes {
		vuln := map[string]any{
			"id":          v.Id,
			"identifier":  v.Identifier,
			"severity":    v.Severity,
			"description": v.Description,
			"package":     v.Package,
		}
		if v.VulnerabilityDetailsLink != "" {
			vuln["details_link"] = v.VulnerabilityDetailsLink
		}
		vulnerabilities = append(vulnerabilities, vuln)
	}

	result := map[string]any{
		"team_slug":       teamSlug,
		"application":     app.Name,
		"environment":     app.TeamEnvironment.Environment.Name,
		"image":           app.Image.Name,
		"image_tag":       app.Image.Tag,
		"vulnerabilities": vulnerabilities,
		"pagination": map[string]any{
			"total_count":   vulns.PageInfo.TotalCount,
			"has_next_page": vulns.PageInfo.HasNextPage,
			"end_cursor":    vulns.PageInfo.EndCursor,
		},
	}

	if consoleURLs != nil {
		result["console_url"] = consoleURLs.Application(teamSlug, environment, appName)
		result["vulnerabilities_url"] = consoleURLs.ApplicationVulnerabilities(teamSlug, environment, appName)
	}

	jsonData, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("failed to marshal result: %v", err)), nil
	}

	return mcp.NewToolResultText(string(jsonData)), nil
}

// handleGetJobVulnerabilities handles the get_job_vulnerabilities tool.
func (ctx *toolContext) handleGetJobVulnerabilities(reqCtx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if !ctx.rateLimiter.Allow() {
		return mcp.NewToolResultError("rate limit exceeded, please try again later"), nil
	}

	teamSlug, err := req.RequireString("team_slug")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	jobName, err := req.RequireString("name")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	environment, err := req.RequireString("environment")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	// Optional parameters
	limit := 50
	if l := req.GetString("limit", ""); l != "" {
		var n float64
		if _, err := fmt.Sscanf(l, "%f", &n); err == nil && n > 0 {
			limit = int(n)
		}
	}

	var severity *gql.ImageVulnerabilitySeverity
	if s := req.GetString("severity", ""); s != "" {
		sev := gql.ImageVulnerabilitySeverity(s)
		severity = &sev
	}

	ctx.logger.Debug("Executing get_job_vulnerabilities tool",
		"team_slug", teamSlug,
		"name", jobName,
		"environment", environment,
		"limit", limit,
		"severity", severity,
	)

	// Check if team is in allowed list (if restricted)
	if len(ctx.teams) > 0 && !slices.Contains(ctx.teams, teamSlug) {
		return mcp.NewToolResultError(fmt.Sprintf("team %q is not accessible", teamSlug)), nil
	}

	resp, err := ctx.client.GetJobVulnerabilities(reqCtx, teamSlug, jobName, environment, limit, severity)
	if err != nil {
		ctx.logger.Error("Failed to get job vulnerabilities",
			"team_slug", teamSlug,
			"name", jobName,
			"environment", environment,
			"error", err,
		)
		return mcp.NewToolResultError(fmt.Sprintf("failed to get job vulnerabilities: %v", err)), nil
	}

	// Get console URLs helper
	consoleURLs := ctx.getConsoleURLs(reqCtx)

	// Check if job was found
	if len(resp.Team.Jobs.Nodes) == 0 {
		return mcp.NewToolResultError(fmt.Sprintf("job %q not found in environment %q for team %q", jobName, environment, teamSlug)), nil
	}

	job := resp.Team.Jobs.Nodes[0]
	vulns := job.Image.Vulnerabilities

	// Build vulnerability list
	vulnerabilities := make([]map[string]any, 0, len(vulns.Nodes))
	for _, v := range vulns.Nodes {
		vuln := map[string]any{
			"id":          v.Id,
			"identifier":  v.Identifier,
			"severity":    v.Severity,
			"description": v.Description,
			"package":     v.Package,
		}
		if v.VulnerabilityDetailsLink != "" {
			vuln["details_link"] = v.VulnerabilityDetailsLink
		}
		vulnerabilities = append(vulnerabilities, vuln)
	}

	result := map[string]any{
		"team_slug":       teamSlug,
		"job":             job.Name,
		"environment":     job.TeamEnvironment.Environment.Name,
		"image":           job.Image.Name,
		"image_tag":       job.Image.Tag,
		"vulnerabilities": vulnerabilities,
		"pagination": map[string]any{
			"total_count":   vulns.PageInfo.TotalCount,
			"has_next_page": vulns.PageInfo.HasNextPage,
			"end_cursor":    vulns.PageInfo.EndCursor,
		},
	}

	if consoleURLs != nil {
		result["console_url"] = consoleURLs.Job(teamSlug, environment, jobName)
		result["vulnerabilities_url"] = consoleURLs.JobVulnerabilities(teamSlug, environment, jobName)
	}

	jsonData, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("failed to marshal result: %v", err)), nil
	}

	return mcp.NewToolResultText(string(jsonData)), nil
}
