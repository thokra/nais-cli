//go:build mock

// Package client provides the GraphQL client interface for MCP operations.
package client

import (
	"context"
	"time"

	"github.com/nais/cli/internal/naisapi/gql"
)

// Scenario represents a predefined mock scenario.
type Scenario string

const (
	// ScenarioHealthy represents an application without issues.
	ScenarioHealthy Scenario = "app-healthy"
	// ScenarioFailingInstance represents an application with failing instances.
	ScenarioFailingInstance Scenario = "app-failing-instance"
	// ScenarioCrashLoop represents an application in CrashLoopBackOff.
	ScenarioCrashLoop Scenario = "app-crashloop"
	// ScenarioPending represents an application with pending pods.
	ScenarioPending Scenario = "app-pending"
	// ScenarioHighCPU represents an application with high CPU utilization.
	ScenarioHighCPU Scenario = "app-high-cpu"
	// ScenarioVulnerable represents an application with critical vulnerabilities.
	ScenarioVulnerable Scenario = "app-vulnerable"
)

// MockClient implements the Client interface with deterministic mock data.
type MockClient struct {
	scenario Scenario
}

// NewMockClient creates a new mock client with the specified scenario.
func NewMockClient(scenario Scenario) *MockClient {
	return &MockClient{scenario: scenario}
}

// NewLiveClient returns a mock client when built with the mock tag.
// This allows for transparent testing without API access.
func NewLiveClient() *MockClient {
	return NewMockClient(ScenarioHealthy)
}

// SetScenario changes the current scenario.
func (c *MockClient) SetScenario(scenario Scenario) {
	c.scenario = scenario
}

// GetCurrentUser returns the current authenticated user (mock).
func (c *MockClient) GetCurrentUser(ctx context.Context) (*User, error) {
	return &User{
		Name:    "mock-user@example.com",
		Email:   "mock-user@example.com",
		IsAdmin: false,
	}, nil
}

// GetUserTeams returns the teams the current user is a member of (mock).
func (c *MockClient) GetUserTeams(ctx context.Context) ([]gql.UserTeamsMeUserTeamsTeamMemberConnectionNodesTeamMember, error) {
	return []gql.UserTeamsMeUserTeamsTeamMemberConnectionNodesTeamMember{
		{
			Role: gql.TeamMemberRoleMember,
			Team: gql.UserTeamsMeUserTeamsTeamMemberConnectionNodesTeamMemberTeam{
				Slug:    "team-alpha",
				Purpose: "Mock team for testing purposes",
			},
		},
		{
			Role: gql.TeamMemberRoleOwner,
			Team: gql.UserTeamsMeUserTeamsTeamMemberConnectionNodesTeamMemberTeam{
				Slug:    "team-beta",
				Purpose: "Another mock team for testing",
			},
		},
	}, nil
}

// ListTeams returns all teams (mock).
func (c *MockClient) ListTeams(ctx context.Context) (*gql.TeamsResponse, error) {
	return &gql.TeamsResponse{
		Teams: gql.TeamsTeamsTeamConnection{
			Nodes: []gql.TeamsTeamsTeamConnectionNodesTeam{
				{Slug: "team-alpha", Purpose: "Mock team for testing purposes"},
				{Slug: "team-beta", Purpose: "Another mock team for testing"},
				{Slug: "team-gamma", Purpose: "Third mock team"},
			},
		},
	}, nil
}

// ListTeamsWithFilter returns teams matching the filter criteria (mock).
func (c *MockClient) ListTeamsWithFilter(ctx context.Context, filter gql.TeamFilter, first int, orderBy gql.TeamOrder) (*gql.GetTeamsWithFilterResponse, error) {
	return &gql.GetTeamsWithFilterResponse{
		Teams: gql.GetTeamsWithFilterTeamsTeamConnection{
			Nodes: []gql.GetTeamsWithFilterTeamsTeamConnectionNodesTeam{
				{Slug: "team-alpha", Purpose: "Mock team for testing purposes", SlackChannel: "#team-alpha"},
				{Slug: "team-beta", Purpose: "Another mock team for testing", SlackChannel: "#team-beta"},
			},
			PageInfo: gql.GetTeamsWithFilterTeamsTeamConnectionPageInfo{
				HasNextPage: false,
				TotalCount:  2,
			},
		},
	}, nil
}

// GetTeam returns a team by slug with full details (mock).
func (c *MockClient) GetTeam(ctx context.Context, slug string) (*gql.GetTeamBySlugResponse, error) {
	teams := map[string]*gql.GetTeamBySlugResponse{
		"team-alpha": {
			Team: gql.GetTeamBySlugTeam{
				Slug:               "team-alpha",
				Purpose:            "Mock team for testing purposes",
				SlackChannel:       "#team-alpha",
				DeletionInProgress: false,
				ViewerIsOwner:      false,
				ViewerIsMember:     true,
				InventoryCounts: gql.GetTeamBySlugTeamInventoryCounts{
					Applications:     gql.GetTeamBySlugTeamInventoryCountsApplicationsTeamInventoryCountApplications{Total: 3},
					Jobs:             gql.GetTeamBySlugTeamInventoryCountsJobsTeamInventoryCountJobs{Total: 2},
					SqlInstances:     gql.GetTeamBySlugTeamInventoryCountsSqlInstancesTeamInventoryCountSqlInstances{Total: 1},
					Buckets:          gql.GetTeamBySlugTeamInventoryCountsBucketsTeamInventoryCountBuckets{Total: 2},
					BigQueryDatasets: gql.GetTeamBySlugTeamInventoryCountsBigQueryDatasetsTeamInventoryCountBigQueryDatasets{Total: 1},
					KafkaTopics:      gql.GetTeamBySlugTeamInventoryCountsKafkaTopicsTeamInventoryCountKafkaTopics{Total: 3},
					OpenSearches:     gql.GetTeamBySlugTeamInventoryCountsOpenSearchesTeamInventoryCountOpenSearches{Total: 0},
					Valkeys:          gql.GetTeamBySlugTeamInventoryCountsValkeysTeamInventoryCountValkeys{Total: 1},
				},
			},
		},
		"team-beta": {
			Team: gql.GetTeamBySlugTeam{
				Slug:               "team-beta",
				Purpose:            "Another mock team for testing",
				SlackChannel:       "#team-beta",
				DeletionInProgress: false,
				ViewerIsOwner:      true,
				ViewerIsMember:     true,
				InventoryCounts: gql.GetTeamBySlugTeamInventoryCounts{
					Applications:     gql.GetTeamBySlugTeamInventoryCountsApplicationsTeamInventoryCountApplications{Total: 5},
					Jobs:             gql.GetTeamBySlugTeamInventoryCountsJobsTeamInventoryCountJobs{Total: 1},
					SqlInstances:     gql.GetTeamBySlugTeamInventoryCountsSqlInstancesTeamInventoryCountSqlInstances{Total: 2},
					Buckets:          gql.GetTeamBySlugTeamInventoryCountsBucketsTeamInventoryCountBuckets{Total: 0},
					BigQueryDatasets: gql.GetTeamBySlugTeamInventoryCountsBigQueryDatasetsTeamInventoryCountBigQueryDatasets{Total: 0},
					KafkaTopics:      gql.GetTeamBySlugTeamInventoryCountsKafkaTopicsTeamInventoryCountKafkaTopics{Total: 1},
					OpenSearches:     gql.GetTeamBySlugTeamInventoryCountsOpenSearchesTeamInventoryCountOpenSearches{Total: 1},
					Valkeys:          gql.GetTeamBySlugTeamInventoryCountsValkeysTeamInventoryCountValkeys{Total: 0},
				},
			},
		},
	}

	if team, ok := teams[slug]; ok {
		return team, nil
	}
	return nil, nil
}

// GetTeamMembers returns the members of a team (mock).
func (c *MockClient) GetTeamMembers(ctx context.Context, slug string) ([]gql.TeamMembersTeamMembersTeamMemberConnectionNodesTeamMember, error) {
	return []gql.TeamMembersTeamMembersTeamMemberConnectionNodesTeamMember{
		{
			Role: gql.TeamMemberRoleOwner,
			User: gql.TeamMembersTeamMembersTeamMemberConnectionNodesTeamMemberUser{
				Name:  "Alice Owner",
				Email: "alice@example.com",
			},
		},
		{
			Role: gql.TeamMemberRoleMember,
			User: gql.TeamMembersTeamMembersTeamMemberConnectionNodesTeamMemberUser{
				Name:  "Bob Member",
				Email: "bob@example.com",
			},
		},
	}, nil
}

// GetTeamEnvironments returns the environments for a team (mock).
func (c *MockClient) GetTeamEnvironments(ctx context.Context, slug string) (*gql.GetTeamEnvironmentsResponse, error) {
	return &gql.GetTeamEnvironmentsResponse{
		Team: gql.GetTeamEnvironmentsTeam{
			Environments: []gql.GetTeamEnvironmentsTeamEnvironmentsTeamEnvironment{
				{
					Environment:        gql.GetTeamEnvironmentsTeamEnvironmentsTeamEnvironmentEnvironment{Name: "dev"},
					SlackAlertsChannel: "#team-dev-alerts",
				},
				{
					Environment:        gql.GetTeamEnvironmentsTeamEnvironmentsTeamEnvironmentEnvironment{Name: "staging"},
					SlackAlertsChannel: "#team-staging-alerts",
				},
				{
					Environment:        gql.GetTeamEnvironmentsTeamEnvironmentsTeamEnvironmentEnvironment{Name: "prod"},
					SlackAlertsChannel: "#team-prod-alerts",
				},
			},
		},
	}, nil
}

// ListApplications returns applications for a team (mock).
func (c *MockClient) ListApplications(ctx context.Context, teamSlug string, orderBy gql.ApplicationOrder, filter gql.TeamApplicationsFilter) (*gql.GetTeamApplicationsResponse, error) {
	apps := c.getMockApplications(teamSlug)

	// Apply filter if specified
	if filter.Name != "" {
		filtered := make([]gql.GetTeamApplicationsTeamApplicationsApplicationConnectionNodesApplication, 0)
		for _, app := range apps {
			if app.Name == filter.Name {
				filtered = append(filtered, app)
			}
		}
		apps = filtered
	}

	if len(filter.Environments) > 0 {
		filtered := make([]gql.GetTeamApplicationsTeamApplicationsApplicationConnectionNodesApplication, 0)
		for _, app := range apps {
			for _, env := range filter.Environments {
				if app.TeamEnvironment.Environment.Name == env {
					filtered = append(filtered, app)
					break
				}
			}
		}
		apps = filtered
	}

	return &gql.GetTeamApplicationsResponse{
		Team: gql.GetTeamApplicationsTeam{
			Applications: gql.GetTeamApplicationsTeamApplicationsApplicationConnection{
				Nodes: apps,
			},
		},
	}, nil
}

// getMockApplications returns mock applications based on the current scenario.
func (c *MockClient) getMockApplications(teamSlug string) []gql.GetTeamApplicationsTeamApplicationsApplicationConnectionNodesApplication {
	baseTime := time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC)

	switch c.scenario {
	case ScenarioHealthy:
		return []gql.GetTeamApplicationsTeamApplicationsApplicationConnectionNodesApplication{
			{
				Name: "healthy-app",
				TeamEnvironment: gql.GetTeamApplicationsTeamApplicationsApplicationConnectionNodesApplicationTeamEnvironment{
					Environment: gql.GetTeamApplicationsTeamApplicationsApplicationConnectionNodesApplicationTeamEnvironmentEnvironment{
						Name: "prod",
					},
				},
				State: gql.ApplicationStateRunning,
				Deployments: gql.GetTeamApplicationsTeamApplicationsApplicationConnectionNodesApplicationDeploymentsDeploymentConnection{
					Nodes: []gql.GetTeamApplicationsTeamApplicationsApplicationConnectionNodesApplicationDeploymentsDeploymentConnectionNodesDeployment{
						{CreatedAt: baseTime},
					},
				},
				Instances: gql.GetTeamApplicationsTeamApplicationsApplicationConnectionNodesApplicationInstancesApplicationInstanceConnection{
					Nodes: []gql.GetTeamApplicationsTeamApplicationsApplicationConnectionNodesApplicationInstancesApplicationInstanceConnectionNodesApplicationInstance{
						{Status: gql.GetTeamApplicationsTeamApplicationsApplicationConnectionNodesApplicationInstancesApplicationInstanceConnectionNodesApplicationInstanceStatus{State: gql.ApplicationInstanceStateRunning}},
						{Status: gql.GetTeamApplicationsTeamApplicationsApplicationConnectionNodesApplicationInstancesApplicationInstanceConnectionNodesApplicationInstanceStatus{State: gql.ApplicationInstanceStateRunning}},
					},
				},
			},
		}

	case ScenarioFailingInstance:
		return []gql.GetTeamApplicationsTeamApplicationsApplicationConnectionNodesApplication{
			{
				Name: "failing-app",
				TeamEnvironment: gql.GetTeamApplicationsTeamApplicationsApplicationConnectionNodesApplicationTeamEnvironment{
					Environment: gql.GetTeamApplicationsTeamApplicationsApplicationConnectionNodesApplicationTeamEnvironmentEnvironment{
						Name: "prod",
					},
				},
				State: gql.ApplicationStateNotRunning,
				Deployments: gql.GetTeamApplicationsTeamApplicationsApplicationConnectionNodesApplicationDeploymentsDeploymentConnection{
					Nodes: []gql.GetTeamApplicationsTeamApplicationsApplicationConnectionNodesApplicationDeploymentsDeploymentConnectionNodesDeployment{
						{CreatedAt: baseTime},
					},
				},
				Instances: gql.GetTeamApplicationsTeamApplicationsApplicationConnectionNodesApplicationInstancesApplicationInstanceConnection{
					Nodes: []gql.GetTeamApplicationsTeamApplicationsApplicationConnectionNodesApplicationInstancesApplicationInstanceConnectionNodesApplicationInstance{
						{Status: gql.GetTeamApplicationsTeamApplicationsApplicationConnectionNodesApplicationInstancesApplicationInstanceConnectionNodesApplicationInstanceStatus{State: gql.ApplicationInstanceStateRunning}},
						{Status: gql.GetTeamApplicationsTeamApplicationsApplicationConnectionNodesApplicationInstancesApplicationInstanceConnectionNodesApplicationInstanceStatus{State: gql.ApplicationInstanceStateFailing}},
					},
				},
			},
		}

	case ScenarioCrashLoop:
		return []gql.GetTeamApplicationsTeamApplicationsApplicationConnectionNodesApplication{
			{
				Name: "crashloop-app",
				TeamEnvironment: gql.GetTeamApplicationsTeamApplicationsApplicationConnectionNodesApplicationTeamEnvironment{
					Environment: gql.GetTeamApplicationsTeamApplicationsApplicationConnectionNodesApplicationTeamEnvironmentEnvironment{
						Name: "prod",
					},
				},
				State: gql.ApplicationStateNotRunning,
				Deployments: gql.GetTeamApplicationsTeamApplicationsApplicationConnectionNodesApplicationDeploymentsDeploymentConnection{
					Nodes: []gql.GetTeamApplicationsTeamApplicationsApplicationConnectionNodesApplicationDeploymentsDeploymentConnectionNodesDeployment{
						{CreatedAt: baseTime},
					},
				},
				Instances: gql.GetTeamApplicationsTeamApplicationsApplicationConnectionNodesApplicationInstancesApplicationInstanceConnection{
					Nodes: []gql.GetTeamApplicationsTeamApplicationsApplicationConnectionNodesApplicationInstancesApplicationInstanceConnectionNodesApplicationInstance{
						{Status: gql.GetTeamApplicationsTeamApplicationsApplicationConnectionNodesApplicationInstancesApplicationInstanceConnectionNodesApplicationInstanceStatus{State: gql.ApplicationInstanceStateFailing}},
						{Status: gql.GetTeamApplicationsTeamApplicationsApplicationConnectionNodesApplicationInstancesApplicationInstanceConnectionNodesApplicationInstanceStatus{State: gql.ApplicationInstanceStateFailing}},
					},
				},
			},
		}

	case ScenarioPending:
		return []gql.GetTeamApplicationsTeamApplicationsApplicationConnectionNodesApplication{
			{
				Name: "pending-app",
				TeamEnvironment: gql.GetTeamApplicationsTeamApplicationsApplicationConnectionNodesApplicationTeamEnvironment{
					Environment: gql.GetTeamApplicationsTeamApplicationsApplicationConnectionNodesApplicationTeamEnvironmentEnvironment{
						Name: "dev",
					},
				},
				State: gql.ApplicationStateUnknown,
				Deployments: gql.GetTeamApplicationsTeamApplicationsApplicationConnectionNodesApplicationDeploymentsDeploymentConnection{
					Nodes: []gql.GetTeamApplicationsTeamApplicationsApplicationConnectionNodesApplicationDeploymentsDeploymentConnectionNodesDeployment{
						{CreatedAt: baseTime},
					},
				},
				Instances: gql.GetTeamApplicationsTeamApplicationsApplicationConnectionNodesApplicationInstancesApplicationInstanceConnection{
					Nodes: []gql.GetTeamApplicationsTeamApplicationsApplicationConnectionNodesApplicationInstancesApplicationInstanceConnectionNodesApplicationInstance{},
				},
			},
		}

	case ScenarioHighCPU:
		return []gql.GetTeamApplicationsTeamApplicationsApplicationConnectionNodesApplication{
			{
				Name: "highcpu-app",
				TeamEnvironment: gql.GetTeamApplicationsTeamApplicationsApplicationConnectionNodesApplicationTeamEnvironment{
					Environment: gql.GetTeamApplicationsTeamApplicationsApplicationConnectionNodesApplicationTeamEnvironmentEnvironment{
						Name: "prod",
					},
				},
				State: gql.ApplicationStateRunning,
				Deployments: gql.GetTeamApplicationsTeamApplicationsApplicationConnectionNodesApplicationDeploymentsDeploymentConnection{
					Nodes: []gql.GetTeamApplicationsTeamApplicationsApplicationConnectionNodesApplicationDeploymentsDeploymentConnectionNodesDeployment{
						{CreatedAt: baseTime},
					},
				},
				Instances: gql.GetTeamApplicationsTeamApplicationsApplicationConnectionNodesApplicationInstancesApplicationInstanceConnection{
					Nodes: []gql.GetTeamApplicationsTeamApplicationsApplicationConnectionNodesApplicationInstancesApplicationInstanceConnectionNodesApplicationInstance{
						{Status: gql.GetTeamApplicationsTeamApplicationsApplicationConnectionNodesApplicationInstancesApplicationInstanceConnectionNodesApplicationInstanceStatus{State: gql.ApplicationInstanceStateRunning}},
						{Status: gql.GetTeamApplicationsTeamApplicationsApplicationConnectionNodesApplicationInstancesApplicationInstanceConnectionNodesApplicationInstanceStatus{State: gql.ApplicationInstanceStateRunning}},
					},
				},
			},
		}

	case ScenarioVulnerable:
		return []gql.GetTeamApplicationsTeamApplicationsApplicationConnectionNodesApplication{
			{
				Name: "vulnerable-app",
				TeamEnvironment: gql.GetTeamApplicationsTeamApplicationsApplicationConnectionNodesApplicationTeamEnvironment{
					Environment: gql.GetTeamApplicationsTeamApplicationsApplicationConnectionNodesApplicationTeamEnvironmentEnvironment{
						Name: "prod",
					},
				},
				State: gql.ApplicationStateRunning,
				Deployments: gql.GetTeamApplicationsTeamApplicationsApplicationConnectionNodesApplicationDeploymentsDeploymentConnection{
					Nodes: []gql.GetTeamApplicationsTeamApplicationsApplicationConnectionNodesApplicationDeploymentsDeploymentConnectionNodesDeployment{
						{CreatedAt: baseTime},
					},
				},
				Instances: gql.GetTeamApplicationsTeamApplicationsApplicationConnectionNodesApplicationInstancesApplicationInstanceConnection{
					Nodes: []gql.GetTeamApplicationsTeamApplicationsApplicationConnectionNodesApplicationInstancesApplicationInstanceConnectionNodesApplicationInstance{
						{Status: gql.GetTeamApplicationsTeamApplicationsApplicationConnectionNodesApplicationInstancesApplicationInstanceConnectionNodesApplicationInstanceStatus{State: gql.ApplicationInstanceStateRunning}},
					},
				},
			},
		}

	default:
		return []gql.GetTeamApplicationsTeamApplicationsApplicationConnectionNodesApplication{}
	}
}

// GetApplication returns a specific application (mock).
func (c *MockClient) GetApplication(ctx context.Context, teamSlug, name, environment string) (*Application, error) {
	apps := c.getMockApplications(teamSlug)

	for _, app := range apps {
		if app.Name == name && app.TeamEnvironment.Environment.Name == environment {
			return &Application{
				Name:        app.Name,
				TeamSlug:    teamSlug,
				Environment: app.TeamEnvironment.Environment.Name,
				State:       app.State,
			}, nil
		}
	}

	return nil, nil
}

// GetApplicationDetails returns detailed information about a specific application (mock).
func (c *MockClient) GetApplicationDetails(ctx context.Context, teamSlug, appName string, environments []string) (*gql.GetApplicationDetailsResponse, error) {
	return &gql.GetApplicationDetailsResponse{
		Team: gql.GetApplicationDetailsTeam{
			Applications: gql.GetApplicationDetailsTeamApplicationsApplicationConnection{
				Nodes: []gql.GetApplicationDetailsTeamApplicationsApplicationConnectionNodesApplication{},
			},
		},
	}, nil
}

// GetApplicationInstances returns instances for a specific application (mock).
func (c *MockClient) GetApplicationInstances(ctx context.Context, teamSlug, appName string, environments []string) (*gql.GetApplicationInstancesDetailedResponse, error) {
	return &gql.GetApplicationInstancesDetailedResponse{
		Team: gql.GetApplicationInstancesDetailedTeam{
			Applications: gql.GetApplicationInstancesDetailedTeamApplicationsApplicationConnection{
				Nodes: []gql.GetApplicationInstancesDetailedTeamApplicationsApplicationConnectionNodesApplication{},
			},
		},
	}, nil
}

// ListWorkloads returns workloads for a team with filtering options (mock).
func (c *MockClient) ListWorkloads(ctx context.Context, teamSlug string, filter gql.TeamWorkloadsFilter, first int) (*gql.GetTeamWorkloadsWithFilterResponse, error) {
	return &gql.GetTeamWorkloadsWithFilterResponse{
		Team: gql.GetTeamWorkloadsWithFilterTeam{
			Workloads: gql.GetTeamWorkloadsWithFilterTeamWorkloadsWorkloadConnection{
				Nodes: []gql.GetTeamWorkloadsWithFilterTeamWorkloadsWorkloadConnectionNodesWorkload{},
				PageInfo: gql.GetTeamWorkloadsWithFilterTeamWorkloadsWorkloadConnectionPageInfo{
					HasNextPage: false,
					TotalCount:  0,
				},
			},
		},
	}, nil
}

// ListJobs returns jobs for a team (mock).
func (c *MockClient) ListJobs(ctx context.Context, teamSlug string) ([]Job, error) {
	return []Job{
		{
			Name:        "batch-job",
			TeamSlug:    teamSlug,
			Environment: "prod",
			State:       gql.JobStateRunning,
		},
		{
			Name:        "cron-job",
			TeamSlug:    teamSlug,
			Environment: "prod",
			State:       gql.JobStateCompleted,
		},
	}, nil
}

// GetJob returns a specific job (mock).
func (c *MockClient) GetJob(ctx context.Context, teamSlug, name, environment string) (*Job, error) {
	jobs, _ := c.ListJobs(ctx, teamSlug)
	for _, j := range jobs {
		if j.Name == name && j.Environment == environment {
			return &j, nil
		}
	}
	return nil, nil
}

// GetJobDetails returns detailed information about a specific job (mock).
func (c *MockClient) GetJobDetails(ctx context.Context, teamSlug, jobName string, environments []string) (*gql.GetJobDetailsResponse, error) {
	return &gql.GetJobDetailsResponse{
		Team: gql.GetJobDetailsTeam{
			Jobs: gql.GetJobDetailsTeamJobsJobConnection{
				Nodes: []gql.GetJobDetailsTeamJobsJobConnectionNodesJob{},
			},
		},
	}, nil
}

// GetTeamDeployments returns recent deployments for a team (mock).
func (c *MockClient) GetTeamDeployments(ctx context.Context, slug string, first int) (*gql.GetTeamDeploymentsResponse, error) {
	baseTime := time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC)

	return &gql.GetTeamDeploymentsResponse{
		Team: gql.GetTeamDeploymentsTeam{
			Deployments: gql.GetTeamDeploymentsTeamDeploymentsDeploymentConnection{
				Nodes: []gql.GetTeamDeploymentsTeamDeploymentsDeploymentConnectionNodesDeployment{
					{
						Id:               "deploy-1",
						CreatedAt:        baseTime,
						TeamSlug:         slug,
						EnvironmentName:  "prod",
						Repository:       "nais/mock-app",
						DeployerUsername: "deploy-bot",
						CommitSha:        "abc123def456",
						TriggerUrl:       "https://github.com/nais/mock-app/actions/runs/123",
					},
				},
				PageInfo: gql.GetTeamDeploymentsTeamDeploymentsDeploymentConnectionPageInfo{
					HasNextPage: false,
					TotalCount:  1,
				},
			},
		},
	}, nil
}

// GetTeamIssues returns issues for a team with optional filtering (mock).
func (c *MockClient) GetTeamIssues(ctx context.Context, slug string, filter gql.IssueFilter, first int) (*gql.GetTeamIssuesResponse, error) {
	return &gql.GetTeamIssuesResponse{
		Team: gql.GetTeamIssuesTeam{
			Issues: gql.GetTeamIssuesTeamIssuesIssueConnection{
				Nodes: []gql.GetTeamIssuesTeamIssuesIssueConnectionNodesIssue{},
				PageInfo: gql.GetTeamIssuesTeamIssuesIssueConnectionPageInfo{
					HasNextPage: false,
					TotalCount:  0,
				},
			},
		},
	}, nil
}

// GetTeamSecrets returns secrets for a team with optional filtering (mock).
func (c *MockClient) GetTeamSecrets(ctx context.Context, slug string, filter gql.SecretFilter, first int) (*gql.GetTeamSecretsResponse, error) {
	return &gql.GetTeamSecretsResponse{
		Team: gql.GetTeamSecretsTeam{
			Secrets: gql.GetTeamSecretsTeamSecretsSecretConnection{
				Nodes: []gql.GetTeamSecretsTeamSecretsSecretConnectionNodesSecret{},
				PageInfo: gql.GetTeamSecretsTeamSecretsSecretConnectionPageInfo{
					HasNextPage: false,
					TotalCount:  0,
				},
			},
		},
	}, nil
}

// GetTeamRepositories returns repositories for a team (mock).
func (c *MockClient) GetTeamRepositories(ctx context.Context, slug string, first int) (*gql.GetTeamRepositoriesResponse, error) {
	return &gql.GetTeamRepositoriesResponse{
		Team: gql.GetTeamRepositoriesTeam{
			Repositories: gql.GetTeamRepositoriesTeamRepositoriesRepositoryConnection{
				Nodes: []gql.GetTeamRepositoriesTeamRepositoriesRepositoryConnectionNodesRepository{
					{Id: "repo-1", Name: "nais/mock-app"},
					{Id: "repo-2", Name: "nais/mock-lib"},
				},
				PageInfo: gql.GetTeamRepositoriesTeamRepositoriesRepositoryConnectionPageInfo{
					HasNextPage: false,
					TotalCount:  2,
				},
			},
		},
	}, nil
}

// GetTeamVulnerabilitySummary returns vulnerability summary for a team (mock).
func (c *MockClient) GetTeamVulnerabilitySummary(ctx context.Context, slug string, filter gql.TeamVulnerabilitySummaryFilter) (*gql.GetTeamVulnerabilitySummaryResponse, error) {
	return &gql.GetTeamVulnerabilitySummaryResponse{
		Team: gql.GetTeamVulnerabilitySummaryTeam{
			VulnerabilitySummary: gql.GetTeamVulnerabilitySummaryTeamVulnerabilitySummary{
				Critical:   2,
				High:       5,
				Medium:     12,
				Low:        8,
				Unassigned: 1,
				RiskScore:  45,
				SbomCount:  3,
				Coverage:   0.75,
			},
		},
	}, nil
}

// GetTeamCost returns cost information for a team (mock).
func (c *MockClient) GetTeamCost(ctx context.Context, slug string) (*gql.GetTeamCostResponse, error) {
	return &gql.GetTeamCostResponse{
		Team: gql.GetTeamCostTeam{
			Cost: gql.GetTeamCostTeamCost{
				MonthlySummary: gql.GetTeamCostTeamCostMonthlySummary{
					Sum: 1234.56,
					Series: []gql.GetTeamCostTeamCostMonthlySummarySeriesTeamCostMonthlySample{
						{Date: time.Date(2024, 1, 31, 0, 0, 0, 0, time.UTC), Cost: 450.00},
						{Date: time.Date(2023, 12, 31, 0, 0, 0, 0, time.UTC), Cost: 425.00},
						{Date: time.Date(2023, 11, 30, 0, 0, 0, 0, time.UTC), Cost: 359.56},
					},
				},
			},
		},
	}, nil
}

// Search performs a search across entities in the Nais API (mock).
func (c *MockClient) Search(ctx context.Context, filter gql.SearchFilter, first int) (*gql.SearchResponse, error) {
	return &gql.SearchResponse{
		Search: gql.SearchSearchSearchNodeConnection{
			Nodes: []gql.SearchSearchSearchNodeConnectionNodesSearchNode{},
			PageInfo: gql.SearchSearchSearchNodeConnectionPageInfo{
				HasNextPage: false,
				TotalCount:  0,
			},
		},
	}, nil
}

// ListEnvironments returns all environments (mock).
func (c *MockClient) ListEnvironments(ctx context.Context) (*gql.EnvironmentsResponse, error) {
	return &gql.EnvironmentsResponse{
		Environments: gql.EnvironmentsEnvironmentsEnvironmentConnection{
			Nodes: []gql.EnvironmentsEnvironmentsEnvironmentConnectionNodesEnvironment{
				{Name: "dev"},
				{Name: "staging"},
				{Name: "prod"},
			},
		},
	}, nil
}

// GetSchema returns the GraphQL schema (mock).
func (c *MockClient) GetSchema(ctx context.Context) (string, error) {
	return `# Mock GraphQL Schema
type Query {
  me: AuthenticatedUser
  teams(first: Int, filter: TeamFilter): TeamConnection!
  team(slug: String!): Team
  environments: EnvironmentConnection!
  search(filter: SearchFilter!, first: Int): SearchNodeConnection!
}

type AuthenticatedUser {
  email: String!
  teams: TeamMemberConnection!
  isAdmin: Boolean!
}

type Team {
  slug: String!
  purpose: String
  slackChannel: String
  members: TeamMemberConnection!
  applications(first: Int, filter: TeamApplicationsFilter): ApplicationConnection!
  workloads(first: Int, filter: TeamWorkloadsFilter): WorkloadConnection!
  jobs(first: Int, filter: TeamJobsFilter): JobConnection!
  deployments(first: Int): DeploymentConnection!
  issues(first: Int, filter: IssueFilter): IssueConnection!
  secrets(first: Int, filter: SecretFilter): SecretConnection!
  repositories(first: Int): RepositoryConnection!
  vulnerabilitySummary(filter: TeamVulnerabilitySummaryFilter): TeamVulnerabilitySummary!
  cost: TeamCost!
  environments: [TeamEnvironment!]!
  inventoryCounts: TeamInventoryCounts!
}

type Application {
  id: ID!
  name: String!
  state: ApplicationState!
  teamEnvironment: TeamEnvironment!
  image: ContainerImage!
  instances: ApplicationInstanceConnection!
  deployments(first: Int): DeploymentConnection!
  issues(first: Int, filter: IssueFilter): IssueConnection!
  ingresses: [Ingress!]!
  resources: ApplicationResources!
  networkPolicy: NetworkPolicy!
  authIntegrations: [ApplicationAuthIntegrations!]!
}

enum ApplicationState {
  RUNNING
  NOT_RUNNING
  UNKNOWN
}

enum ApplicationInstanceState {
  RUNNING
  FAILING
  UNKNOWN
}

type Job {
  id: ID!
  name: String!
  state: JobState!
  schedule: JobSchedule
  teamEnvironment: TeamEnvironment!
  image: ContainerImage!
  runs(first: Int): JobRunConnection!
  deployments(first: Int): DeploymentConnection!
  issues(first: Int, filter: IssueFilter): IssueConnection!
}

enum JobState {
  RUNNING
  COMPLETED
  FAILED
  UNKNOWN
}

type Deployment {
  id: ID!
  createdAt: Time!
  teamSlug: String!
  environmentName: String!
  repository: String
  deployerUsername: String
  commitSha: String
  triggerUrl: String
  resources: DeploymentResourceConnection!
  statuses: DeploymentStatusConnection!
}

type TeamVulnerabilitySummary {
  critical: Int!
  high: Int!
  medium: Int!
  low: Int!
  unassigned: Int!
  riskScore: Int!
  sbomCount: Int!
  coverage: Float!
}

type TeamCost {
  monthlySummary: TeamCostMonthlySummary!
}

type TeamCostMonthlySummary {
  sum: Float!
  series: [TeamCostMonthlySample!]!
}
`, nil
}
