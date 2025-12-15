// Package client provides the GraphQL client interface for MCP operations.
package client

import (
	"context"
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
	ListTeamsWithFilter(ctx context.Context, filter gql.TeamFilter, first int, orderBy gql.TeamOrder) (*gql.GetTeamsWithFilterResponse, error)
	GetTeam(ctx context.Context, slug string) (*gql.GetTeamBySlugResponse, error)
	GetTeamMembers(ctx context.Context, slug string) ([]gql.TeamMembersTeamMembersTeamMemberConnectionNodesTeamMember, error)
	GetTeamEnvironments(ctx context.Context, slug string) (*gql.GetTeamEnvironmentsResponse, error)

	// Application operations
	ListApplications(ctx context.Context, teamSlug string, orderBy gql.ApplicationOrder, filter gql.TeamApplicationsFilter) (*gql.GetTeamApplicationsResponse, error)
	GetApplication(ctx context.Context, teamSlug, name, environment string) (*Application, error)
	GetApplicationDetails(ctx context.Context, teamSlug, appName string, environments []string) (*gql.GetApplicationDetailsResponse, error)
	GetApplicationInstances(ctx context.Context, teamSlug, appName string, environments []string) (*gql.GetApplicationInstancesDetailedResponse, error)

	// Workload operations (combined applications and jobs)
	ListWorkloads(ctx context.Context, teamSlug string, filter gql.TeamWorkloadsFilter, first int) (*gql.GetTeamWorkloadsWithFilterResponse, error)

	// Job operations
	ListJobs(ctx context.Context, teamSlug string) ([]Job, error)
	GetJob(ctx context.Context, teamSlug, name, environment string) (*Job, error)
	GetJobDetails(ctx context.Context, teamSlug, jobName string, environments []string) (*gql.GetJobDetailsResponse, error)

	// Deployment operations
	GetTeamDeployments(ctx context.Context, slug string, first int) (*gql.GetTeamDeploymentsResponse, error)

	// Issue operations
	GetTeamIssues(ctx context.Context, slug string, filter gql.IssueFilter, first int) (*gql.GetTeamIssuesResponse, error)

	// Secret operations
	GetTeamSecrets(ctx context.Context, slug string, filter gql.SecretFilter, first int) (*gql.GetTeamSecretsResponse, error)

	// Repository operations
	GetTeamRepositories(ctx context.Context, slug string, first int) (*gql.GetTeamRepositoriesResponse, error)

	// Vulnerability operations
	GetTeamVulnerabilitySummary(ctx context.Context, slug string, filter gql.TeamVulnerabilitySummaryFilter) (*gql.GetTeamVulnerabilitySummaryResponse, error)

	// Cost operations
	GetTeamCost(ctx context.Context, slug string) (*gql.GetTeamCostResponse, error)

	// Search operations
	Search(ctx context.Context, filter gql.SearchFilter, first int) (*gql.SearchResponse, error)

	// Environment operations
	ListEnvironments(ctx context.Context) (*gql.EnvironmentsResponse, error)

	// Schema operations
	GetSchema(ctx context.Context) (string, error)
}

// User represents the authenticated user.
type User struct {
	Name    string
	Email   string
	IsAdmin bool
}

// Application represents a Nais application with details.
type Application struct {
	Name        string
	TeamSlug    string
	Environment string
	Image       string
	State       gql.ApplicationState
	Ingresses   []string
	Instances   []ApplicationInstance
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
