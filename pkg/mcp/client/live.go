//go:build !mock

// Package client provides the GraphQL client interface for MCP operations.
package client

import (
	"context"
	"fmt"
	"time"

	"github.com/nais/cli/internal/naisapi"
	"github.com/nais/cli/internal/naisapi/gql"
)

// LiveClient implements the Client interface using the real Nais API.
type LiveClient struct{}

// NewLiveClient creates a new live client.
func NewLiveClient() *LiveClient {
	return &LiveClient{}
}

// GetCurrentUser returns the current authenticated user.
func (c *LiveClient) GetCurrentUser(ctx context.Context) (*User, error) {
	user, err := naisapi.GetAuthenticatedUser(ctx)
	if err != nil {
		return nil, err
	}

	isAdmin := naisapi.IsConsoleAdmin(ctx)

	return &User{
		Name:    user.Email(), // AuthenticatedUser interface only has Email(), not Name()
		Email:   user.Email(),
		IsAdmin: isAdmin,
	}, nil
}

// GetUserTeams returns the teams the current user is a member of.
func (c *LiveClient) GetUserTeams(ctx context.Context) ([]gql.UserTeamsMeUserTeamsTeamMemberConnectionNodesTeamMember, error) {
	return naisapi.GetUserTeams(ctx)
}

// ListTeams returns all teams.
func (c *LiveClient) ListTeams(ctx context.Context) (*gql.TeamsResponse, error) {
	return naisapi.GetAllTeams(ctx)
}

// ListTeamsWithFilter returns teams matching the filter criteria.
func (c *LiveClient) ListTeamsWithFilter(ctx context.Context, filter gql.TeamFilter, first int, orderBy gql.TeamOrder) (*gql.GetTeamsWithFilterResponse, error) {
	return naisapi.GetTeamsWithFilter(ctx, filter, first, orderBy)
}

// GetTeam returns a team by slug with full details.
func (c *LiveClient) GetTeam(ctx context.Context, slug string) (*gql.GetTeamBySlugResponse, error) {
	return naisapi.GetTeam(ctx, slug)
}

// GetTeamMembers returns the members of a team.
func (c *LiveClient) GetTeamMembers(ctx context.Context, slug string) ([]gql.TeamMembersTeamMembersTeamMemberConnectionNodesTeamMember, error) {
	client, err := naisapi.GraphqlClient(ctx)
	if err != nil {
		return nil, err
	}

	resp, err := gql.TeamMembers(ctx, client, slug)
	if err != nil {
		return nil, err
	}

	return resp.Team.Members.Nodes, nil
}

// GetTeamMembersPaginated returns the members of a team with pagination support.
func (c *LiveClient) GetTeamMembersPaginated(ctx context.Context, slug string, first int, after string) (*gql.GetTeamMembersPaginatedResponse, error) {
	return naisapi.GetTeamMembersPaginated(ctx, slug, first, after)
}

// GetTeamEnvironments returns the environments for a team.
func (c *LiveClient) GetTeamEnvironments(ctx context.Context, slug string) (*gql.GetTeamEnvironmentsResponse, error) {
	return naisapi.GetTeamEnvironments(ctx, slug)
}

// ListApplications returns applications for a team.
func (c *LiveClient) ListApplications(ctx context.Context, teamSlug string, orderBy gql.ApplicationOrder, filter gql.TeamApplicationsFilter) (*gql.GetTeamApplicationsResponse, error) {
	client, err := naisapi.GraphqlClient(ctx)
	if err != nil {
		return nil, err
	}

	return gql.GetTeamApplications(ctx, client, teamSlug, orderBy, filter)
}

// ListApplicationsPaginated returns a paginated list of applications with minimal data.
func (c *LiveClient) ListApplicationsPaginated(ctx context.Context, teamSlug string, first int, after string, orderField string, orderDir string, envFilter string) (*gql.ListApplicationsPaginatedResponse, error) {
	return naisapi.ListApplicationsPaginated(ctx, teamSlug, first, after, orderField, orderDir, envFilter)
}

// GetApplication returns a specific application.
func (c *LiveClient) GetApplication(ctx context.Context, teamSlug, name, environment string) (*Application, error) {
	client, err := naisapi.GraphqlClient(ctx)
	if err != nil {
		return nil, err
	}

	filter := gql.TeamApplicationsFilter{
		Name:         name,
		Environments: []string{environment},
	}
	resp, err := gql.GetTeamApplications(ctx, client, teamSlug, gql.ApplicationOrder{}, filter)
	if err != nil {
		return nil, err
	}

	if len(resp.Team.Applications.Nodes) == 0 {
		return nil, nil
	}

	app := resp.Team.Applications.Nodes[0]
	return &Application{
		Name:        app.Name,
		TeamSlug:    teamSlug,
		Environment: app.TeamEnvironment.Environment.Name,
		State:       app.State,
	}, nil
}

// GetApplicationDetails returns detailed information about a specific application.
func (c *LiveClient) GetApplicationDetails(ctx context.Context, teamSlug, appName string, environments []string) (*gql.GetApplicationDetailsResponse, error) {
	return naisapi.GetApplicationDetails(ctx, teamSlug, appName, environments)
}

// GetApplicationInstances returns instances for a specific application.
func (c *LiveClient) GetApplicationInstances(ctx context.Context, teamSlug, appName string, environments []string) (*gql.GetApplicationInstancesDetailedResponse, error) {
	return naisapi.GetApplicationInstancesDetailed(ctx, teamSlug, appName, environments)
}

// ListWorkloads returns workloads for a team with filtering options.
func (c *LiveClient) ListWorkloads(ctx context.Context, teamSlug string, filter gql.TeamWorkloadsFilter, first int) (*gql.GetTeamWorkloadsWithFilterResponse, error) {
	return naisapi.GetTeamWorkloadsWithFilter(ctx, teamSlug, filter, first)
}

// ListJobs returns jobs for a team.
func (c *LiveClient) ListJobs(ctx context.Context, teamSlug string) ([]Job, error) {
	workloads, err := naisapi.GetTeamWorkloads(ctx, teamSlug)
	if err != nil {
		return nil, err
	}

	var jobs []Job
	for _, w := range workloads {
		if job, ok := w.(*gql.GetTeamWorkloadsTeamWorkloadsWorkloadConnectionNodesJob); ok {
			jobs = append(jobs, Job{
				Name:        job.Name,
				TeamSlug:    teamSlug,
				Environment: job.TeamEnvironment.Environment.Name,
				State:       job.JobState,
			})
		}
	}

	return jobs, nil
}

// ListJobsPaginated returns a paginated list of jobs with minimal data.
func (c *LiveClient) ListJobsPaginated(ctx context.Context, teamSlug string, first int, after string, orderField string, orderDir string, envFilter string) (*gql.ListJobsPaginatedResponse, error) {
	return naisapi.ListJobsPaginated(ctx, teamSlug, first, after, orderField, orderDir, envFilter)
}

// ListDeploymentsPaginated returns a paginated list of deployments with minimal data.
func (c *LiveClient) ListDeploymentsPaginated(ctx context.Context, teamSlug string, first int, after string) (*gql.ListDeploymentsPaginatedResponse, error) {
	return naisapi.ListDeploymentsPaginated(ctx, teamSlug, first, after)
}

// GetTeamWorkloadCosts returns cost information for all workloads in a team, grouped by environment.
func (c *LiveClient) GetTeamWorkloadCosts(ctx context.Context, teamSlug string, from, to time.Time) (*gql.GetTeamWorkloadCostsResponse, error) {
	return naisapi.GetTeamWorkloadCosts(ctx, teamSlug, from, to)
}

// GetJob returns a specific job.
func (c *LiveClient) GetJob(ctx context.Context, teamSlug, name, environment string) (*Job, error) {
	jobs, err := c.ListJobs(ctx, teamSlug)
	if err != nil {
		return nil, err
	}

	for _, j := range jobs {
		if j.Name == name && j.Environment == environment {
			return &j, nil
		}
	}

	return nil, nil
}

// GetJobDetails returns detailed information about a specific job.
func (c *LiveClient) GetJobDetails(ctx context.Context, teamSlug, jobName string, environments []string) (*gql.GetJobDetailsResponse, error) {
	return naisapi.GetJobDetails(ctx, teamSlug, jobName, environments)
}

// GetTeamDeployments returns recent deployments for a team.
func (c *LiveClient) GetTeamDeployments(ctx context.Context, slug string, first int) (*gql.GetTeamDeploymentsResponse, error) {
	return naisapi.GetTeamDeployments(ctx, slug, first)
}

// GetTeamIssues returns issues for a team with optional filtering.
func (c *LiveClient) GetTeamIssues(ctx context.Context, slug string, filter gql.IssueFilter, first int) (*gql.GetTeamIssuesResponse, error) {
	return naisapi.GetTeamIssues(ctx, slug, filter, first)
}

// GetTeamRepositories returns repositories for a team.
func (c *LiveClient) GetTeamRepositories(ctx context.Context, slug string, first int) (*gql.GetTeamRepositoriesResponse, error) {
	return naisapi.GetTeamRepositories(ctx, slug, first)
}

// GetTeamVulnerabilitySummary returns vulnerability summary for a team.
func (c *LiveClient) GetTeamVulnerabilitySummary(ctx context.Context, slug string, filter gql.TeamVulnerabilitySummaryFilter) (*gql.GetTeamVulnerabilitySummaryResponse, error) {
	return naisapi.GetTeamVulnerabilitySummary(ctx, slug, filter)
}

// GetTeamCost returns cost information for a team.
func (c *LiveClient) GetTeamCost(ctx context.Context, slug string) (*gql.GetTeamCostResponse, error) {
	return naisapi.GetTeamCost(ctx, slug)
}

// Search performs a search across entities in the Nais API.
func (c *LiveClient) Search(ctx context.Context, filter gql.SearchFilter, first int) (*gql.SearchResponse, error) {
	return naisapi.Search(ctx, filter, first)
}

// ListEnvironments returns all environments.
func (c *LiveClient) ListEnvironments(ctx context.Context) (*gql.EnvironmentsResponse, error) {
	client, err := naisapi.GraphqlClient(ctx)
	if err != nil {
		return nil, err
	}

	return gql.Environments(ctx, client)
}

// GetSchema returns the GraphQL schema.
func (c *LiveClient) GetSchema(ctx context.Context) (string, error) {
	return naisapi.PullSchema(ctx, nil)
}

// GetConsoleURL returns the base console URL for the current tenant.
func (c *LiveClient) GetConsoleURL(ctx context.Context) (string, error) {
	user, err := naisapi.GetAuthenticatedUser(ctx)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("https://%s", user.ConsoleHost()), nil
}

// GetAppVulnerabilities returns detailed vulnerability information for an application's image.
func (c *LiveClient) GetAppVulnerabilities(ctx context.Context, teamSlug, appName, environment string, first int, severity *gql.ImageVulnerabilitySeverity) (*gql.GetAppVulnerabilitiesResponse, error) {
	return naisapi.GetAppVulnerabilities(ctx, teamSlug, appName, environment, first, severity)
}

// GetJobVulnerabilities returns detailed vulnerability information for a job's image.
func (c *LiveClient) GetJobVulnerabilities(ctx context.Context, teamSlug, jobName, environment string, first int, severity *gql.ImageVulnerabilitySeverity) (*gql.GetJobVulnerabilitiesResponse, error) {
	return naisapi.GetJobVulnerabilities(ctx, teamSlug, jobName, environment, first, severity)
}

// GetTeamAlerts returns alerts for a team with optional filtering.
func (c *LiveClient) GetTeamAlerts(ctx context.Context, slug string, first int, envFilter string, stateFilter []gql.AlertState) (*gql.GetTeamAlertsResponse, error) {
	return naisapi.GetTeamAlerts(ctx, slug, first, envFilter, stateFilter)
}

// GetTeamIssuesDetailed returns issues for a team with workload information.
func (c *LiveClient) GetTeamIssuesDetailed(ctx context.Context, slug string, first int, envFilter string, severityFilter *gql.Severity) (*gql.GetTeamIssuesDetailedResponse, error) {
	return naisapi.GetTeamIssuesDetailed(ctx, slug, first, envFilter, severityFilter)
}

// GetTeamWorkloadUtilization returns CPU and memory utilization for all workloads in a team.
func (c *LiveClient) GetTeamWorkloadUtilization(ctx context.Context, slug string) (*gql.GetTeamWorkloadUtilizationResponse, error) {
	return naisapi.GetTeamWorkloadUtilization(ctx, slug)
}
