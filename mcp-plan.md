# MCP Service Implementation Plan for Nais CLI

## Overview

This document outlines a plan to implement an MCP (Model Context Protocol) service for the Nais CLI using the `mcp-go` framework (https://mcp-go.dev/). This will allow AI assistants to interact with the Nais API on behalf of users.

## Goals

1. Enable AI assistants to query Nais platform data through MCP
2. Maintain security by defaulting to read-only operations
3. Follow existing project patterns and conventions
4. Provide a reusable package that can be used in other projects
5. Support multiple transport options (STDIO, HTTP, SSE)

## Architecture

```
┌─────────────────────────────────────────────────────────┐
│  pkg/mcp (Public API - reusable across projects)        │
│  ├── server.go        # MCP server setup & config       │
│  ├── tools/           # Tool definitions & handlers     │
│  ├── resources/       # Resource definitions            │
│  └── prompts/         # Prompt templates (future)       │
└─────────────────────────────────────────────────────────┘
                           │
                           ▼
┌─────────────────────────────────────────────────────────┐
│  internal/mcp/command (Private - CLI command only)      │
│  ├── mcp.go           # Command definition              │
│  └── flag/flag.go     # Command flags                   │
└─────────────────────────────────────────────────────────┘
                           │
                           ▼
┌─────────────────────────────────────────────────────────┐
│  nais alpha mcp [flags]                                 │
│  └── Transports: --stdio | --http | --sse              │
└─────────────────────────────────────────────────────────┘
```

## File Structure

```
cli/
├── pkg/mcp/                          # Public API (reusable)
│   ├── server.go                     # MCP server factory & configuration
│   ├── options.go                    # Server options and configuration
│   ├── ratelimit.go                  # Client-side rate limiting
│   ├── logging.go                    # MCP operation logging
│   ├── tools/
│   │   ├── tools.go                  # Tool registration entry point
│   │   ├── user.go                   # User/authentication tools
│   │   ├── teams.go                  # Team-related tools
│   │   ├── workloads.go              # Application and job tools
│   │   ├── environments.go           # Environment tools
│   │   ├── search.go                 # Search functionality
│   │   ├── deployments.go            # Deployment tools
│   │   ├── issues.go                 # Issues and vulnerabilities
│   │   └── costs.go                  # Cost-related tools
│   ├── resources/
│   │   └── resources.go              # Resource definitions
│   └── client/
│       ├── client.go                 # GraphQL client interface
│       ├── live.go                   # Live API client
│       └── mock.go                   # Mock client (build tag: mock)
│
└── internal/mcp/
    └── command/
        ├── mcp.go                    # Main command definition
        └── flag/
            └── flag.go               # Command flags
```

## Command Definition

The command will be added under `nais alpha mcp` following the existing naistrix command pattern.

### Flags

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--transport` | string | `stdio` | Transport type: `stdio`, `http`, or `sse` |
| `--listen` | string | `:8080` | Listen address for HTTP/SSE transports |
| `--log-file` | string | - | Optional file path for logging MCP operations |
| `--log-level` | string | `info` | Log level: `debug`, `info`, `warn`, `error` |
| `--rate-limit` | int | `10` | Maximum requests per minute (0 = unlimited) |
| `--team` | []string | - | Scope operations to specific team(s). Can be repeated. (default: user's teams) |

## Transport Options

Users can choose their preferred transport:

### STDIO (Default)
- Best for: CLI integrations, Claude Desktop, local AI assistants
- Communication via stdin/stdout
- Logs go to stderr (won't interfere with protocol)

### HTTP (Streamable HTTP)
- Best for: Web services, REST-like integrations, load-balanced deployments
- Traditional request/response
- Stateless clients

### SSE (Server-Sent Events)
- Best for: Web applications, real-time notifications, browser-based tools
- HTTP-based streaming
- Multiple concurrent clients

## Proposed Tools

### User/Authentication Tools

| Tool Name | Description | Parameters |
|-----------|-------------|------------|
| `whoami` | Get current authenticated user information | - |
| `get_user_teams` | Get teams the current user is a member of | - |

### Team Tools

| Tool Name | Description | Parameters |
|-----------|-------------|------------|
| `list_teams` | List all teams (or user's teams) | `all?: boolean`, `limit?: int` |
| `get_team` | Get detailed team information | `slug: string` |
| `get_team_members` | List members of a team | `slug: string` |
| `get_team_workloads` | List all workloads for a team | `slug: string` |
| `get_team_repositories` | List repositories associated with a team | `slug: string` |

### Application Tools

| Tool Name | Description | Parameters |
|-----------|-------------|------------|
| `list_applications` | List applications for a team | `team_slug: string`, `environment?: string` |
| `get_application` | Get application details | `team_slug: string`, `name: string`, `environment: string` |
| `get_application_instances` | Get running instances of an application | `team_slug: string`, `name: string`, `environment: string` |
| `get_application_issues` | Get issues affecting an application | `team_slug: string`, `name: string`, `environment: string`, `severity?: enum` |
| `get_application_manifest` | Get the application manifest (YAML) | `team_slug: string`, `name: string`, `environment: string` |

### Job Tools

| Tool Name | Description | Parameters |
|-----------|-------------|------------|
| `list_jobs` | List jobs for a team | `team_slug: string`, `environment?: string` |
| `get_job` | Get job details | `team_slug: string`, `name: string`, `environment: string` |

### Environment Tools

| Tool Name | Description | Parameters |
|-----------|-------------|------------|
| `list_environments` | List all available environments | - |
| `get_environment` | Get environment details | `name: string` |

### Search Tools

| Tool Name | Description | Parameters |
|-----------|-------------|------------|
| `search` | Search across all entities | `query: string`, `type?: enum(APP, JOB, TEAM, etc.)` |

### Deployment Tools

> **Note:** When `--team` flag is not provided, tools automatically scope to teams the current user is a member of.

| Tool Name | Description | Parameters |
|-----------|-------------|------------|
| `get_deployments` | Get recent deployments for a team | `team_slug: string`, `environment?: string`, `limit?: int` |
| `get_activity_log` | Get activity log entries | `team_slug: string`, `limit?: int` |

### Security Tools

| Tool Name | Description | Parameters |
|-----------|-------------|------------|
| `get_vulnerability_summary` | Get vulnerability summary for team or tenant | `team_slug?: string` |
| `get_image_vulnerabilities` | Get vulnerabilities for a container image | `image_name: string`, `severity?: enum` |

### Cost Tools

| Tool Name | Description | Parameters |
|-----------|-------------|------------|
| `get_cost_summary` | Get cost summary for a period | `team_slug?: string`, `from: date`, `to: date` |
| `get_workload_cost` | Get cost for a specific workload | `team_slug: string`, `name: string`, `environment: string` |

### Alert Tools

| Tool Name | Description | Parameters |
|-----------|-------------|------------|
| `list_alerts` | List alerts for a team | `team_slug: string`, `environment?: string`, `state?: enum` |

## Resources

| Resource URI | MIME Type | Description |
|--------------|-----------|-------------|
| `nais://schema` | `text/plain` | The GraphQL schema |
| `nais://teams` | `application/json` | Dynamic list of accessible teams |
| `nais://environments` | `application/json` | Available environments list |
| `nais://features` | `application/json` | Enabled platform features |

## Prompts (Deferred to Future Phase)

Prompts will be implemented in a future phase. They would provide pre-built conversation templates for common tasks like troubleshooting and cost analysis.

## Client-Side Rate Limiting

Rate limiting will be implemented to prevent overwhelming the API:

- Default: 10 requests per minute
- Configurable via `--rate-limit` flag
- Uses token bucket algorithm
- Returns clear error when rate limited
- Rate limit state is per-server-instance

## Logging

MCP operations will be logged locally:

- **Default**: Logs to stderr (doesn't interfere with STDIO transport)
- **Optional**: Log to file via `--log-file` flag
- **Log levels**: debug, info, warn, error
- **Logged information**:
  - Tool invocations (tool name, parameters, duration)
  - Resource reads
  - Errors and warnings
  - Rate limit events

## Mock GraphQL Client

A mock GraphQL client will be available for development and testing without API access:

### Build Tags

```go
// live.go
//go:build !mock

// mock.go  
//go:build mock
```

### Usage

```bash
# Build with live API client (default)
go build ./cmd/nais

# Build with mock client for testing
go build -tags mock ./cmd/nais
```

### Mock Data

The mock client will provide deterministic sample data covering specific test cases:

**Teams:**
- `team-alpha` - Active team with multiple members and workloads
- `team-beta` - Team with minimal configuration
- `team-empty` - Team with no workloads

**Applications (various states):**
- `app-healthy` - Running application with no issues
- `app-failing-instance` - Application with a failing instance
- `app-crashloop` - Application in CrashLoopBackOff state
- `app-pending` - Application stuck in pending state
- `app-high-cpu` - Application with high CPU utilization
- `app-vulnerable` - Application with critical vulnerabilities

**Jobs:**
- `job-successful` - Job that completed successfully
- `job-failed` - Job that failed

**Environments:**
- `dev` - Development environment
- `prod` - Production environment

**Other test data:**
- Sample deployments (successful, failed, in-progress)
- Sample alerts (firing, inactive, pending)
- Sample cost data across teams
- Sample vulnerability summaries

Mock data is deterministic to enable:
- Reproducible tests
- Consistent development experience
- Predictable demos and documentation
- Specific test cases for edge conditions

## Implementation Phases

### Phase 1: Core Infrastructure
1. Add `github.com/mark3labs/mcp-go` dependency to `go.mod`
2. Create `pkg/mcp` package structure
3. Implement server factory with transport options
4. Create command in `internal/mcp/command`
5. Wire command into `nais alpha mcp`
6. Implement client interface with live implementation
7. Implement basic rate limiting
8. Set up logging infrastructure

### Phase 2: Essential Tools
1. `whoami` - Current user info
2. `get_user_teams` - User's teams
3. `list_teams` / `get_team` - Team operations
4. `list_applications` / `get_application` - Application operations
5. `list_environments` / `get_environment` - Environment operations

### Phase 3: Extended Query Tools
1. `get_application_instances` - Instance information
2. `get_application_issues` / `get_team_issues` - Issues
3. `get_deployments` - Deployment history
4. `get_activity_log` - Activity log
5. `search` - Cross-entity search
6. `list_alerts` - Alerting

### Phase 4: Security & Cost Tools
1. `get_vulnerability_summary` - Security information
2. `get_image_vulnerabilities` - Image vulnerabilities
3. `get_cost_summary` / `get_workload_cost` - Cost data

### Phase 5: Resources
1. Schema resource (`nais://schema`)
2. Teams and environments resources
3. Features resource

### Phase 6: Mock Client
1. Implement mock client with build tag
2. Create sample data fixtures
3. Add integration tests using mock

### Future Phases
- Prompts for guided workflows
- Infrastructure tools (SQL, Valkey, OpenSearch, Kafka, etc.)
- Mutation tools (with safety guards)

## Safety Considerations

1. **Read-Only**: No mutations in initial implementation
2. **Authentication**: Leverages existing nais CLI authentication flow
3. **Authorization**: Relies on Nais API's existing RBAC
4. **Rate Limiting**: Client-side rate limiting prevents API abuse
5. **Logging**: All operations logged for debugging and audit
6. **Secret Protection**: Never expose actual secret values

## Dependencies

- `github.com/mark3labs/mcp-go` - MCP server implementation
- Existing `naisapi` package for GraphQL client and authentication
- Existing `gql` package for generated GraphQL types

## Testing Strategy

1. **Unit tests**: Individual tool handlers with mock client
2. **Integration tests**: Full server with mock GraphQL client (build tag)
3. **Manual testing**: With Claude Desktop or other MCP clients
4. **CI**: Tests run with both live interface (mocked) and mock build tag

## Usage Examples

```bash
# Start MCP server with STDIO transport (default)
nais alpha mcp

# Start MCP server with HTTP transport
nais alpha mcp --transport http --listen :8080

# Start MCP server with SSE transport
nais alpha mcp --transport sse --listen :8080

# With custom rate limit
nais alpha mcp --rate-limit 50

# With logging to file
nais alpha mcp --log-file /var/log/nais-mcp.log --log-level debug

# Disable rate limiting
nais alpha mcp --rate-limit 0

# Scope to a specific team
nais alpha mcp --team my-team

# Scope to multiple teams
nais alpha mcp --team team-a --team team-b
```

## MCP Client Configuration

### Claude Desktop (`claude_desktop_config.json`)

```json
{
  "mcpServers": {
    "nais": {
      "command": "nais",
      "args": ["alpha", "mcp"]
    }
  }
}
```

## Decisions Made

1. **Team scoping**: `--team` flag (repeatable) available; defaults to user's teams when not provided
2. **Mock client**: Deterministic data for reproducible tests and demos
3. **Rate limit**: 10 requests per minute default
4. **Alerts over issues**: Alerts supersede issues, no issue-specific tools needed

## Open Questions

1. Should mock data be in separate fixture files or embedded in code?
2. Should we add health check endpoint for HTTP/SSE transports?