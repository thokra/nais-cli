// Package client provides the GraphQL client interface for MCP operations.
package client

import (
	"context"
	"fmt"
	"time"

	"github.com/nais/cli/internal/naisapi/gql"
)

// Client defines the interface for GraphQL operations used by MCP tools.
// This interface allows for both live API clients and mock clients for testing.
type Client interface {
	// User operations
	GetCurrentUser(ctx context.Context) (*User, error)
	GetUserTeams(ctx context.Context) ([]gql.UserTeamsMeUserTeamsTeamMemberConnectionNodesTeamMember, error)

	// Team operations
	ListTeams(ctx context.Context) (*gql.TeamsResponse, error)
	ListTeamsWithFilter(ctx context.Context, filter *gql.TeamFilter, first int, orderBy *gql.TeamOrder) (*gql.GetTeamsWithFilterResponse, error)
	GetTeam(ctx context.Context, slug string) (*gql.GetTeamBySlugResponse, error)
	GetTeamMembers(ctx context.Context, slug string) ([]gql.TeamMembersTeamMembersTeamMemberConnectionNodesTeamMember, error)
	GetTeamMembersPaginated(ctx context.Context, slug string, first int, after string) (*gql.GetTeamMembersPaginatedResponse, error)
	GetTeamEnvironments(ctx context.Context, slug string) (*gql.GetTeamEnvironmentsResponse, error)

	// Application operations
	ListApplications(ctx context.Context, teamSlug string, orderBy *gql.ApplicationOrder, filter *gql.TeamApplicationsFilter) (*gql.GetTeamApplicationsResponse, error)
	ListApplicationsPaginated(ctx context.Context, teamSlug string, first int, after string, orderField string, orderDir string, envFilter string) (*gql.ListApplicationsPaginatedResponse, error)
	GetApplication(ctx context.Context, teamSlug, name, environment string) (*Application, error)
	GetApplicationDetails(ctx context.Context, teamSlug, appName string, environments []string) (*gql.GetApplicationDetailsResponse, error)
	GetApplicationInstances(ctx context.Context, teamSlug, appName string, environments []string) (*gql.GetApplicationInstancesDetailedResponse, error)

	// Workload operations (combined applications and jobs)
	ListWorkloads(ctx context.Context, teamSlug string, filter *gql.TeamWorkloadsFilter, first int) (*gql.GetTeamWorkloadsWithFilterResponse, error)

	// Job operations
	ListJobs(ctx context.Context, teamSlug string) ([]Job, error)
	ListJobsPaginated(ctx context.Context, teamSlug string, first int, after string, orderField string, orderDir string, envFilter string) (*gql.ListJobsPaginatedResponse, error)
	GetJob(ctx context.Context, teamSlug, name, environment string) (*Job, error)
	GetJobDetails(ctx context.Context, teamSlug, jobName string, environments []string) (*gql.GetJobDetailsResponse, error)

	// Deployment operations
	GetTeamDeployments(ctx context.Context, slug string, first int) (*gql.GetTeamDeploymentsResponse, error)
	ListDeploymentsPaginated(ctx context.Context, teamSlug string, first int, after string) (*gql.ListDeploymentsPaginatedResponse, error)

	// Cost operations
	GetTeamCost(ctx context.Context, slug string) (*gql.GetTeamCostResponse, error)
	GetTeamWorkloadCosts(ctx context.Context, teamSlug string, from, to time.Time) (*gql.GetTeamWorkloadCostsResponse, error)

	// Issue operations
	GetTeamIssues(ctx context.Context, slug string, filter *gql.IssueFilter, first int) (*gql.GetTeamIssuesResponse, error)

	// Repository operations
	GetTeamRepositories(ctx context.Context, slug string, first int) (*gql.GetTeamRepositoriesResponse, error)

	// Vulnerability operations
	GetTeamVulnerabilitySummary(ctx context.Context, slug string, filter *gql.TeamVulnerabilitySummaryFilter) (*gql.GetTeamVulnerabilitySummaryResponse, error)
	GetAppVulnerabilities(ctx context.Context, teamSlug, appName, environment string, first int, severity *gql.ImageVulnerabilitySeverity) (*gql.GetAppVulnerabilitiesResponse, error)
	GetJobVulnerabilities(ctx context.Context, teamSlug, jobName, environment string, first int, severity *gql.ImageVulnerabilitySeverity) (*gql.GetJobVulnerabilitiesResponse, error)

	// Alert operations
	GetTeamAlerts(ctx context.Context, slug string, first int, envFilter string, stateFilter []gql.AlertState) (*gql.GetTeamAlertsResponse, error)

	// Issue operations
	GetTeamIssuesDetailed(ctx context.Context, slug string, first int, envFilter string, severityFilter *gql.Severity) (*gql.GetTeamIssuesDetailedResponse, error)

	// Utilization operations
	GetTeamWorkloadUtilization(ctx context.Context, slug string) (*gql.GetTeamWorkloadUtilizationResponse, error)

	// Search operations
	Search(ctx context.Context, filter gql.SearchFilter, first int) (*gql.SearchResponse, error)

	// Environment operations
	ListEnvironments(ctx context.Context) (*gql.EnvironmentsResponse, error)

	// Schema operations
	GetSchema(ctx context.Context) (string, error)

	// Console URL operations
	GetConsoleURL(ctx context.Context) (string, error)
}

// ConsoleURLs provides helper methods to generate console URLs for various resources.
// These URLs correspond to routes in the nais/console-frontend SvelteKit application.
type ConsoleURLs struct {
	BaseURL string
}

// Team returns the console URL for a team dashboard.
func (c *ConsoleURLs) Team(teamSlug string) string {
	return fmt.Sprintf("%s/team/%s", c.BaseURL, teamSlug)
}

// TeamAlerts returns the console URL for team alerts.
func (c *ConsoleURLs) TeamAlerts(teamSlug string) string {
	return fmt.Sprintf("%s/team/%s/alerts", c.BaseURL, teamSlug)
}

// TeamApplications returns the console URL for team applications list.
func (c *ConsoleURLs) TeamApplications(teamSlug string) string {
	return fmt.Sprintf("%s/team/%s/applications", c.BaseURL, teamSlug)
}

// TeamJobs returns the console URL for team jobs list.
func (c *ConsoleURLs) TeamJobs(teamSlug string) string {
	return fmt.Sprintf("%s/team/%s/jobs", c.BaseURL, teamSlug)
}

// TeamIssues returns the console URL for team issues.
func (c *ConsoleURLs) TeamIssues(teamSlug string) string {
	return fmt.Sprintf("%s/team/%s/issues", c.BaseURL, teamSlug)
}

// TeamVulnerabilities returns the console URL for team vulnerabilities.
func (c *ConsoleURLs) TeamVulnerabilities(teamSlug string) string {
	return fmt.Sprintf("%s/team/%s/vulnerabilities", c.BaseURL, teamSlug)
}

// TeamCost returns the console URL for team cost.
func (c *ConsoleURLs) TeamCost(teamSlug string) string {
	return fmt.Sprintf("%s/team/%s/cost", c.BaseURL, teamSlug)
}

// TeamDeployments returns the console URL for team deployments.
func (c *ConsoleURLs) TeamDeployments(teamSlug string) string {
	return fmt.Sprintf("%s/team/%s/deploy", c.BaseURL, teamSlug)
}

// Application returns the console URL for an application.
func (c *ConsoleURLs) Application(teamSlug, env, appName string) string {
	return fmt.Sprintf("%s/team/%s/%s/app/%s", c.BaseURL, teamSlug, env, appName)
}

// ApplicationCost returns the console URL for application cost.
func (c *ConsoleURLs) ApplicationCost(teamSlug, env, appName string) string {
	return fmt.Sprintf("%s/team/%s/%s/app/%s/cost", c.BaseURL, teamSlug, env, appName)
}

// ApplicationDeploys returns the console URL for application deployments.
func (c *ConsoleURLs) ApplicationDeploys(teamSlug, env, appName string) string {
	return fmt.Sprintf("%s/team/%s/%s/app/%s/deploys", c.BaseURL, teamSlug, env, appName)
}

// ApplicationLogs returns the console URL for application logs.
func (c *ConsoleURLs) ApplicationLogs(teamSlug, env, appName string) string {
	return fmt.Sprintf("%s/team/%s/%s/app/%s/logs", c.BaseURL, teamSlug, env, appName)
}

// ApplicationManifest returns the console URL for application manifest.
func (c *ConsoleURLs) ApplicationManifest(teamSlug, env, appName string) string {
	return fmt.Sprintf("%s/team/%s/%s/app/%s/manifest", c.BaseURL, teamSlug, env, appName)
}

// ApplicationIngresses returns the console URL for application ingresses.
func (c *ConsoleURLs) ApplicationIngresses(teamSlug, env, appName string) string {
	return fmt.Sprintf("%s/team/%s/%s/app/%s/ingresses", c.BaseURL, teamSlug, env, appName)
}

// ApplicationVulnerabilities returns the console URL for application vulnerabilities.
func (c *ConsoleURLs) ApplicationVulnerabilities(teamSlug, env, appName string) string {
	return fmt.Sprintf("%s/team/%s/%s/app/%s/vulnerabilities", c.BaseURL, teamSlug, env, appName)
}

// Job returns the console URL for a job.
func (c *ConsoleURLs) Job(teamSlug, env, jobName string) string {
	return fmt.Sprintf("%s/team/%s/%s/job/%s", c.BaseURL, teamSlug, env, jobName)
}

// JobCost returns the console URL for job cost.
func (c *ConsoleURLs) JobCost(teamSlug, env, jobName string) string {
	return fmt.Sprintf("%s/team/%s/%s/job/%s/cost", c.BaseURL, teamSlug, env, jobName)
}

// JobDeploys returns the console URL for job deployments.
func (c *ConsoleURLs) JobDeploys(teamSlug, env, jobName string) string {
	return fmt.Sprintf("%s/team/%s/%s/job/%s/deploys", c.BaseURL, teamSlug, env, jobName)
}

// JobLogs returns the console URL for job logs.
func (c *ConsoleURLs) JobLogs(teamSlug, env, jobName string) string {
	return fmt.Sprintf("%s/team/%s/%s/job/%s/logs", c.BaseURL, teamSlug, env, jobName)
}

// JobManifest returns the console URL for job manifest.
func (c *ConsoleURLs) JobManifest(teamSlug, env, jobName string) string {
	return fmt.Sprintf("%s/team/%s/%s/job/%s/manifest", c.BaseURL, teamSlug, env, jobName)
}

// JobVulnerabilities returns the console URL for job vulnerabilities.
func (c *ConsoleURLs) JobVulnerabilities(teamSlug, env, jobName string) string {
	return fmt.Sprintf("%s/team/%s/%s/job/%s/vulnerabilities", c.BaseURL, teamSlug, env, jobName)
}

// PostgresInstance returns the console URL for a PostgreSQL instance.
func (c *ConsoleURLs) PostgresInstance(teamSlug, env, instanceName string) string {
	return fmt.Sprintf("%s/team/%s/%s/postgres/%s", c.BaseURL, teamSlug, env, instanceName)
}

// OpenSearchInstance returns the console URL for an OpenSearch instance.
func (c *ConsoleURLs) OpenSearchInstance(teamSlug, env, instanceName string) string {
	return fmt.Sprintf("%s/team/%s/%s/opensearch/%s", c.BaseURL, teamSlug, env, instanceName)
}

// ValkeyInstance returns the console URL for a Valkey instance.
func (c *ConsoleURLs) ValkeyInstance(teamSlug, env, instanceName string) string {
	return fmt.Sprintf("%s/team/%s/%s/valkey/%s", c.BaseURL, teamSlug, env, instanceName)
}

// User represents the authenticated user.
type User struct {
	Name    string
	Email   string
	IsAdmin bool
}

// Application represents a Nais application with details.
type Application struct {
	Name            string
	TeamSlug        string
	Environment     string
	Image           string
	ImageTag        string
	State           gql.ApplicationState
	Ingresses       []string
	Instances       []ApplicationInstance
	Resources       *ApplicationResources
	Vulnerabilities *VulnerabilitySummary
	Deployments     []Deployment
}

// ApplicationResources represents resource configuration for an application.
type ApplicationResources struct {
	RequestsCPU    float64
	RequestsMemory int
	LimitsCPU      float64
	LimitsMemory   int
	MinInstances   int
	MaxInstances   int
}

// VulnerabilitySummary represents vulnerability counts for an image.
type VulnerabilitySummary struct {
	Total      int
	Critical   int
	High       int
	Medium     int
	Low        int
	Unassigned int
	RiskScore  int
}

// Deployment represents a deployment event.
type Deployment struct {
	ID         string
	CreatedAt  time.Time
	Repository string
	Deployer   string
	CommitSha  string
	Status     string
}

// ApplicationInstance represents a running instance of an application.
type ApplicationInstance struct {
	Name     string
	Status   gql.ApplicationInstanceState
	Restarts int
	Created  time.Time
	Message  string
}

// Job represents a Nais job.
type Job struct {
	Name        string
	TeamSlug    string
	Environment string
	Image       string
	State       gql.JobState
}
