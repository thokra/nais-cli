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

// registerIssueTools registers issue-related tools.
func registerIssueTools(s *server.MCPServer, ctx *toolContext) {
	// list_issues tool
	listIssuesTool := mcp.NewTool("list_issues",
		mcp.WithDescription("List issues affecting a team's workloads. Issues include no running instances, vulnerable images, failed job runs, missing SBOMs, deprecated ingresses/registries, SQL instance problems, and more. Returns issue type, severity, message, affected resource, and environment."),
		mcp.WithString("team_slug",
			mcp.Required(),
			mcp.Description("The team slug to list issues for"),
		),
		mcp.WithString("environment",
			mcp.Description("Filter by environment name (optional)"),
		),
		mcp.WithString("severity",
			mcp.Description("Filter by severity: CRITICAL, WARNING, or TODO (optional)"),
		),
		mcp.WithNumber("limit",
			mcp.Description("Maximum number of issues to return (default: 50)"),
		),
	)
	s.AddTool(listIssuesTool, ctx.handleListIssues)
}

// handleListIssues handles the list_issues tool.
func (ctx *toolContext) handleListIssues(reqCtx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if !ctx.rateLimiter.Allow() {
		return mcp.NewToolResultError("rate limit exceeded, please try again later"), nil
	}

	teamSlug, err := req.RequireString("team_slug")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	environment := req.GetString("environment", "")
	severityStr := req.GetString("severity", "")

	limit := 50
	if l := req.GetString("limit", ""); l != "" {
		var n float64
		if _, err := fmt.Sscanf(l, "%f", &n); err == nil && n > 0 {
			limit = int(n)
		}
	}

	// Parse severity filter
	var severityFilter *gql.Severity
	if severityStr != "" {
		sev := gql.Severity(severityStr)
		severityFilter = &sev
	}

	ctx.logger.Debug("Executing list_issues tool",
		"team_slug", teamSlug,
		"environment", environment,
		"severity", severityStr,
		"limit", limit,
	)

	// Check if team is in allowed list (if restricted)
	if len(ctx.teams) > 0 && !slices.Contains(ctx.teams, teamSlug) {
		return mcp.NewToolResultError(fmt.Sprintf("team %q is not accessible", teamSlug)), nil
	}

	resp, err := ctx.client.GetTeamIssuesDetailed(reqCtx, teamSlug, limit, environment, severityFilter)
	if err != nil {
		ctx.logger.Error("Failed to get team issues", "team_slug", teamSlug, "error", err)
		return mcp.NewToolResultError(fmt.Sprintf("failed to get team issues: %v", err)), nil
	}

	// Get console URLs helper
	consoleURLs := ctx.getConsoleURLs(reqCtx)

	// Build issues list
	var issues []map[string]any
	for _, node := range resp.Team.Issues.Nodes {
		env := node.GetTeamEnvironment().Environment.Name
		issue := map[string]any{
			"id":          node.GetId(),
			"type":        node.GetTypename(),
			"severity":    string(node.GetSeverity()),
			"message":     node.GetMessage(),
			"environment": env,
		}

		// Extract affected resource based on issue type and add console URLs
		switch i := node.(type) {
		case *gql.GetTeamIssuesDetailedTeamIssuesIssueConnectionNodesNoRunningInstancesIssue:
			name := i.Workload.GetName()
			typeName := i.Workload.GetTypename()
			issue["resource_name"] = name
			issue["resource_type"] = typeName
			if consoleURLs != nil {
				if typeName == "Application" {
					issue["resource_url"] = consoleURLs.Application(teamSlug, env, name)
				} else if typeName == "Job" {
					issue["resource_url"] = consoleURLs.Job(teamSlug, env, name)
				}
			}
		case *gql.GetTeamIssuesDetailedTeamIssuesIssueConnectionNodesVulnerableImageIssue:
			name := i.Workload.GetName()
			typeName := i.Workload.GetTypename()
			issue["resource_name"] = name
			issue["resource_type"] = typeName
			issue["risk_score"] = i.RiskScore
			issue["critical_vulns"] = i.Critical
			if consoleURLs != nil {
				if typeName == "Application" {
					issue["resource_url"] = consoleURLs.ApplicationVulnerabilities(teamSlug, env, name)
				} else if typeName == "Job" {
					issue["resource_url"] = consoleURLs.JobVulnerabilities(teamSlug, env, name)
				}
			}
		case *gql.GetTeamIssuesDetailedTeamIssuesIssueConnectionNodesLastRunFailedIssue:
			issue["resource_name"] = i.Job.Name
			issue["resource_type"] = "Job"
			if consoleURLs != nil {
				issue["resource_url"] = consoleURLs.Job(teamSlug, env, i.Job.Name)
			}
		case *gql.GetTeamIssuesDetailedTeamIssuesIssueConnectionNodesFailedSynchronizationIssue:
			name := i.Workload.GetName()
			typeName := i.Workload.GetTypename()
			issue["resource_name"] = name
			issue["resource_type"] = typeName
			if consoleURLs != nil {
				if typeName == "Application" {
					issue["resource_url"] = consoleURLs.Application(teamSlug, env, name)
				} else if typeName == "Job" {
					issue["resource_url"] = consoleURLs.Job(teamSlug, env, name)
				}
			}
		case *gql.GetTeamIssuesDetailedTeamIssuesIssueConnectionNodesInvalidSpecIssue:
			name := i.Workload.GetName()
			typeName := i.Workload.GetTypename()
			issue["resource_name"] = name
			issue["resource_type"] = typeName
			if consoleURLs != nil {
				if typeName == "Application" {
					issue["resource_url"] = consoleURLs.ApplicationManifest(teamSlug, env, name)
				} else if typeName == "Job" {
					issue["resource_url"] = consoleURLs.JobManifest(teamSlug, env, name)
				}
			}
		case *gql.GetTeamIssuesDetailedTeamIssuesIssueConnectionNodesMissingSbomIssue:
			name := i.Workload.GetName()
			typeName := i.Workload.GetTypename()
			issue["resource_name"] = name
			issue["resource_type"] = typeName
			if consoleURLs != nil {
				if typeName == "Application" {
					issue["resource_url"] = consoleURLs.Application(teamSlug, env, name)
				} else if typeName == "Job" {
					issue["resource_url"] = consoleURLs.Job(teamSlug, env, name)
				}
			}
		case *gql.GetTeamIssuesDetailedTeamIssuesIssueConnectionNodesDeprecatedRegistryIssue:
			name := i.Workload.GetName()
			typeName := i.Workload.GetTypename()
			issue["resource_name"] = name
			issue["resource_type"] = typeName
			if consoleURLs != nil {
				if typeName == "Application" {
					issue["resource_url"] = consoleURLs.Application(teamSlug, env, name)
				} else if typeName == "Job" {
					issue["resource_url"] = consoleURLs.Job(teamSlug, env, name)
				}
			}
		case *gql.GetTeamIssuesDetailedTeamIssuesIssueConnectionNodesDeprecatedIngressIssue:
			issue["resource_name"] = i.Application.Name
			issue["resource_type"] = i.Application.Typename
			if consoleURLs != nil {
				issue["resource_url"] = consoleURLs.ApplicationIngresses(teamSlug, env, i.Application.Name)
			}
		case *gql.GetTeamIssuesDetailedTeamIssuesIssueConnectionNodesSqlInstanceStateIssue:
			issue["resource_name"] = i.SqlInstance.Name
			issue["resource_type"] = "SqlInstance"
			if consoleURLs != nil {
				issue["resource_url"] = consoleURLs.PostgresInstance(teamSlug, env, i.SqlInstance.Name)
			}
		case *gql.GetTeamIssuesDetailedTeamIssuesIssueConnectionNodesSqlInstanceVersionIssue:
			issue["resource_name"] = i.SqlInstance.Name
			issue["resource_type"] = "SqlInstance"
			if consoleURLs != nil {
				issue["resource_url"] = consoleURLs.PostgresInstance(teamSlug, env, i.SqlInstance.Name)
			}
		case *gql.GetTeamIssuesDetailedTeamIssuesIssueConnectionNodesOpenSearchIssue:
			issue["resource_name"] = i.OpenSearch.Name
			issue["resource_type"] = "OpenSearch"
			if consoleURLs != nil {
				issue["resource_url"] = consoleURLs.OpenSearchInstance(teamSlug, env, i.OpenSearch.Name)
			}
		case *gql.GetTeamIssuesDetailedTeamIssuesIssueConnectionNodesValkeyIssue:
			issue["resource_name"] = i.Valkey.Name
			issue["resource_type"] = "Valkey"
			if consoleURLs != nil {
				issue["resource_url"] = consoleURLs.ValkeyInstance(teamSlug, env, i.Valkey.Name)
			}
		}

		issues = append(issues, issue)
	}

	result := map[string]any{
		"team_slug":   teamSlug,
		"issues":      issues,
		"total_count": resp.Team.Issues.PageInfo.TotalCount,
	}

	if resp.Team.Issues.PageInfo.HasNextPage {
		result["has_next_page"] = true
		result["next_cursor"] = resp.Team.Issues.PageInfo.EndCursor
	}

	if consoleURLs != nil {
		result["console_url"] = consoleURLs.TeamIssues(teamSlug)
	}

	jsonData, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("failed to marshal result: %v", err)), nil
	}

	return mcp.NewToolResultText(string(jsonData)), nil
}
