# Suggested MCP Tools for Nais Console Data Access

This document outlines suggested read-only MCP tools for accessing Nais Console data. These tools are designed to enable programmatic querying and exploration of team infrastructure, workloads, and related resources.

---

## Team Management

### `list_teams`
List all available teams with their slug and purpose.
- **Parameters**: None (or optional pagination)
- **Returns**: Array of teams with `slug`, `purpose`

### `get_team`
Get detailed information about a specific team.
- **Parameters**: `team_slug` (required)
- **Returns**: Team details including purpose, member count, inventory counts (apps, jobs, databases, etc.)

### `get_team_members`
List all members of a team.
- **Parameters**: `team_slug` (required), pagination options
- **Returns**: Array of members with `name`, `email`, `role` (OWNER/MEMBER)

### `get_user_teams`
Get all teams the current user is a member of.
- **Parameters**: None
- **Returns**: Array of teams with user's role in each

---

## Applications & Jobs (Workloads)

### `list_applications`
List all applications for a team.
- **Parameters**: `team_slug` (required), `environment` (optional), pagination/ordering options
- **Returns**: Array of applications with `name`, `environment`, `state`, `instance_count`, `issue_count`, `last_deployment`

### `get_application`
Get detailed information about a specific application.
- **Parameters**: `team_slug`, `environment`, `app_name` (all required)
- **Returns**: Full application details including image, ingresses, resources (requests/limits), scaling config, instances, utilization, vulnerability summary

### `list_jobs`
List all jobs for a team.
- **Parameters**: `team_slug` (required), `environment` (optional), pagination/ordering options
- **Returns**: Array of jobs with `name`, `environment`, `state`, `schedule`, `last_run_status`, `issue_count`

### `get_job`
Get detailed information about a specific job.
- **Parameters**: `team_slug`, `environment`, `job_name` (all required)
- **Returns**: Full job details including image, schedule, recent runs, vulnerability summary

### `list_job_runs`
List recent runs for a specific job.
- **Parameters**: `team_slug`, `environment`, `job_name` (all required), pagination options
- **Returns**: Array of job runs with `start_time`, `end_time`, `status`, `message`

---

## Deployments

### `list_deployments`
List recent deployments for a team.
- **Parameters**: `team_slug` (required), pagination options
- **Returns**: Array of deployments with `id`, `environment`, `created_at`, `repository`, `commit_sha`, `deployer`, `status`

### `get_deployment`
Get details about a specific deployment.
- **Parameters**: `deployment_id` (required)
- **Returns**: Full deployment details including status history, affected resources

---

## Infrastructure Resources

### `list_sql_instances`
List all PostgreSQL/Cloud SQL instances for a team.
- **Parameters**: `team_slug` (required), pagination/ordering options
- **Returns**: Array of instances with `name`, `environment`, `state`, `version`, `connection_name`, `metrics` (CPU/memory/disk utilization)

### `get_sql_instance`
Get detailed information about a specific SQL instance.
- **Parameters**: `team_slug`, `environment`, `instance_name` (all required)
- **Returns**: Full instance details including metrics, cost, associated workload

### `list_kafka_topics`
List all Kafka topics for a team.
- **Parameters**: `team_slug` (required), pagination/ordering options
- **Returns**: Array of topics with `name`, `environment`

### `get_kafka_topic`
Get detailed information about a specific Kafka topic.
- **Parameters**: `team_slug`, `environment`, `topic_name` (all required)
- **Returns**: Full topic details including ACLs, configuration

### `list_buckets`
List all Cloud Storage buckets for a team.
- **Parameters**: `team_slug` (required), pagination/ordering options
- **Returns**: Array of buckets with `name`, `environment`, associated workload

### `list_bigquery_datasets`
List all BigQuery datasets for a team.
- **Parameters**: `team_slug` (required), pagination/ordering options
- **Returns**: Array of datasets with `name`, `environment`, associated workload

### `list_opensearch_instances`
List all OpenSearch instances for a team.
- **Parameters**: `team_slug` (required), pagination/ordering options
- **Returns**: Array of instances with `name`, `environment`, `state`, `issue_count`

### `list_valkey_instances`
List all Valkey (Redis-compatible) instances for a team.
- **Parameters**: `team_slug` (required), pagination/ordering options
- **Returns**: Array of instances with `name`, `environment`, `state`, `issue_count`

### `list_secrets`
List all secrets for a team.
- **Parameters**: `team_slug` (required), `environment` (optional), pagination options
- **Returns**: Array of secrets with `name`, `environment`, `last_modified`, `workload_count` (note: values are NOT exposed)

---

## Alerts & Issues

### `list_alerts`
List Prometheus alerts for a team.
- **Parameters**: `team_slug` (required), `state` filter (FIRING/PENDING/INACTIVE), `environment` (optional), pagination options
- **Returns**: Array of alerts with `name`, `state`, `query`, `duration`, `environment`, alarm details for firing alerts

### `list_issues`
List issues/problems affecting a team's resources.
- **Parameters**: `team_slug` (required), `severity` filter (CRITICAL/WARNING/TODO), `environment` (optional), pagination options
- **Returns**: Array of issues with `type`, `severity`, `message`, `resource_name`, `environment`

---

## Vulnerabilities

### `get_team_vulnerabilities`
Get vulnerability summary for a team.
- **Parameters**: `team_slug` (required)
- **Returns**: Summary with counts by severity (critical/high/medium/low/unassigned), risk score, SBOM coverage

### `get_app_vulnerabilities`
Get vulnerabilities for a specific application's image.
- **Parameters**: `team_slug`, `environment`, `app_name` (all required), `severity` filter (optional)
- **Returns**: Array of vulnerabilities with `CVE identifier`, `severity`, `package`, `description`

### `get_job_vulnerabilities`
Get vulnerabilities for a specific job's image.
- **Parameters**: `team_slug`, `environment`, `job_name` (all required), `severity` filter (optional)
- **Returns**: Array of vulnerabilities with `CVE identifier`, `severity`, `package`, `description`

### `get_cve_details`
Get details about a specific CVE.
- **Parameters**: `cve_identifier` (required, e.g., "CVE-2023-12345")
- **Returns**: CVE details including `title`, `description`, `severity`, `cvss_score`, `details_link`

### `list_cve_affected_workloads`
List all workloads affected by a specific CVE.
- **Parameters**: `cve_identifier` (required), pagination options
- **Returns**: Array of affected workloads with `team`, `environment`, `workload_name`, `image`

---

## Cost & Utilization

### `get_team_cost`
Get cost summary for a team.
- **Parameters**: `team_slug` (required), `from` date, `to` date (optional, defaults to last 30 days)
- **Returns**: Daily cost breakdown by service (Cloud SQL, Kafka, Storage, etc.)

### `get_workload_costs`
Get cost breakdown by workload for a team.
- **Parameters**: `team_slug` (required), `from` date, `to` date (optional)
- **Returns**: Array of workloads sorted by cost with `name`, `type`, `environment`, `cost`

### `get_team_utilization`
Get CPU and memory utilization for a team's workloads.
- **Parameters**: `team_slug` (required)
- **Returns**: Per-workload utilization data with `requested` vs `used` for CPU and memory

### `get_app_utilization`
Get detailed utilization for a specific application.
- **Parameters**: `team_slug`, `environment`, `app_name` (all required)
- **Returns**: CPU/memory utilization, recommendations for right-sizing

---

## Activity & Audit

### `get_activity_log`
Get activity log entries for a team.
- **Parameters**: `team_slug` (required), `activity_types` filter (optional), pagination options
- **Returns**: Array of log entries with `timestamp`, `actor`, `action`, `resource`, `message`

---

## Repositories

### `list_repositories`
List repositories associated with a team.
- **Parameters**: `team_slug` (required), pagination options
- **Returns**: Array of repositories with `name`

---

## Environments

### `list_environments`
List all available Nais environments/clusters.
- **Parameters**: None
- **Returns**: Array of environments with `name` and details

---

## Search

### `search`
Search across all Nais resources (teams, apps, jobs, databases, topics, etc.).
- **Parameters**: `query` (required)
- **Returns**: Array of matching resources with `type`, `name`, `team`, `environment`

---

## Utility

### `whoami`
Get information about the currently authenticated user.
- **Parameters**: None
- **Returns**: User's `name`, `email`, and teams

---

## Notes

- All list operations should support pagination (cursor-based)
- Date parameters should use ISO 8601 format (YYYY-MM-DD)
- Environment names are cluster identifiers (e.g., `dev`, `prod`)
- Team identifiers are slugs (lowercase, hyphenated strings)
- These tools are read-only; no mutations/changes are supported
