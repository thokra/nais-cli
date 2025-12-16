// Package tools provides MCP tool implementations for Nais operations.
package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"sort"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// registerUtilizationTools registers utilization-related tools.
func registerUtilizationTools(s *server.MCPServer, ctx *toolContext) {
	// get_team_utilization tool
	getTeamUtilizationTool := mcp.NewTool("get_team_utilization",
		mcp.WithDescription("Get CPU and memory utilization for all workloads in a team. Shows requested vs actual usage, utilization percentage, and identifies waste. Use this to find over-provisioned applications and jobs that could have their resource requests reduced."),
		mcp.WithString("team_slug",
			mcp.Required(),
			mcp.Description("The team slug to get utilization for"),
		),
		mcp.WithString("environment",
			mcp.Description("Filter by environment name (optional)"),
		),
	)
	s.AddTool(getTeamUtilizationTool, ctx.handleGetTeamUtilization)
}

// workloadUtilizationData holds combined CPU and memory utilization for a workload.
type workloadUtilizationData struct {
	Name         string
	Type         string
	Environment  string
	CPURequested float64
	CPUUsed      float64
	MemRequested float64
	MemUsed      float64
}

// handleGetTeamUtilization handles the get_team_utilization tool.
func (ctx *toolContext) handleGetTeamUtilization(reqCtx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if !ctx.rateLimiter.Allow() {
		return mcp.NewToolResultError("rate limit exceeded, please try again later"), nil
	}

	teamSlug, err := req.RequireString("team_slug")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	envFilter := req.GetString("environment", "")

	ctx.logger.Debug("Executing get_team_utilization tool",
		"team_slug", teamSlug,
		"environment", envFilter,
	)

	// Check if team is in allowed list (if restricted)
	if len(ctx.teams) > 0 && !slices.Contains(ctx.teams, teamSlug) {
		return mcp.NewToolResultError(fmt.Sprintf("team %q is not accessible", teamSlug)), nil
	}

	resp, err := ctx.client.GetTeamWorkloadUtilization(reqCtx, teamSlug)
	if err != nil {
		ctx.logger.Error("Failed to get team utilization", "team_slug", teamSlug, "error", err)
		return mcp.NewToolResultError(fmt.Sprintf("failed to get team utilization: %v", err)), nil
	}

	// Build a map to combine CPU and memory data per workload
	// Key: "env/type/name"
	workloadMap := make(map[string]*workloadUtilizationData)

	// Process CPU utilization
	for _, cpu := range resp.Team.CpuUtilization {
		name := cpu.Workload.GetName()
		typeName := cpu.Workload.GetTypename()
		env := cpu.Workload.GetTeamEnvironment().Environment.Name

		// Apply environment filter
		if envFilter != "" && env != envFilter {
			continue
		}

		key := fmt.Sprintf("%s/%s/%s", env, typeName, name)
		if _, exists := workloadMap[key]; !exists {
			workloadMap[key] = &workloadUtilizationData{
				Name:        name,
				Type:        typeName,
				Environment: env,
			}
		}
		workloadMap[key].CPURequested = cpu.Requested
		workloadMap[key].CPUUsed = cpu.Used
	}

	// Process memory utilization
	for _, mem := range resp.Team.MemoryUtilization {
		name := mem.Workload.GetName()
		typeName := mem.Workload.GetTypename()
		env := mem.Workload.GetTeamEnvironment().Environment.Name

		// Apply environment filter
		if envFilter != "" && env != envFilter {
			continue
		}

		key := fmt.Sprintf("%s/%s/%s", env, typeName, name)
		if _, exists := workloadMap[key]; !exists {
			workloadMap[key] = &workloadUtilizationData{
				Name:        name,
				Type:        typeName,
				Environment: env,
			}
		}
		workloadMap[key].MemRequested = mem.Requested
		workloadMap[key].MemUsed = mem.Used
	}

	// Convert to slice and calculate waste
	type workloadResult struct {
		data              *workloadUtilizationData
		cpuUtilization    float64
		memUtilization    float64
		cpuWasteCores     float64
		memWasteBytes     float64
		overallWasteScore float64 // Combined metric for sorting
	}

	var workloads []workloadResult
	var totalCPURequested, totalCPUUsed float64
	var totalMemRequested, totalMemUsed float64

	for _, wl := range workloadMap {
		cpuUtil := 0.0
		if wl.CPURequested > 0 {
			cpuUtil = (wl.CPUUsed / wl.CPURequested) * 100
		}

		memUtil := 0.0
		if wl.MemRequested > 0 {
			memUtil = (wl.MemUsed / wl.MemRequested) * 100
		}

		cpuWaste := wl.CPURequested - wl.CPUUsed
		if cpuWaste < 0 {
			cpuWaste = 0
		}

		memWaste := wl.MemRequested - wl.MemUsed
		if memWaste < 0 {
			memWaste = 0
		}

		// Overall waste score: average of unutilized percentage
		wasteScore := 0.0
		if wl.CPURequested > 0 && wl.MemRequested > 0 {
			wasteScore = ((100 - cpuUtil) + (100 - memUtil)) / 2
		} else if wl.CPURequested > 0 {
			wasteScore = 100 - cpuUtil
		} else if wl.MemRequested > 0 {
			wasteScore = 100 - memUtil
		}

		workloads = append(workloads, workloadResult{
			data:              wl,
			cpuUtilization:    cpuUtil,
			memUtilization:    memUtil,
			cpuWasteCores:     cpuWaste,
			memWasteBytes:     memWaste,
			overallWasteScore: wasteScore,
		})

		totalCPURequested += wl.CPURequested
		totalCPUUsed += wl.CPUUsed
		totalMemRequested += wl.MemRequested
		totalMemUsed += wl.MemUsed
	}

	// Sort by waste score (highest waste first)
	sort.Slice(workloads, func(i, j int) bool {
		return workloads[i].overallWasteScore > workloads[j].overallWasteScore
	})

	// Get console URLs helper
	consoleURLs := ctx.getConsoleURLs(reqCtx)

	// Build result
	var workloadResults []map[string]any
	for _, wl := range workloads {
		workloadData := map[string]any{
			"name":        wl.data.Name,
			"type":        wl.data.Type,
			"environment": wl.data.Environment,
			"cpu": map[string]any{
				"requested_cores": wl.data.CPURequested,
				"used_cores":      wl.data.CPUUsed,
				"utilization_pct": round(wl.cpuUtilization, 1),
				"waste_cores":     round(wl.cpuWasteCores, 3),
			},
			"memory": map[string]any{
				"requested_bytes": wl.data.MemRequested,
				"requested_mib":   round(wl.data.MemRequested/1024/1024, 1),
				"used_bytes":      wl.data.MemUsed,
				"used_mib":        round(wl.data.MemUsed/1024/1024, 1),
				"utilization_pct": round(wl.memUtilization, 1),
				"waste_mib":       round(wl.memWasteBytes/1024/1024, 1),
			},
			"overall_waste_pct": round(wl.overallWasteScore, 1),
		}

		if consoleURLs != nil {
			if wl.data.Type == "Application" {
				workloadData["console_url"] = consoleURLs.Application(teamSlug, wl.data.Environment, wl.data.Name)
			} else if wl.data.Type == "Job" {
				workloadData["console_url"] = consoleURLs.Job(teamSlug, wl.data.Environment, wl.data.Name)
			}
		}

		workloadResults = append(workloadResults, workloadData)
	}

	// Calculate team totals
	totalCPUUtil := 0.0
	if totalCPURequested > 0 {
		totalCPUUtil = (totalCPUUsed / totalCPURequested) * 100
	}
	totalMemUtil := 0.0
	if totalMemRequested > 0 {
		totalMemUtil = (totalMemUsed / totalMemRequested) * 100
	}

	result := map[string]any{
		"team_slug": teamSlug,
		"summary": map[string]any{
			"cpu": map[string]any{
				"total_requested_cores": round(totalCPURequested, 3),
				"total_used_cores":      round(totalCPUUsed, 3),
				"utilization_pct":       round(totalCPUUtil, 1),
				"waste_cores":           round(totalCPURequested-totalCPUUsed, 3),
			},
			"memory": map[string]any{
				"total_requested_mib": round(totalMemRequested/1024/1024, 1),
				"total_used_mib":      round(totalMemUsed/1024/1024, 1),
				"utilization_pct":     round(totalMemUtil, 1),
				"waste_mib":           round((totalMemRequested-totalMemUsed)/1024/1024, 1),
			},
			"workload_count": len(workloads),
		},
		"workloads": workloadResults,
	}

	if consoleURLs != nil {
		result["console_url"] = consoleURLs.Team(teamSlug) + "/utilization"
	}

	jsonData, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("failed to marshal result: %v", err)), nil
	}

	return mcp.NewToolResultText(string(jsonData)), nil
}

// round rounds a float to the specified number of decimal places.
func round(val float64, precision int) float64 {
	multiplier := 1.0
	for i := 0; i < precision; i++ {
		multiplier *= 10
	}
	return float64(int(val*multiplier+0.5)) / multiplier
}
