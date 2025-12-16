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

// registerSearchTools registers search-related tools.
func registerSearchTools(s *server.MCPServer, ctx *toolContext) {
	// search tool
	searchTool := mcp.NewTool("search",
		mcp.WithDescription("Search across all Nais resources including teams, applications, jobs, buckets, Kafka topics, BigQuery datasets, OpenSearch instances, SQL instances, and Valkey instances. Returns matching resources with their type, name, team, and environment."),
		mcp.WithString("query",
			mcp.Required(),
			mcp.Description("The search query to match against resource names"),
		),
	)
	s.AddTool(searchTool, ctx.handleSearch)
}

// handleSearch handles the search tool.
func (ctx *toolContext) handleSearch(reqCtx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if !ctx.rateLimiter.Allow() {
		return mcp.NewToolResultError("rate limit exceeded, please try again later"), nil
	}

	query, err := req.RequireString("query")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	ctx.logger.Debug("Executing search tool", "query", query)

	filter := gql.SearchFilter{
		Query: query,
	}

	resp, err := ctx.client.Search(reqCtx, filter, 50)
	if err != nil {
		ctx.logger.Error("Failed to search", "query", query, "error", err)
		return mcp.NewToolResultError(fmt.Sprintf("failed to search: %v", err)), nil
	}

	var results []map[string]any
	for _, node := range resp.Search.Nodes {
		result := map[string]any{
			"type": node.GetTypename(),
		}

		// Extract fields based on concrete type
		switch n := node.(type) {
		case *gql.SearchSearchSearchNodeConnectionNodesApplication:
			result["name"] = n.Name
			result["id"] = n.Id
			result["team"] = n.Team.Slug
			result["environment"] = n.TeamEnvironment.Environment.Name
			result["state"] = string(n.ApplicationState)
		case *gql.SearchSearchSearchNodeConnectionNodesJob:
			result["name"] = n.Name
			result["id"] = n.Id
			result["team"] = n.Team.Slug
			result["environment"] = n.TeamEnvironment.Environment.Name
			result["state"] = string(n.JobState)
		case *gql.SearchSearchSearchNodeConnectionNodesTeam:
			result["name"] = n.Slug
			result["slug"] = n.Slug
		case *gql.SearchSearchSearchNodeConnectionNodesBucket:
			result["name"] = n.Name
			result["id"] = n.Id
			result["team"] = n.Team.Slug
			result["environment"] = n.TeamEnvironment.Environment.Name
		case *gql.SearchSearchSearchNodeConnectionNodesKafkaTopic:
			result["name"] = n.Name
			result["id"] = n.Id
			result["team"] = n.Team.Slug
			result["environment"] = n.TeamEnvironment.Environment.Name
		case *gql.SearchSearchSearchNodeConnectionNodesBigQueryDataset:
			result["name"] = n.Name
			result["id"] = n.Id
			result["team"] = n.Team.Slug
			result["environment"] = n.TeamEnvironment.Environment.Name
		case *gql.SearchSearchSearchNodeConnectionNodesOpenSearch:
			result["name"] = n.Name
			result["id"] = n.Id
			result["team"] = n.Team.Slug
			result["environment"] = n.TeamEnvironment.Environment.Name
		case *gql.SearchSearchSearchNodeConnectionNodesSqlInstance:
			result["name"] = n.Name
			result["id"] = n.Id
			result["team"] = n.Team.Slug
			result["environment"] = n.TeamEnvironment.Environment.Name
		case *gql.SearchSearchSearchNodeConnectionNodesValkey:
			result["name"] = n.Name
			result["id"] = n.Id
			result["team"] = n.Team.Slug
			result["environment"] = n.TeamEnvironment.Environment.Name
		}

		results = append(results, result)
	}

	output := map[string]any{
		"query":       query,
		"total_count": resp.Search.PageInfo.TotalCount,
		"results":     results,
	}

	jsonData, err := json.MarshalIndent(output, "", "  ")
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("failed to marshal result: %v", err)), nil
	}

	return mcp.NewToolResultText(string(jsonData)), nil
}
