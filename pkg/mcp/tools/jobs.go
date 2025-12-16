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

// registerJobTools registers job-related tools.
func registerJobTools(s *server.MCPServer, ctx *toolContext) {
	// list_jobs tool
	listJobsTool := mcp.NewTool("list_jobs",
		mcp.WithDescription("List Nais jobs (scheduled or one-off workloads) for a team with their name, environment, and state. Supports pagination and filtering by environment."),
		mcp.WithString("team_slug",
			mcp.Required(),
			mcp.Description("The team slug to list jobs for"),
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
			mcp.Description("Maximum number of jobs to return (default: 20)"),
		),
		mcp.WithString("cursor",
			mcp.Description("Pagination cursor for fetching next page"),
		),
	)
	s.AddTool(listJobsTool, ctx.handleListJobs)

	// get_job tool
	getJobTool := mcp.NewTool("get_job",
		mcp.WithDescription("Get detailed job information including image, schedule (cron expression), resource requests/limits, vulnerability summary, recent runs with their status and duration, issues, and recent deployments."),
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
			mcp.Description("The environment name"),
		),
	)
	s.AddTool(getJobTool, ctx.handleGetJob)
}

// handleListJobs handles the list_jobs tool.
func (ctx *toolContext) handleListJobs(reqCtx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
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
		var n float64
		if _, err := fmt.Sscanf(l, "%f", &n); err == nil && n > 0 {
			limit = int(n)
		}
	}

	ctx.logger.Debug("Executing list_jobs tool",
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

	resp, err := ctx.client.ListJobsPaginated(reqCtx, teamSlug, limit, cursor, orderBy, orderDirection, environment)
	if err != nil {
		ctx.logger.Error("Failed to list jobs", "team_slug", teamSlug, "error", err)
		return mcp.NewToolResultError(fmt.Sprintf("failed to list jobs: %v", err)), nil
	}

	// Get console URLs helper
	consoleURLs := ctx.getConsoleURLs(reqCtx)

	var jobs []map[string]any
	for _, job := range resp.Team.Jobs.Nodes {
		jobData := map[string]any{
			"name":        job.Name,
			"environment": job.TeamEnvironment.Environment.Name,
			"state":       string(job.State),
		}
		if consoleURLs != nil {
			jobData["console_url"] = consoleURLs.Job(teamSlug, job.TeamEnvironment.Environment.Name, job.Name)
		}
		jobs = append(jobs, jobData)
	}

	result := map[string]any{
		"team_slug":   teamSlug,
		"jobs":        jobs,
		"total_count": resp.Team.Jobs.PageInfo.TotalCount,
	}

	if resp.Team.Jobs.PageInfo.HasNextPage {
		result["has_next_page"] = true
		result["next_cursor"] = resp.Team.Jobs.PageInfo.EndCursor
	}

	if consoleURLs != nil {
		result["console_url"] = consoleURLs.TeamJobs(teamSlug)
	}

	jsonData, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("failed to marshal result: %v", err)), nil
	}

	return mcp.NewToolResultText(string(jsonData)), nil
}

// handleGetJob handles the get_job tool.
func (ctx *toolContext) handleGetJob(reqCtx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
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

	ctx.logger.Debug("Executing get_job tool", "team_slug", teamSlug, "name", name, "environment", environment)

	// Check if team is in allowed list (if restricted)
	if len(ctx.teams) > 0 && !slices.Contains(ctx.teams, teamSlug) {
		return mcp.NewToolResultError(fmt.Sprintf("team %q is not accessible", teamSlug)), nil
	}

	resp, err := ctx.client.GetJobDetails(reqCtx, teamSlug, name, []string{environment})
	if err != nil {
		ctx.logger.Error("Failed to get job", "team_slug", teamSlug, "name", name, "environment", environment, "error", err)
		return mcp.NewToolResultError(fmt.Sprintf("failed to get job: %v", err)), nil
	}

	if len(resp.Team.Jobs.Nodes) == 0 {
		return mcp.NewToolResultError(fmt.Sprintf("job %q not found in team %q environment %q", name, teamSlug, environment)), nil
	}

	job := resp.Team.Jobs.Nodes[0]

	// Get console URLs helper
	consoleURLs := ctx.getConsoleURLs(reqCtx)

	result := map[string]any{
		"name":        job.Name,
		"team_slug":   teamSlug,
		"environment": job.TeamEnvironment.Environment.Name,
		"state":       string(job.State),
	}

	if consoleURLs != nil {
		result["console_url"] = consoleURLs.Job(teamSlug, job.TeamEnvironment.Environment.Name, job.Name)
		result["logs_url"] = consoleURLs.JobLogs(teamSlug, job.TeamEnvironment.Environment.Name, job.Name)
		result["manifest_url"] = consoleURLs.JobManifest(teamSlug, job.TeamEnvironment.Environment.Name, job.Name)
		result["deploys_url"] = consoleURLs.JobDeploys(teamSlug, job.TeamEnvironment.Environment.Name, job.Name)
	}

	// Add image info
	if job.Image.Name != "" {
		result["image"] = map[string]any{
			"name": job.Image.Name,
			"tag":  job.Image.Tag,
		}
		if job.Image.VulnerabilitySummary.Total > 0 {
			vulnData := map[string]any{
				"total":      job.Image.VulnerabilitySummary.Total,
				"critical":   job.Image.VulnerabilitySummary.Critical,
				"high":       job.Image.VulnerabilitySummary.High,
				"medium":     job.Image.VulnerabilitySummary.Medium,
				"low":        job.Image.VulnerabilitySummary.Low,
				"unassigned": job.Image.VulnerabilitySummary.Unassigned,
				"risk_score": job.Image.VulnerabilitySummary.RiskScore,
			}
			if consoleURLs != nil {
				vulnData["console_url"] = consoleURLs.JobVulnerabilities(teamSlug, job.TeamEnvironment.Environment.Name, job.Name)
			}
			result["vulnerabilities"] = vulnData
		}
	}

	// Add schedule info if present
	if job.Schedule.Expression != "" {
		result["schedule"] = map[string]any{
			"expression": job.Schedule.Expression,
			"timezone":   job.Schedule.TimeZone,
		}
	}

	// Add resource info
	result["resources"] = map[string]any{
		"requests": map[string]any{
			"cpu":    job.Resources.Requests.Cpu,
			"memory": job.Resources.Requests.Memory,
		},
		"limits": map[string]any{
			"cpu":    job.Resources.Limits.Cpu,
			"memory": job.Resources.Limits.Memory,
		},
	}

	// Add recent runs
	if len(job.Runs.Nodes) > 0 {
		var runs []map[string]any
		for _, run := range job.Runs.Nodes {
			runData := map[string]any{
				"name":       run.Name,
				"state":      string(run.Status.State),
				"start_time": run.StartTime,
			}
			if !run.CompletionTime.IsZero() {
				runData["completion_time"] = run.CompletionTime
				runData["duration_seconds"] = run.Duration
			}
			if run.Status.Message != "" {
				runData["message"] = run.Status.Message
			}
			runs = append(runs, runData)
		}
		result["recent_runs"] = runs
	}

	// Add issues
	if len(job.Issues.Nodes) > 0 {
		var issues []map[string]any
		for _, issue := range job.Issues.Nodes {
			issues = append(issues, map[string]any{
				"id":       issue.GetId(),
				"severity": string(issue.GetSeverity()),
				"message":  issue.GetMessage(),
			})
		}
		result["issues"] = issues
	}

	// Add recent deployments
	if len(job.Deployments.Nodes) > 0 {
		var deployments []map[string]any
		for _, dep := range job.Deployments.Nodes {
			depData := map[string]any{
				"id":         dep.Id,
				"created_at": dep.CreatedAt,
				"repository": dep.Repository,
				"commit_sha": dep.CommitSha,
			}
			if dep.DeployerUsername != "" {
				depData["deployer"] = dep.DeployerUsername
			}
			if len(dep.Statuses.Nodes) > 0 {
				depData["status"] = string(dep.Statuses.Nodes[0].State)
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
