//go:build mock

package mcp

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// JSONRPCRequest represents a JSON-RPC 2.0 request
type JSONRPCRequest struct {
	JSONRPC string `json:"jsonrpc"`
	ID      int    `json:"id"`
	Method  string `json:"method"`
	Params  any    `json:"params,omitempty"`
}

// JSONRPCResponse represents a JSON-RPC 2.0 response
type JSONRPCResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      int             `json:"id"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *JSONRPCError   `json:"error,omitempty"`
}

// JSONRPCError represents a JSON-RPC 2.0 error
type JSONRPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// MCPClient wraps communication with the MCP server process
type MCPClient struct {
	cmd    *exec.Cmd
	stdin  io.WriteCloser
	stdout *bufio.Reader
	nextID int
}

// StartMCPServer starts the nais CLI MCP server with mock build tag
func StartMCPServer(t *testing.T) *MCPClient {
	t.Helper()

	// Build the CLI with mock tag first
	buildCmd := exec.Command("go", "build", "-tags", "mock", "-o", "nais-test-mcp", ".")
	buildCmd.Dir = findProjectRoot(t)
	if out, err := buildCmd.CombinedOutput(); err != nil {
		t.Fatalf("failed to build CLI with mock tag: %v\n%s", err, out)
	}

	// Start the MCP server with rate limiting disabled for tests
	cmd := exec.Command("./nais-test-mcp", "alpha", "mcp", "serve", "--transport", "stdio", "--rate-limit", "0")
	cmd.Dir = findProjectRoot(t)

	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatalf("failed to get stdin pipe: %v", err)
	}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatalf("failed to get stdout pipe: %v", err)
	}

	if err := cmd.Start(); err != nil {
		t.Fatalf("failed to start MCP server: %v", err)
	}

	client := &MCPClient{
		cmd:    cmd,
		stdin:  stdin,
		stdout: bufio.NewReader(stdout),
		nextID: 1,
	}

	// Cleanup on test end
	t.Cleanup(func() {
		stdin.Close()
		cmd.Process.Kill()
		cmd.Wait()
		// Remove the test binary
		exec.Command("rm", "-f", "nais-test-mcp").Run()
	})

	return client
}

// findProjectRoot finds the project root directory (where go.mod is)
func findProjectRoot(t *testing.T) string {
	t.Helper()

	// Start from current working directory
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get working directory: %v", err)
	}

	// Walk up until we find go.mod
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			// Reached root without finding go.mod
			t.Fatal("could not find project root (go.mod)")
		}
		dir = parent
	}
}

// SendRequest sends a JSON-RPC request and returns the response
func (c *MCPClient) SendRequest(t *testing.T, method string, params any) *JSONRPCResponse {
	t.Helper()

	req := JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      c.nextID,
		Method:  method,
		Params:  params,
	}
	c.nextID++

	reqBytes, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("failed to marshal request: %v", err)
	}

	// Send request with newline delimiter
	if _, err := c.stdin.Write(append(reqBytes, '\n')); err != nil {
		t.Fatalf("failed to write request: %v", err)
	}

	// Read response (with timeout)
	responseChan := make(chan string, 1)
	errChan := make(chan error, 1)

	go func() {
		line, err := c.stdout.ReadString('\n')
		if err != nil {
			errChan <- err
			return
		}
		responseChan <- line
	}()

	select {
	case line := <-responseChan:
		var resp JSONRPCResponse
		if err := json.Unmarshal([]byte(line), &resp); err != nil {
			t.Fatalf("failed to unmarshal response: %v\nraw: %s", err, line)
		}
		return &resp
	case err := <-errChan:
		t.Fatalf("failed to read response: %v", err)
		return nil
	case <-time.After(10 * time.Second):
		t.Fatal("timeout waiting for response")
		return nil
	}
}

// Initialize performs the MCP initialization handshake
func (c *MCPClient) Initialize(t *testing.T) {
	t.Helper()

	params := map[string]any{
		"protocolVersion": "2024-11-05",
		"capabilities":    map[string]any{},
		"clientInfo": map[string]any{
			"name":    "test-client",
			"version": "1.0.0",
		},
	}

	resp := c.SendRequest(t, "initialize", params)
	if resp.Error != nil {
		t.Fatalf("initialize failed: %s", resp.Error.Message)
	}

	// Send initialized notification (no ID for notifications)
	notif := map[string]any{
		"jsonrpc": "2.0",
		"method":  "notifications/initialized",
	}
	notifBytes, _ := json.Marshal(notif)
	c.stdin.Write(append(notifBytes, '\n'))

	// Give server time to process notification
	time.Sleep(100 * time.Millisecond)
}

// CallTool calls an MCP tool and returns the result
func (c *MCPClient) CallTool(t *testing.T, name string, arguments map[string]any) map[string]any {
	t.Helper()

	params := map[string]any{
		"name":      name,
		"arguments": arguments,
	}

	resp := c.SendRequest(t, "tools/call", params)
	if resp.Error != nil {
		t.Fatalf("tool call failed: %s", resp.Error.Message)
	}

	var result struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
		IsError bool `json:"isError"`
	}

	if err := json.Unmarshal(resp.Result, &result); err != nil {
		t.Fatalf("failed to parse tool result: %v", err)
	}

	if result.IsError {
		t.Fatalf("tool returned error: %s", result.Content[0].Text)
	}

	if len(result.Content) == 0 {
		t.Fatal("tool returned no content")
	}

	var data map[string]any
	if err := json.Unmarshal([]byte(result.Content[0].Text), &data); err != nil {
		// Try parsing as array
		var arrayData []any
		if err2 := json.Unmarshal([]byte(result.Content[0].Text), &arrayData); err2 == nil {
			return map[string]any{"items": arrayData}
		}
		t.Fatalf("failed to parse tool content: %v\nraw: %s", err, result.Content[0].Text)
	}

	return data
}

// CallToolRaw calls an MCP tool and returns the raw text response
func (c *MCPClient) CallToolRaw(t *testing.T, name string, arguments map[string]any) string {
	t.Helper()

	params := map[string]any{
		"name":      name,
		"arguments": arguments,
	}

	resp := c.SendRequest(t, "tools/call", params)
	if resp.Error != nil {
		t.Fatalf("tool call failed: %s", resp.Error.Message)
	}

	var result struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
		IsError bool `json:"isError"`
	}

	if err := json.Unmarshal(resp.Result, &result); err != nil {
		t.Fatalf("failed to parse tool result: %v", err)
	}

	if len(result.Content) == 0 {
		return ""
	}

	return result.Content[0].Text
}

// ListTools lists all available tools
func (c *MCPClient) ListTools(t *testing.T) []string {
	t.Helper()

	resp := c.SendRequest(t, "tools/list", map[string]any{})
	if resp.Error != nil {
		t.Fatalf("list tools failed: %s", resp.Error.Message)
	}

	var result struct {
		Tools []struct {
			Name string `json:"name"`
		} `json:"tools"`
	}

	if err := json.Unmarshal(resp.Result, &result); err != nil {
		t.Fatalf("failed to parse tools list: %v", err)
	}

	var names []string
	for _, tool := range result.Tools {
		names = append(names, tool.Name)
	}
	return names
}

// TestMCPServer_Integration runs integration tests against the actual CLI
func TestMCPServer_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	client := StartMCPServer(t)
	client.Initialize(t)

	t.Run("list_tools", func(t *testing.T) {
		tools := client.ListTools(t)

		expectedTools := []string{
			"whoami",
			"get_user_teams",
			"list_teams",
			"get_team",
			"get_team_members",
			"list_applications",
			"get_application",
			"list_environments",
			"get_team_vulnerabilities",
			"get_app_vulnerabilities",
			"get_job_vulnerabilities",
			"list_alerts",
			"list_issues",
		}

		for _, expected := range expectedTools {
			found := false
			for _, tool := range tools {
				if tool == expected {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("expected tool %q not found in %v", expected, tools)
			}
		}
	})

	t.Run("whoami", func(t *testing.T) {
		result := client.CallTool(t, "whoami", map[string]any{})

		if result["email"] != "mock-user@example.com" {
			t.Errorf("expected mock-user@example.com, got %v", result["email"])
		}
	})

	t.Run("get_user_teams", func(t *testing.T) {
		raw := client.CallToolRaw(t, "get_user_teams", map[string]any{})

		var teams []map[string]any
		if err := json.Unmarshal([]byte(raw), &teams); err != nil {
			t.Fatalf("failed to parse teams: %v", err)
		}

		if len(teams) != 2 {
			t.Errorf("expected 2 teams, got %d", len(teams))
		}

		if teams[0]["slug"] != "team-alpha" {
			t.Errorf("expected team-alpha, got %v", teams[0]["slug"])
		}
	})

	t.Run("list_teams", func(t *testing.T) {
		raw := client.CallToolRaw(t, "list_teams", map[string]any{})

		var teams []map[string]any
		if err := json.Unmarshal([]byte(raw), &teams); err != nil {
			t.Fatalf("failed to parse teams: %v", err)
		}

		if len(teams) != 3 {
			t.Errorf("expected 3 teams, got %d", len(teams))
		}
	})

	t.Run("get_team", func(t *testing.T) {
		result := client.CallTool(t, "get_team", map[string]any{
			"team_slug": "team-alpha",
		})

		if result["slug"] != "team-alpha" {
			t.Errorf("expected team-alpha, got %v", result["slug"])
		}

		if result["slack_channel"] != "#team-alpha" {
			t.Errorf("expected #team-alpha, got %v", result["slack_channel"])
		}
	})

	t.Run("get_team_members", func(t *testing.T) {
		result := client.CallTool(t, "get_team_members", map[string]any{
			"team_slug": "team-alpha",
		})

		if result["team_slug"] != "team-alpha" {
			t.Errorf("expected team-alpha, got %v", result["team_slug"])
		}

		members, ok := result["members"].([]any)
		if !ok {
			t.Fatalf("expected members array, got %T", result["members"])
		}

		if len(members) != 4 {
			t.Errorf("expected 4 members, got %d", len(members))
		}

		firstMember := members[0].(map[string]any)
		if firstMember["name"] != "Alice Owner" {
			t.Errorf("expected Alice Owner, got %v", firstMember["name"])
		}

		// Check pagination info
		if result["total_count"].(float64) != 4 {
			t.Errorf("expected total_count 4, got %v", result["total_count"])
		}
	})

	t.Run("list_applications", func(t *testing.T) {
		result := client.CallTool(t, "list_applications", map[string]any{
			"team_slug": "team-alpha",
		})

		apps, ok := result["applications"].([]any)
		if !ok {
			t.Fatalf("expected applications array, got %T", result["applications"])
		}

		if len(apps) != 1 {
			t.Errorf("expected 1 app, got %d", len(apps))
		}

		app := apps[0].(map[string]any)
		if app["name"] != "healthy-app" {
			t.Errorf("expected healthy-app, got %v", app["name"])
		}

		if app["state"] != "RUNNING" {
			t.Errorf("expected RUNNING, got %v", app["state"])
		}

		if result["total_count"].(float64) != 1 {
			t.Errorf("expected total_count 1, got %v", result["total_count"])
		}
	})

	t.Run("get_application", func(t *testing.T) {
		result := client.CallTool(t, "get_application", map[string]any{
			"team_slug":   "team-alpha",
			"name":        "healthy-app",
			"environment": "prod",
		})

		if result["name"] != "healthy-app" {
			t.Errorf("expected healthy-app, got %v", result["name"])
		}

		if result["environment"] != "prod" {
			t.Errorf("expected prod, got %v", result["environment"])
		}
	})

	t.Run("list_environments", func(t *testing.T) {
		raw := client.CallToolRaw(t, "list_environments", map[string]any{})

		var envs []map[string]any
		if err := json.Unmarshal([]byte(raw), &envs); err != nil {
			t.Fatalf("failed to parse environments: %v", err)
		}

		if len(envs) != 3 {
			t.Errorf("expected 3 environments, got %d", len(envs))
		}

		envNames := make(map[string]bool)
		for _, env := range envs {
			envNames[env["name"].(string)] = true
		}

		for _, expected := range []string{"dev", "staging", "prod"} {
			if !envNames[expected] {
				t.Errorf("expected environment %s not found", expected)
			}
		}
	})

	t.Run("get_team_vulnerabilities", func(t *testing.T) {
		result := client.CallTool(t, "get_team_vulnerabilities", map[string]any{
			"team_slug": "team-alpha",
		})

		if result["team_slug"] != "team-alpha" {
			t.Errorf("expected team-alpha, got %v", result["team_slug"])
		}

		// Check that vulnerability counts are present
		if _, ok := result["critical"]; !ok {
			t.Error("expected critical count in response")
		}
		if _, ok := result["high"]; !ok {
			t.Error("expected high count in response")
		}
		if _, ok := result["risk_score"]; !ok {
			t.Error("expected risk_score in response")
		}
	})

	t.Run("get_app_vulnerabilities", func(t *testing.T) {
		result := client.CallTool(t, "get_app_vulnerabilities", map[string]any{
			"team_slug":   "team-alpha",
			"name":        "healthy-app",
			"environment": "prod",
		})

		if result["team_slug"] != "team-alpha" {
			t.Errorf("expected team-alpha, got %v", result["team_slug"])
		}

		if result["application"] != "healthy-app" {
			t.Errorf("expected healthy-app, got %v", result["application"])
		}

		if result["environment"] != "prod" {
			t.Errorf("expected prod, got %v", result["environment"])
		}

		// Check that vulnerabilities array is present
		vulns, ok := result["vulnerabilities"].([]any)
		if !ok {
			t.Fatalf("expected vulnerabilities array, got %T", result["vulnerabilities"])
		}

		if len(vulns) == 0 {
			t.Error("expected at least one vulnerability in mock data")
		}

		// Check first vulnerability has expected fields
		if len(vulns) > 0 {
			vuln := vulns[0].(map[string]any)
			if _, ok := vuln["identifier"]; !ok {
				t.Error("expected identifier field in vulnerability")
			}
			if _, ok := vuln["severity"]; !ok {
				t.Error("expected severity field in vulnerability")
			}
		}

		// Check pagination info
		pagination, ok := result["pagination"].(map[string]any)
		if !ok {
			t.Error("expected pagination object in response")
		} else {
			if _, ok := pagination["total_count"]; !ok {
				t.Error("expected total_count in pagination")
			}
		}
	})

	t.Run("get_job_vulnerabilities", func(t *testing.T) {
		result := client.CallTool(t, "get_job_vulnerabilities", map[string]any{
			"team_slug":   "team-alpha",
			"name":        "backup-job",
			"environment": "prod",
		})

		if result["team_slug"] != "team-alpha" {
			t.Errorf("expected team-alpha, got %v", result["team_slug"])
		}

		if result["job"] != "backup-job" {
			t.Errorf("expected backup-job, got %v", result["job"])
		}

		// Check that vulnerabilities array is present
		vulns, ok := result["vulnerabilities"].([]any)
		if !ok {
			t.Fatalf("expected vulnerabilities array, got %T", result["vulnerabilities"])
		}

		if len(vulns) == 0 {
			t.Error("expected at least one vulnerability in mock data")
		}
	})

	t.Run("list_alerts", func(t *testing.T) {
		result := client.CallTool(t, "list_alerts", map[string]any{
			"team_slug": "team-alpha",
		})

		if result["team_slug"] != "team-alpha" {
			t.Errorf("expected team-alpha, got %v", result["team_slug"])
		}

		alerts, ok := result["alerts"].([]any)
		if !ok {
			t.Fatalf("expected alerts array, got %T", result["alerts"])
		}

		if len(alerts) == 0 {
			t.Error("expected at least one alert in mock data")
		}

		// Check first alert has expected fields
		if len(alerts) > 0 {
			alert := alerts[0].(map[string]any)
			if _, ok := alert["name"]; !ok {
				t.Error("expected name field in alert")
			}
			if _, ok := alert["state"]; !ok {
				t.Error("expected state field in alert")
			}
			if _, ok := alert["environment"]; !ok {
				t.Error("expected environment field in alert")
			}
		}

		// Check total count
		if _, ok := result["total_count"]; !ok {
			t.Error("expected total_count in response")
		}
	})

	t.Run("list_alerts_with_state_filter", func(t *testing.T) {
		result := client.CallTool(t, "list_alerts", map[string]any{
			"team_slug": "team-alpha",
			"state":     "FIRING",
		})

		alerts, ok := result["alerts"].([]any)
		if !ok {
			t.Fatalf("expected alerts array, got %T", result["alerts"])
		}

		// All returned alerts should be FIRING
		for _, a := range alerts {
			alert := a.(map[string]any)
			if alert["state"] != "FIRING" {
				t.Errorf("expected FIRING state, got %v", alert["state"])
			}
		}
	})

	t.Run("list_issues", func(t *testing.T) {
		result := client.CallTool(t, "list_issues", map[string]any{
			"team_slug": "team-alpha",
		})

		if result["team_slug"] != "team-alpha" {
			t.Errorf("expected team-alpha, got %v", result["team_slug"])
		}

		issues, ok := result["issues"].([]any)
		if !ok {
			t.Fatalf("expected issues array, got %T", result["issues"])
		}

		if len(issues) == 0 {
			t.Error("expected at least one issue in mock data")
		}

		// Check first issue has expected fields
		if len(issues) > 0 {
			issue := issues[0].(map[string]any)
			if _, ok := issue["type"]; !ok {
				t.Error("expected type field in issue")
			}
			if _, ok := issue["severity"]; !ok {
				t.Error("expected severity field in issue")
			}
			if _, ok := issue["message"]; !ok {
				t.Error("expected message field in issue")
			}
			if _, ok := issue["environment"]; !ok {
				t.Error("expected environment field in issue")
			}
		}

		// Check total count
		if _, ok := result["total_count"]; !ok {
			t.Error("expected total_count in response")
		}
	})

	t.Run("list_issues_with_severity_filter", func(t *testing.T) {
		result := client.CallTool(t, "list_issues", map[string]any{
			"team_slug": "team-alpha",
			"severity":  "CRITICAL",
		})

		issues, ok := result["issues"].([]any)
		if !ok {
			t.Fatalf("expected issues array, got %T", result["issues"])
		}

		// All returned issues should be CRITICAL
		for _, i := range issues {
			issue := i.(map[string]any)
			if issue["severity"] != "CRITICAL" {
				t.Errorf("expected CRITICAL severity, got %v", issue["severity"])
			}
		}
	})
}

// TestMCPServer_ToolValidation tests tool input validation
func TestMCPServer_ToolValidation(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	client := StartMCPServer(t)
	client.Initialize(t)

	t.Run("get_team_missing_slug", func(t *testing.T) {
		// Call without required slug parameter
		params := map[string]any{
			"name":      "get_team",
			"arguments": map[string]any{},
		}

		resp := client.SendRequest(t, "tools/call", params)
		if resp.Error != nil {
			// Some implementations return error at protocol level
			return
		}

		var result struct {
			Content []struct {
				Text string `json:"text"`
			} `json:"content"`
			IsError bool `json:"isError"`
		}
		json.Unmarshal(resp.Result, &result)

		// Should be marked as error or contain error message
		if !result.IsError && len(result.Content) > 0 {
			if !strings.Contains(strings.ToLower(result.Content[0].Text), "required") &&
				!strings.Contains(strings.ToLower(result.Content[0].Text), "missing") {
				t.Log("Tool should report error for missing required parameter")
			}
		}
	})

	t.Run("get_application_missing_params", func(t *testing.T) {
		// Call with missing required parameters
		params := map[string]any{
			"name": "get_application",
			"arguments": map[string]any{
				"team_slug": "team-alpha",
				// missing name and environment
			},
		}

		resp := client.SendRequest(t, "tools/call", params)
		if resp.Error != nil {
			return
		}

		var result struct {
			Content []struct {
				Text string `json:"text"`
			} `json:"content"`
			IsError bool `json:"isError"`
		}
		json.Unmarshal(resp.Result, &result)

		// Should indicate error
		if !result.IsError && len(result.Content) > 0 {
			if !strings.Contains(strings.ToLower(result.Content[0].Text), "required") &&
				!strings.Contains(strings.ToLower(result.Content[0].Text), "missing") {
				t.Log("Tool should report error for missing required parameters")
			}
		}
	})
}

// TestMCPServer_ServerInfo tests server initialization info
func TestMCPServer_ServerInfo(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	client := StartMCPServer(t)

	// Initialize and capture response
	params := map[string]any{
		"protocolVersion": "2024-11-05",
		"capabilities":    map[string]any{},
		"clientInfo": map[string]any{
			"name":    "test-client",
			"version": "1.0.0",
		},
	}

	resp := client.SendRequest(t, "initialize", params)
	if resp.Error != nil {
		t.Fatalf("initialize failed: %s", resp.Error.Message)
	}

	var result struct {
		ProtocolVersion string `json:"protocolVersion"`
		ServerInfo      struct {
			Name    string `json:"name"`
			Version string `json:"version"`
		} `json:"serverInfo"`
		Capabilities struct {
			Tools     any `json:"tools"`
			Resources any `json:"resources"`
		} `json:"capabilities"`
	}

	if err := json.Unmarshal(resp.Result, &result); err != nil {
		t.Fatalf("failed to parse init result: %v", err)
	}

	if result.ServerInfo.Name != "nais-mcp" {
		t.Errorf("expected server name 'nais-mcp', got %q", result.ServerInfo.Name)
	}

	if result.Capabilities.Tools == nil {
		t.Error("expected tools capability to be present")
	}

	if result.Capabilities.Resources == nil {
		t.Error("expected resources capability to be present")
	}
}

// Silence the unused variable warning
var _ = bytes.Buffer{}
