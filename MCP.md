# Nais MCP Server

The Nais MCP (Model Context Protocol) server allows LLMs and AI assistants to interact with the Nais platform on your behalf. It exposes read-only access to teams, applications, jobs, deployments, environments, costs, and vulnerabilities.

## Setup

### Claude Desktop

Add the following to your `claude_desktop_config.json`:

```json
{
  "mcpServers": {
    "nais": {
      "command": "nais",
      "args": ["alpha", "mcp", "serve"]
    }
  }
}
```

To restrict access to specific teams:

```json
{
  "mcpServers": {
    "nais": {
      "command": "nais",
      "args": ["alpha", "mcp", "serve", "--team", "my-team", "--team", "other-team"]
    }
  }
}
```

### Cursor / VS Code with MCP Extension

Use the same configuration format as Claude Desktop, or start the server manually:

```bash
nais alpha mcp serve
```

### HTTP Transport

For web-based integrations or shared servers:

```bash
nais alpha mcp serve --transport http --listen :8080
```

### SSE Transport

For browser-based clients requiring Server-Sent Events:

```bash
nais alpha mcp serve --transport sse --listen :8080
```

## Command Reference

```
nais alpha mcp serve [flags]
```

| Flag | Default | Description |
|------|---------|-------------|
| `--transport`, `-t` | `stdio` | Transport type: `stdio`, `http`, or `sse` |
| `--listen`, `-l` | `:8080` | Address to listen on (for http/sse transports) |
| `--team` | - | Restrict operations to specific teams (can be repeated) |
| `--rate-limit`, `-r` | `10` | Maximum requests per minute (0 = unlimited) |
| `--log-file` | - | Write logs to file instead of stderr |

## Authentication

The MCP server uses your existing Nais CLI authentication. Ensure you're logged in:

```bash
nais login
```

## Usage

The MCP server is self-describing — connected LLMs will automatically discover available tools and their parameters. You don't need to tell the LLM what tools exist.

### Recommended Agent Prompt

Add this to your `CLAUDE.md`, `AGENTS.md`, or system prompt to help the LLM use the Nais MCP effectively:

```
You have access to the Nais MCP server for interacting with the Nais platform.

When asked about Nais resources (teams, applications, jobs, deployments, costs, vulnerabilities):
1. Start with `whoami` or `get_user_teams` to understand the current context
2. Use `list_*` tools to discover resources before fetching details
3. Use `get_*` tools for detailed information about specific resources
4. Use `search` to find resources across the platform

The `schema_*` tools let you explore the Nais GraphQL API schema if you need to understand available data structures.

For cost analysis, use `get_workload_costs` with date ranges (YYYY-MM-DD format) to identify expensive workloads.

For vulnerability analysis:
- Use `get_team_vulnerabilities` for a team-wide summary (counts by severity, risk score)
- Use `get_app_vulnerabilities` or `get_job_vulnerabilities` for detailed CVE information on specific workloads
- Filter by severity (CRITICAL, HIGH, MEDIUM, LOW, UNASSIGNED) to focus on high-priority issues

For monitoring and alerts:
- Use `list_alerts` to see Prometheus alerts for a team (FIRING, PENDING, INACTIVE)
- Filter by environment or state to focus on active issues
- Firing alerts include alarm details with action, consequence, and summary

For issues (platform-detected problems):
- Use `list_issues` to see issues affecting team workloads
- Issue types include: no running instances, vulnerable images, failed job runs, missing SBOMs, deprecated ingresses/registries, SQL/OpenSearch/Valkey problems
- Filter by severity (CRITICAL, WARNING, TODO) or environment

Tool responses include relevant console_url fields automatically - use these to provide clickable links to users.
```

## Resources

The MCP server also exposes resources that can be read by clients:

| Resource URI | Description |
|--------------|-------------|
| `nais://schema` | The complete Nais GraphQL API schema |

## Security

- **Read-only**: The MCP server only exposes read operations
- **Team scoping**: Use `--team` flags to restrict which teams the LLM can access
- **Rate limiting**: Built-in rate limiting prevents API abuse
- **Your credentials**: Operations are performed using your authenticated identity