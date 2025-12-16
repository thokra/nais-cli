//go:build mock

// Package client provides the GraphQL client interface for MCP operations.
package client

import (
	"context"
	"slices"
	"time"

	gql "github.com/nais/cli/internal/naisapi/gql"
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
		Name:  "Mock User",
		Email: "mock-user@example.com",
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
func (c *MockClient) ListTeamsWithFilter(ctx context.Context, filter *gql.TeamFilter, first int, orderBy *gql.TeamOrder) (*gql.GetTeamsWithFilterResponse, error) {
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

// GetTeamMembersPaginated returns the members of a team with pagination support (mock).
func (c *MockClient) GetTeamMembersPaginated(ctx context.Context, slug string, first int, after string) (*gql.GetTeamMembersPaginatedResponse, error) {
	allMembers := []gql.GetTeamMembersPaginatedTeamMembersTeamMemberConnectionNodesTeamMember{
		{
			Role: gql.TeamMemberRoleOwner,
			User: gql.GetTeamMembersPaginatedTeamMembersTeamMemberConnectionNodesTeamMemberUser{
				Name:  "Alice Owner",
				Email: "alice@example.com",
			},
		},
		{
			Role: gql.TeamMemberRoleMember,
			User: gql.GetTeamMembersPaginatedTeamMembersTeamMemberConnectionNodesTeamMemberUser{
				Name:  "Bob Member",
				Email: "bob@example.com",
			},
		},
		{
			Role: gql.TeamMemberRoleMember,
			User: gql.GetTeamMembersPaginatedTeamMembersTeamMemberConnectionNodesTeamMemberUser{
				Name:  "Charlie Dev",
				Email: "charlie@example.com",
			},
		},
		{
			Role: gql.TeamMemberRoleMember,
			User: gql.GetTeamMembersPaginatedTeamMembersTeamMemberConnectionNodesTeamMemberUser{
				Name:  "Diana Ops",
				Email: "diana@example.com",
			},
		},
	}

	// Determine starting index based on cursor
	startIdx := 0
	if after != "" {
		for i, m := range allMembers {
			if m.User.Email == after {
				startIdx = i + 1
				break
			}
		}
	}

	// Get the page of members
	endIdx := startIdx + first
	if endIdx > len(allMembers) {
		endIdx = len(allMembers)
	}

	members := allMembers[startIdx:endIdx]
	hasNextPage := endIdx < len(allMembers)

	var endCursor string
	if len(members) > 0 {
		endCursor = members[len(members)-1].User.Email
	}

	return &gql.GetTeamMembersPaginatedResponse{
		Team: gql.GetTeamMembersPaginatedTeam{
			Members: gql.GetTeamMembersPaginatedTeamMembersTeamMemberConnection{
				Nodes: members,
				PageInfo: gql.GetTeamMembersPaginatedTeamMembersTeamMemberConnectionPageInfo{
					HasNextPage: hasNextPage,
					EndCursor:   endCursor,
					TotalCount:  len(allMembers),
				},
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
func (c *MockClient) ListApplications(ctx context.Context, teamSlug string, orderBy *gql.ApplicationOrder, filter *gql.TeamApplicationsFilter) (*gql.GetTeamApplicationsResponse, error) {
	apps := c.getMockApplications(teamSlug)

	// Apply filter if specified
	if filter != nil && filter.Name != "" {
		filtered := make([]gql.GetTeamApplicationsTeamApplicationsApplicationConnectionNodesApplication, 0)
		for _, app := range apps {
			if app.Name == filter.Name {
				filtered = append(filtered, app)
			}
		}
		apps = filtered
	}

	if filter != nil && len(filter.Environments) > 0 {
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

// ListApplicationsPaginated returns a paginated list of applications with minimal data (mock).
func (c *MockClient) ListApplicationsPaginated(ctx context.Context, teamSlug string, first int, after string, orderField string, orderDir string, envFilter string) (*gql.ListApplicationsPaginatedResponse, error) {
	apps := c.getMockApplications(teamSlug)

	var nodes []gql.ListApplicationsPaginatedTeamApplicationsApplicationConnectionNodesApplication
	for _, app := range apps {
		if envFilter != "" && app.TeamEnvironment.Environment.Name != envFilter {
			continue
		}
		nodes = append(nodes, gql.ListApplicationsPaginatedTeamApplicationsApplicationConnectionNodesApplication{
			Name:  app.Name,
			State: app.State,
			TeamEnvironment: gql.ListApplicationsPaginatedTeamApplicationsApplicationConnectionNodesApplicationTeamEnvironment{
				Environment: gql.ListApplicationsPaginatedTeamApplicationsApplicationConnectionNodesApplicationTeamEnvironmentEnvironment{
					Name: app.TeamEnvironment.Environment.Name,
				},
			},
		})
	}

	// Simple pagination - just return all for mock
	return &gql.ListApplicationsPaginatedResponse{
		Team: gql.ListApplicationsPaginatedTeam{
			Applications: gql.ListApplicationsPaginatedTeamApplicationsApplicationConnection{
				Nodes: nodes,
				PageInfo: gql.ListApplicationsPaginatedTeamApplicationsApplicationConnectionPageInfo{
					HasNextPage: false,
					EndCursor:   "",
					TotalCount:  len(nodes),
				},
			},
		},
	}, nil
}

// GetApplication returns a specific application (mock).
func (c *MockClient) GetApplication(ctx context.Context, teamSlug, name, environment string) (*Application, error) {
	apps := c.getMockApplications(teamSlug)

	for _, app := range apps {
		if app.Name == name && app.TeamEnvironment.Environment.Name == environment {
			baseTime := time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC)
			return &Application{
				Name:        app.Name,
				TeamSlug:    teamSlug,
				Environment: app.TeamEnvironment.Environment.Name,
				State:       app.State,
				Image:       "europe-north1-docker.pkg.dev/nais-io/nais/images/" + app.Name,
				ImageTag:    "2024-01-15-abc123",
				Ingresses:   []string{"https://" + app.Name + ".nav.no"},
				Instances: []ApplicationInstance{
					{
						Name:     app.Name + "-abc123-xyz",
						Status:   gql.ApplicationInstanceStateRunning,
						Restarts: 0,
						Created:  baseTime.Add(-24 * time.Hour),
						Message:  "",
					},
					{
						Name:     app.Name + "-abc123-abc",
						Status:   gql.ApplicationInstanceStateRunning,
						Restarts: 0,
						Created:  baseTime.Add(-24 * time.Hour),
						Message:  "",
					},
				},
				Resources: &ApplicationResources{
					RequestsCPU:    0.2,
					RequestsMemory: 268435456,
					LimitsCPU:      1.0,
					LimitsMemory:   536870912,
					MinInstances:   2,
					MaxInstances:   4,
				},
				Vulnerabilities: &VulnerabilitySummary{
					Total:      5,
					Critical:   0,
					High:       2,
					Medium:     2,
					Low:        1,
					Unassigned: 0,
					RiskScore:  40,
				},
				Deployments: []Deployment{
					{
						ID:         "deploy-app-1",
						CreatedAt:  baseTime,
						Repository: "nais/" + app.Name,
						Deployer:   "deploy-bot",
						CommitSha:  "abc123def456",
						Status:     "SUCCESS",
					},
				},
			}, nil
		}
	}

	return nil, nil
}

// GetApplicationDetails returns detailed information about a specific application (mock).
func (c *MockClient) GetApplicationDetails(ctx context.Context, teamSlug, appName string, environments []string) (*gql.GetApplicationDetailsResponse, error) {
	// Simple check - we only have "healthy-app" in our mock
	if appName != "healthy-app" {
		return &gql.GetApplicationDetailsResponse{
			Team: gql.GetApplicationDetailsTeam{
				Applications: gql.GetApplicationDetailsTeamApplicationsApplicationConnection{
					Nodes: []gql.GetApplicationDetailsTeamApplicationsApplicationConnectionNodesApplication{},
				},
			},
		}, nil
	}

	env := "prod"
	if len(environments) > 0 {
		env = environments[0]
	}

	baseTime := time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC)

	return &gql.GetApplicationDetailsResponse{
		Team: gql.GetApplicationDetailsTeam{
			Applications: gql.GetApplicationDetailsTeamApplicationsApplicationConnection{
				Nodes: []gql.GetApplicationDetailsTeamApplicationsApplicationConnectionNodesApplication{
					{
						Id:    "app-" + appName,
						Name:  appName,
						State: gql.ApplicationStateRunning,
						TeamEnvironment: gql.GetApplicationDetailsTeamApplicationsApplicationConnectionNodesApplicationTeamEnvironment{
							Environment: gql.GetApplicationDetailsTeamApplicationsApplicationConnectionNodesApplicationTeamEnvironmentEnvironment{
								Name: env,
							},
						},
						Image: gql.GetApplicationDetailsTeamApplicationsApplicationConnectionNodesApplicationImageContainerImage{
							Name: "europe-north1-docker.pkg.dev/nais-io/nais/images/" + appName,
							Tag:  "2024-01-15-abc123",
							VulnerabilitySummary: gql.GetApplicationDetailsTeamApplicationsApplicationConnectionNodesApplicationImageContainerImageVulnerabilitySummary{
								Total:      5,
								Critical:   0,
								High:       2,
								Medium:     2,
								Low:        1,
								Unassigned: 0,
								RiskScore:  40,
							},
						},
						Resources: gql.GetApplicationDetailsTeamApplicationsApplicationConnectionNodesApplicationResources{
							Requests: gql.GetApplicationDetailsTeamApplicationsApplicationConnectionNodesApplicationResourcesRequestsWorkloadResourceQuantity{
								Cpu:    0.2,
								Memory: 268435456,
							},
							Limits: gql.GetApplicationDetailsTeamApplicationsApplicationConnectionNodesApplicationResourcesLimitsWorkloadResourceQuantity{
								Cpu:    1.0,
								Memory: 536870912,
							},
							Scaling: gql.GetApplicationDetailsTeamApplicationsApplicationConnectionNodesApplicationResourcesScalingApplicationScaling{
								MinInstances: 2,
								MaxInstances: 4,
							},
						},
						Ingresses: []gql.GetApplicationDetailsTeamApplicationsApplicationConnectionNodesApplicationIngressesIngress{
							{
								Url: "https://" + appName + ".nav.no",
							},
						},
						Instances: gql.GetApplicationDetailsTeamApplicationsApplicationConnectionNodesApplicationInstancesApplicationInstanceConnection{
							Nodes: []gql.GetApplicationDetailsTeamApplicationsApplicationConnectionNodesApplicationInstancesApplicationInstanceConnectionNodesApplicationInstance{
								{
									Id:       "instance-1",
									Name:     appName + "-abc123-xyz",
									Created:  baseTime.Add(-24 * time.Hour),
									Restarts: 0,
									Status: gql.GetApplicationDetailsTeamApplicationsApplicationConnectionNodesApplicationInstancesApplicationInstanceConnectionNodesApplicationInstanceStatus{
										State:   gql.ApplicationInstanceStateRunning,
										Message: "",
									},
								},
								{
									Id:       "instance-2",
									Name:     appName + "-abc123-abc",
									Created:  baseTime.Add(-24 * time.Hour),
									Restarts: 0,
									Status: gql.GetApplicationDetailsTeamApplicationsApplicationConnectionNodesApplicationInstancesApplicationInstanceConnectionNodesApplicationInstanceStatus{
										State:   gql.ApplicationInstanceStateRunning,
										Message: "",
									},
								},
							},
						},
						Issues: gql.GetApplicationDetailsTeamApplicationsApplicationConnectionNodesApplicationIssuesIssueConnection{
							Nodes: []gql.GetApplicationDetailsTeamApplicationsApplicationConnectionNodesApplicationIssuesIssueConnectionNodesIssue{},
						},
						Deployments: gql.GetApplicationDetailsTeamApplicationsApplicationConnectionNodesApplicationDeploymentsDeploymentConnection{
							Nodes: []gql.GetApplicationDetailsTeamApplicationsApplicationConnectionNodesApplicationDeploymentsDeploymentConnectionNodesDeployment{
								{
									Id:               "deploy-app-1",
									CreatedAt:        baseTime,
									Repository:       "nais/" + appName,
									DeployerUsername: "deploy-bot",
									CommitSha:        "abc123def456",
									Statuses: gql.GetApplicationDetailsTeamApplicationsApplicationConnectionNodesApplicationDeploymentsDeploymentConnectionNodesDeploymentStatusesDeploymentStatusConnection{
										Nodes: []gql.GetApplicationDetailsTeamApplicationsApplicationConnectionNodesApplicationDeploymentsDeploymentConnectionNodesDeploymentStatusesDeploymentStatusConnectionNodesDeploymentStatus{
											{
												State:     gql.DeploymentStatusStateSuccess,
												Message:   "Deployment successful",
												CreatedAt: baseTime.Add(30 * time.Second),
											},
										},
									},
								},
							},
						},
					},
				},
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
func (c *MockClient) ListWorkloads(ctx context.Context, teamSlug string, filter *gql.TeamWorkloadsFilter, first int) (*gql.GetTeamWorkloadsWithFilterResponse, error) {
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

// ListJobsPaginated returns a paginated list of jobs with minimal data (mock).
func (c *MockClient) ListJobsPaginated(ctx context.Context, teamSlug string, first int, after string, orderField string, orderDir string, envFilter string) (*gql.ListJobsPaginatedResponse, error) {
	jobs, _ := c.ListJobs(ctx, teamSlug)

	var nodes []gql.ListJobsPaginatedTeamJobsJobConnectionNodesJob
	for _, job := range jobs {
		if envFilter != "" && job.Environment != envFilter {
			continue
		}
		nodes = append(nodes, gql.ListJobsPaginatedTeamJobsJobConnectionNodesJob{
			Name:  job.Name,
			State: job.State,
			TeamEnvironment: gql.ListJobsPaginatedTeamJobsJobConnectionNodesJobTeamEnvironment{
				Environment: gql.ListJobsPaginatedTeamJobsJobConnectionNodesJobTeamEnvironmentEnvironment{
					Name: job.Environment,
				},
			},
		})
	}

	return &gql.ListJobsPaginatedResponse{
		Team: gql.ListJobsPaginatedTeam{
			Jobs: gql.ListJobsPaginatedTeamJobsJobConnection{
				Nodes: nodes,
				PageInfo: gql.ListJobsPaginatedTeamJobsJobConnectionPageInfo{
					HasNextPage: false,
					EndCursor:   "",
					TotalCount:  len(nodes),
				},
			},
		},
	}, nil
}

// ListDeploymentsPaginated returns a paginated list of deployments with minimal data (mock).
func (c *MockClient) ListDeploymentsPaginated(ctx context.Context, teamSlug string, first int, after string) (*gql.ListDeploymentsPaginatedResponse, error) {
	baseTime := time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC)

	nodes := []gql.ListDeploymentsPaginatedTeamDeploymentsDeploymentConnectionNodesDeployment{
		{
			Id:               "deploy-1",
			CreatedAt:        baseTime,
			EnvironmentName:  "prod",
			Repository:       "nais/mock-app",
			DeployerUsername: "deploy-bot",
			CommitSha:        "abc123def456",
		},
		{
			Id:               "deploy-2",
			CreatedAt:        baseTime.Add(-24 * time.Hour),
			EnvironmentName:  "dev",
			Repository:       "nais/mock-app",
			DeployerUsername: "developer",
			CommitSha:        "def789abc012",
		},
	}

	return &gql.ListDeploymentsPaginatedResponse{
		Team: gql.ListDeploymentsPaginatedTeam{
			Deployments: gql.ListDeploymentsPaginatedTeamDeploymentsDeploymentConnection{
				Nodes: nodes,
				PageInfo: gql.ListDeploymentsPaginatedTeamDeploymentsDeploymentConnectionPageInfo{
					HasNextPage: false,
					EndCursor:   "",
					TotalCount:  len(nodes),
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
	// Check if the job exists in our mock data
	jobs, _ := c.ListJobs(ctx, teamSlug)
	var foundJob *Job
	for _, j := range jobs {
		if j.Name == jobName {
			if len(environments) == 0 || slices.Contains(environments, j.Environment) {
				foundJob = &j
				break
			}
		}
	}

	if foundJob == nil {
		return &gql.GetJobDetailsResponse{
			Team: gql.GetJobDetailsTeam{
				Jobs: gql.GetJobDetailsTeamJobsJobConnection{
					Nodes: []gql.GetJobDetailsTeamJobsJobConnectionNodesJob{},
				},
			},
		}, nil
	}

	baseTime := time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC)

	// Build schedule based on job name
	var schedule gql.GetJobDetailsTeamJobsJobConnectionNodesJobSchedule
	if jobName == "cron-job" {
		schedule = gql.GetJobDetailsTeamJobsJobConnectionNodesJobSchedule{
			Expression: "0 */6 * * *",
			TimeZone:   "Europe/Oslo",
		}
	}

	return &gql.GetJobDetailsResponse{
		Team: gql.GetJobDetailsTeam{
			Jobs: gql.GetJobDetailsTeamJobsJobConnection{
				Nodes: []gql.GetJobDetailsTeamJobsJobConnectionNodesJob{
					{
						Id:       "job-" + jobName,
						Name:     jobName,
						State:    foundJob.State,
						Schedule: schedule,
						TeamEnvironment: gql.GetJobDetailsTeamJobsJobConnectionNodesJobTeamEnvironment{
							Environment: gql.GetJobDetailsTeamJobsJobConnectionNodesJobTeamEnvironmentEnvironment{
								Name: foundJob.Environment,
							},
						},
						Image: gql.GetJobDetailsTeamJobsJobConnectionNodesJobImageContainerImage{
							Name: "europe-north1-docker.pkg.dev/nais-io/nais/images/" + jobName,
							Tag:  "2024-01-15-abc123",
							VulnerabilitySummary: gql.GetJobDetailsTeamJobsJobConnectionNodesJobImageContainerImageVulnerabilitySummary{
								Total:      3,
								Critical:   0,
								High:       1,
								Medium:     2,
								Low:        0,
								Unassigned: 0,
								RiskScore:  25,
							},
						},
						Resources: gql.GetJobDetailsTeamJobsJobConnectionNodesJobResources{
							Requests: gql.GetJobDetailsTeamJobsJobConnectionNodesJobResourcesRequestsWorkloadResourceQuantity{
								Cpu:    0.1,
								Memory: 268435456,
							},
							Limits: gql.GetJobDetailsTeamJobsJobConnectionNodesJobResourcesLimitsWorkloadResourceQuantity{
								Cpu:    0.5,
								Memory: 536870912,
							},
						},
						Runs: gql.GetJobDetailsTeamJobsJobConnectionNodesJobRunsJobRunConnection{
							Nodes: []gql.GetJobDetailsTeamJobsJobConnectionNodesJobRunsJobRunConnectionNodesJobRun{
								{
									Id:             "run-1",
									Name:           jobName + "-abc123",
									StartTime:      baseTime,
									CompletionTime: baseTime.Add(5 * time.Minute),
									Duration:       300,
									Status: gql.GetJobDetailsTeamJobsJobConnectionNodesJobRunsJobRunConnectionNodesJobRunStatus{
										State:   gql.JobRunStateSucceeded,
										Message: "",
									},
								},
								{
									Id:             "run-2",
									Name:           jobName + "-def456",
									StartTime:      baseTime.Add(-6 * time.Hour),
									CompletionTime: baseTime.Add(-6*time.Hour + 3*time.Minute),
									Duration:       180,
									Status: gql.GetJobDetailsTeamJobsJobConnectionNodesJobRunsJobRunConnectionNodesJobRunStatus{
										State:   gql.JobRunStateSucceeded,
										Message: "",
									},
								},
							},
						},
						Issues: gql.GetJobDetailsTeamJobsJobConnectionNodesJobIssuesIssueConnection{
							Nodes: []gql.GetJobDetailsTeamJobsJobConnectionNodesJobIssuesIssueConnectionNodesIssue{},
						},
						Deployments: gql.GetJobDetailsTeamJobsJobConnectionNodesJobDeploymentsDeploymentConnection{
							Nodes: []gql.GetJobDetailsTeamJobsJobConnectionNodesJobDeploymentsDeploymentConnectionNodesDeployment{
								{
									Id:               "deploy-job-1",
									CreatedAt:        baseTime,
									Repository:       "nais/" + jobName,
									DeployerUsername: "deploy-bot",
									CommitSha:        "abc123def456",
									Statuses: gql.GetJobDetailsTeamJobsJobConnectionNodesJobDeploymentsDeploymentConnectionNodesDeploymentStatusesDeploymentStatusConnection{
										Nodes: []gql.GetJobDetailsTeamJobsJobConnectionNodesJobDeploymentsDeploymentConnectionNodesDeploymentStatusesDeploymentStatusConnectionNodesDeploymentStatus{
											{
												State:     gql.DeploymentStatusStateSuccess,
												Message:   "Deployment successful",
												CreatedAt: baseTime.Add(30 * time.Second),
											},
										},
									},
								},
							},
						},
					},
				},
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
func (c *MockClient) GetTeamIssues(ctx context.Context, slug string, filter *gql.IssueFilter, first int) (*gql.GetTeamIssuesResponse, error) {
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
func (c *MockClient) GetTeamVulnerabilitySummary(ctx context.Context, slug string, filter *gql.TeamVulnerabilitySummaryFilter) (*gql.GetTeamVulnerabilitySummaryResponse, error) {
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

// GetTeamWorkloadCosts returns cost information for all workloads in a team, grouped by environment (mock).
func (c *MockClient) GetTeamWorkloadCosts(ctx context.Context, teamSlug string, from, to time.Time) (*gql.GetTeamWorkloadCostsResponse, error) {
	baseDate := time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC)

	return &gql.GetTeamWorkloadCostsResponse{
		Team: gql.GetTeamWorkloadCostsTeam{
			Environments: []gql.GetTeamWorkloadCostsTeamEnvironmentsTeamEnvironment{
				{
					Environment: gql.GetTeamWorkloadCostsTeamEnvironmentsTeamEnvironmentEnvironment{
						Name: "prod",
					},
					Cost: gql.GetTeamWorkloadCostsTeamEnvironmentsTeamEnvironmentCost{
						Daily: gql.GetTeamWorkloadCostsTeamEnvironmentsTeamEnvironmentCostDailyTeamEnvironmentCostPeriod{
							Sum: 650.75,
							Series: []gql.GetTeamWorkloadCostsTeamEnvironmentsTeamEnvironmentCostDailyTeamEnvironmentCostPeriodSeriesWorkloadCostSeries{
								{
									Date: baseDate,
									Sum:  21.69,
									Workloads: []gql.GetTeamWorkloadCostsTeamEnvironmentsTeamEnvironmentCostDailyTeamEnvironmentCostPeriodSeriesWorkloadCostSeriesWorkloadsWorkloadCostSample{
										{
											Cost: 15.00,
											Workload: &gql.GetTeamWorkloadCostsTeamEnvironmentsTeamEnvironmentCostDailyTeamEnvironmentCostPeriodSeriesWorkloadCostSeriesWorkloadsWorkloadCostSampleWorkloadApplication{
												Name:     "healthy-app",
												Typename: "Application",
											},
										},
										{
											Cost: 4.19,
											Workload: &gql.GetTeamWorkloadCostsTeamEnvironmentsTeamEnvironmentCostDailyTeamEnvironmentCostPeriodSeriesWorkloadCostSeriesWorkloadsWorkloadCostSampleWorkloadJob{
												Name:     "batch-job",
												Typename: "Job",
											},
										},
										{
											Cost: 2.50,
											Workload: &gql.GetTeamWorkloadCostsTeamEnvironmentsTeamEnvironmentCostDailyTeamEnvironmentCostPeriodSeriesWorkloadCostSeriesWorkloadsWorkloadCostSampleWorkloadJob{
												Name:     "cron-job",
												Typename: "Job",
											},
										},
									},
								},
								{
									Date: baseDate.Add(-24 * time.Hour),
									Sum:  20.50,
									Workloads: []gql.GetTeamWorkloadCostsTeamEnvironmentsTeamEnvironmentCostDailyTeamEnvironmentCostPeriodSeriesWorkloadCostSeriesWorkloadsWorkloadCostSample{
										{
											Cost: 14.50,
											Workload: &gql.GetTeamWorkloadCostsTeamEnvironmentsTeamEnvironmentCostDailyTeamEnvironmentCostPeriodSeriesWorkloadCostSeriesWorkloadsWorkloadCostSampleWorkloadApplication{
												Name:     "healthy-app",
												Typename: "Application",
											},
										},
										{
											Cost: 4.00,
											Workload: &gql.GetTeamWorkloadCostsTeamEnvironmentsTeamEnvironmentCostDailyTeamEnvironmentCostPeriodSeriesWorkloadCostSeriesWorkloadsWorkloadCostSampleWorkloadJob{
												Name:     "batch-job",
												Typename: "Job",
											},
										},
										{
											Cost: 2.00,
											Workload: &gql.GetTeamWorkloadCostsTeamEnvironmentsTeamEnvironmentCostDailyTeamEnvironmentCostPeriodSeriesWorkloadCostSeriesWorkloadsWorkloadCostSampleWorkloadJob{
												Name:     "cron-job",
												Typename: "Job",
											},
										},
									},
								},
							},
						},
					},
				},
				{
					Environment: gql.GetTeamWorkloadCostsTeamEnvironmentsTeamEnvironmentEnvironment{
						Name: "dev",
					},
					Cost: gql.GetTeamWorkloadCostsTeamEnvironmentsTeamEnvironmentCost{
						Daily: gql.GetTeamWorkloadCostsTeamEnvironmentsTeamEnvironmentCostDailyTeamEnvironmentCostPeriod{
							Sum: 50.00,
							Series: []gql.GetTeamWorkloadCostsTeamEnvironmentsTeamEnvironmentCostDailyTeamEnvironmentCostPeriodSeriesWorkloadCostSeries{
								{
									Date: baseDate,
									Sum:  1.67,
									Workloads: []gql.GetTeamWorkloadCostsTeamEnvironmentsTeamEnvironmentCostDailyTeamEnvironmentCostPeriodSeriesWorkloadCostSeriesWorkloadsWorkloadCostSample{
										{
											Cost: 1.67,
											Workload: &gql.GetTeamWorkloadCostsTeamEnvironmentsTeamEnvironmentCostDailyTeamEnvironmentCostPeriodSeriesWorkloadCostSeriesWorkloadsWorkloadCostSampleWorkloadApplication{
												Name:     "healthy-app",
												Typename: "Application",
											},
										},
									},
								},
							},
						},
					},
				},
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
	// Return mock results based on query
	var nodes []gql.SearchSearchSearchNodeConnectionNodesSearchNode

	query := filter.Query
	if query == "" {
		return &gql.SearchResponse{
			Search: gql.SearchSearchSearchNodeConnection{
				Nodes:    nodes,
				PageInfo: gql.SearchSearchSearchNodeConnectionPageInfo{TotalCount: 0},
			},
		}, nil
	}

	// Add matching mock data
	nodes = append(nodes, &gql.SearchSearchSearchNodeConnectionNodesApplication{
		Typename:         "Application",
		Id:               "app-healthy-app",
		Name:             "healthy-app",
		ApplicationState: gql.ApplicationStateRunning,
		Team:             gql.SearchSearchSearchNodeConnectionNodesApplicationTeam{Slug: "team-alpha"},
		TeamEnvironment: gql.SearchSearchSearchNodeConnectionNodesApplicationTeamEnvironment{
			Environment: gql.SearchSearchSearchNodeConnectionNodesApplicationTeamEnvironmentEnvironment{Name: "prod"},
		},
	})

	nodes = append(nodes, &gql.SearchSearchSearchNodeConnectionNodesJob{
		Typename: "Job",
		Id:       "job-batch-job",
		Name:     "batch-job",
		JobState: gql.JobStateRunning,
		Team:     gql.SearchSearchSearchNodeConnectionNodesJobTeam{Slug: "team-alpha"},
		TeamEnvironment: gql.SearchSearchSearchNodeConnectionNodesJobTeamEnvironment{
			Environment: gql.SearchSearchSearchNodeConnectionNodesJobTeamEnvironmentEnvironment{Name: "prod"},
		},
	})

	nodes = append(nodes, &gql.SearchSearchSearchNodeConnectionNodesTeam{
		Typename: "Team",
		Slug:     "team-alpha",
	})

	return &gql.SearchResponse{
		Search: gql.SearchSearchSearchNodeConnection{
			Nodes: nodes,
			PageInfo: gql.SearchSearchSearchNodeConnectionPageInfo{
				HasNextPage: false,
				TotalCount:  len(nodes),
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

// GetConsoleURL returns a mock console URL.
func (c *MockClient) GetConsoleURL(ctx context.Context) (string, error) {
	return "https://console.nav.cloud.nais.io", nil
}

// GetAppVulnerabilities returns mock vulnerability details for an application.
func (c *MockClient) GetAppVulnerabilities(ctx context.Context, teamSlug, appName, environment string, first int, severity *gql.ImageVulnerabilitySeverity) (*gql.GetAppVulnerabilitiesResponse, error) {
	return &gql.GetAppVulnerabilitiesResponse{
		Team: gql.GetAppVulnerabilitiesTeam{
			Applications: gql.GetAppVulnerabilitiesTeamApplicationsApplicationConnection{
				Nodes: []gql.GetAppVulnerabilitiesTeamApplicationsApplicationConnectionNodesApplication{
					{
						Name: appName,
						TeamEnvironment: gql.GetAppVulnerabilitiesTeamApplicationsApplicationConnectionNodesApplicationTeamEnvironment{
							Environment: gql.GetAppVulnerabilitiesTeamApplicationsApplicationConnectionNodesApplicationTeamEnvironmentEnvironment{
								Name: environment,
							},
						},
						Image: gql.GetAppVulnerabilitiesTeamApplicationsApplicationConnectionNodesApplicationImageContainerImage{
							Name: "europe-north1-docker.pkg.dev/nais-io/nais/images/" + appName,
							Tag:  "2024-01-15-abc123",
							Vulnerabilities: gql.GetAppVulnerabilitiesTeamApplicationsApplicationConnectionNodesApplicationImageContainerImageVulnerabilitiesImageVulnerabilityConnection{
								Nodes: []gql.GetAppVulnerabilitiesTeamApplicationsApplicationConnectionNodesApplicationImageContainerImageVulnerabilitiesImageVulnerabilityConnectionNodesImageVulnerability{
									{
										Id:                       "vuln-1",
										Identifier:               "CVE-2024-1234",
										Severity:                 gql.ImageVulnerabilitySeverityHigh,
										Description:              "A critical vulnerability in the OpenSSL library allowing remote code execution.",
										Package:                  "openssl",
										VulnerabilityDetailsLink: "https://nvd.nist.gov/vuln/detail/CVE-2024-1234",
									},
									{
										Id:                       "vuln-2",
										Identifier:               "CVE-2024-5678",
										Severity:                 gql.ImageVulnerabilitySeverityHigh,
										Description:              "Buffer overflow in zlib compression library.",
										Package:                  "zlib",
										VulnerabilityDetailsLink: "https://nvd.nist.gov/vuln/detail/CVE-2024-5678",
									},
									{
										Id:                       "vuln-3",
										Identifier:               "CVE-2024-9012",
										Severity:                 gql.ImageVulnerabilitySeverityMedium,
										Description:              "Information disclosure vulnerability in curl.",
										Package:                  "curl",
										VulnerabilityDetailsLink: "https://nvd.nist.gov/vuln/detail/CVE-2024-9012",
									},
									{
										Id:                       "vuln-4",
										Identifier:               "CVE-2024-3456",
										Severity:                 gql.ImageVulnerabilitySeverityMedium,
										Description:              "Denial of service in libxml2 XML parser.",
										Package:                  "libxml2",
										VulnerabilityDetailsLink: "https://nvd.nist.gov/vuln/detail/CVE-2024-3456",
									},
									{
										Id:                       "vuln-5",
										Identifier:               "CVE-2024-7890",
										Severity:                 gql.ImageVulnerabilitySeverityLow,
										Description:              "Minor information leak in libc.",
										Package:                  "glibc",
										VulnerabilityDetailsLink: "https://nvd.nist.gov/vuln/detail/CVE-2024-7890",
									},
								},
								PageInfo: gql.GetAppVulnerabilitiesTeamApplicationsApplicationConnectionNodesApplicationImageContainerImageVulnerabilitiesImageVulnerabilityConnectionPageInfo{
									HasNextPage: false,
									EndCursor:   "",
									TotalCount:  5,
								},
							},
						},
					},
				},
			},
		},
	}, nil
}

// GetJobVulnerabilities returns mock vulnerability details for a job.
func (c *MockClient) GetJobVulnerabilities(ctx context.Context, teamSlug, jobName, environment string, first int, severity *gql.ImageVulnerabilitySeverity) (*gql.GetJobVulnerabilitiesResponse, error) {
	return &gql.GetJobVulnerabilitiesResponse{
		Team: gql.GetJobVulnerabilitiesTeam{
			Jobs: gql.GetJobVulnerabilitiesTeamJobsJobConnection{
				Nodes: []gql.GetJobVulnerabilitiesTeamJobsJobConnectionNodesJob{
					{
						Name: jobName,
						TeamEnvironment: gql.GetJobVulnerabilitiesTeamJobsJobConnectionNodesJobTeamEnvironment{
							Environment: gql.GetJobVulnerabilitiesTeamJobsJobConnectionNodesJobTeamEnvironmentEnvironment{
								Name: environment,
							},
						},
						Image: gql.GetJobVulnerabilitiesTeamJobsJobConnectionNodesJobImageContainerImage{
							Name: "europe-north1-docker.pkg.dev/nais-io/nais/images/" + jobName,
							Tag:  "2024-01-15-abc123",
							Vulnerabilities: gql.GetJobVulnerabilitiesTeamJobsJobConnectionNodesJobImageContainerImageVulnerabilitiesImageVulnerabilityConnection{
								Nodes: []gql.GetJobVulnerabilitiesTeamJobsJobConnectionNodesJobImageContainerImageVulnerabilitiesImageVulnerabilityConnectionNodesImageVulnerability{
									{
										Id:                       "vuln-j1",
										Identifier:               "CVE-2024-1111",
										Severity:                 gql.ImageVulnerabilitySeverityHigh,
										Description:              "Remote code execution in job scheduler library.",
										Package:                  "cron-utils",
										VulnerabilityDetailsLink: "https://nvd.nist.gov/vuln/detail/CVE-2024-1111",
									},
									{
										Id:                       "vuln-j2",
										Identifier:               "CVE-2024-2222",
										Severity:                 gql.ImageVulnerabilitySeverityMedium,
										Description:              "Path traversal in file handling.",
										Package:                  "path-utils",
										VulnerabilityDetailsLink: "https://nvd.nist.gov/vuln/detail/CVE-2024-2222",
									},
									{
										Id:                       "vuln-j3",
										Identifier:               "CVE-2024-3333",
										Severity:                 gql.ImageVulnerabilitySeverityMedium,
										Description:              "SQL injection in database connector.",
										Package:                  "db-connector",
										VulnerabilityDetailsLink: "https://nvd.nist.gov/vuln/detail/CVE-2024-3333",
									},
								},
								PageInfo: gql.GetJobVulnerabilitiesTeamJobsJobConnectionNodesJobImageContainerImageVulnerabilitiesImageVulnerabilityConnectionPageInfo{
									HasNextPage: false,
									EndCursor:   "",
									TotalCount:  3,
								},
							},
						},
					},
				},
			},
		},
	}, nil
}

// GetTeamAlerts returns mock alerts for a team.
func (c *MockClient) GetTeamAlerts(ctx context.Context, slug string, first int, envFilter string, stateFilter []gql.AlertState) (*gql.GetTeamAlertsResponse, error) {
	now := time.Now()

	alerts := []gql.GetTeamAlertsTeamAlertsAlertConnectionNodesAlert{
		&gql.GetTeamAlertsTeamAlertsAlertConnectionNodesPrometheusAlert{
			Id:       "alert-1",
			Name:     "HighErrorRate",
			State:    gql.AlertStateFiring,
			Query:    "sum(rate(http_requests_total{status=~\"5..\"}[5m])) / sum(rate(http_requests_total[5m])) > 0.05",
			Duration: 300,
			TeamEnvironment: gql.GetTeamAlertsTeamAlertsAlertConnectionNodesAlertTeamEnvironment{
				Environment: gql.GetTeamAlertsTeamAlertsAlertConnectionNodesAlertTeamEnvironmentEnvironment{
					Name: "prod",
				},
			},
			RuleGroup: "application-alerts",
			Alarms: []gql.GetTeamAlertsTeamAlertsAlertConnectionNodesPrometheusAlertAlarmsPrometheusAlarm{
				{
					Action:      "Check application logs and recent deployments",
					Consequence: "Users may experience errors when using the service",
					Summary:     "Error rate is above 5% for the last 5 minutes",
					State:       gql.AlertStateFiring,
					Value:       0.082,
					Since:       now.Add(-15 * time.Minute),
				},
			},
		},
		&gql.GetTeamAlertsTeamAlertsAlertConnectionNodesPrometheusAlert{
			Id:       "alert-2",
			Name:     "HighMemoryUsage",
			State:    gql.AlertStatePending,
			Query:    "container_memory_usage_bytes / container_spec_memory_limit_bytes > 0.9",
			Duration: 600,
			TeamEnvironment: gql.GetTeamAlertsTeamAlertsAlertConnectionNodesAlertTeamEnvironment{
				Environment: gql.GetTeamAlertsTeamAlertsAlertConnectionNodesAlertTeamEnvironmentEnvironment{
					Name: "prod",
				},
			},
			RuleGroup: "resource-alerts",
			Alarms:    []gql.GetTeamAlertsTeamAlertsAlertConnectionNodesPrometheusAlertAlarmsPrometheusAlarm{},
		},
		&gql.GetTeamAlertsTeamAlertsAlertConnectionNodesPrometheusAlert{
			Id:       "alert-3",
			Name:     "PodRestartLoop",
			State:    gql.AlertStateInactive,
			Query:    "increase(kube_pod_container_status_restarts_total[1h]) > 5",
			Duration: 300,
			TeamEnvironment: gql.GetTeamAlertsTeamAlertsAlertConnectionNodesAlertTeamEnvironment{
				Environment: gql.GetTeamAlertsTeamAlertsAlertConnectionNodesAlertTeamEnvironmentEnvironment{
					Name: "dev",
				},
			},
			RuleGroup: "kubernetes-alerts",
			Alarms:    []gql.GetTeamAlertsTeamAlertsAlertConnectionNodesPrometheusAlertAlarmsPrometheusAlarm{},
		},
	}

	// Apply filters
	var filteredAlerts []gql.GetTeamAlertsTeamAlertsAlertConnectionNodesAlert
	for _, alert := range alerts {
		// Type assert to access fields
		pa, ok := alert.(*gql.GetTeamAlertsTeamAlertsAlertConnectionNodesPrometheusAlert)
		if !ok {
			continue
		}

		// Filter by environment
		if envFilter != "" && pa.TeamEnvironment.Environment.Name != envFilter {
			continue
		}

		// Filter by state
		if len(stateFilter) > 0 {
			stateMatch := false
			for _, s := range stateFilter {
				if pa.State == s {
					stateMatch = true
					break
				}
			}
			if !stateMatch {
				continue
			}
		}

		filteredAlerts = append(filteredAlerts, alert)
	}

	// Apply limit
	if first > 0 && len(filteredAlerts) > first {
		filteredAlerts = filteredAlerts[:first]
	}

	return &gql.GetTeamAlertsResponse{
		Team: gql.GetTeamAlertsTeam{
			Alerts: gql.GetTeamAlertsTeamAlertsAlertConnection{
				Nodes: filteredAlerts,
				PageInfo: gql.GetTeamAlertsTeamAlertsAlertConnectionPageInfo{
					HasNextPage: false,
					EndCursor:   "",
					TotalCount:  len(filteredAlerts),
				},
			},
		},
	}, nil
}

// GetTeamIssuesDetailed returns mock issues for a team.
func (c *MockClient) GetTeamIssuesDetailed(ctx context.Context, slug string, first int, envFilter string, severityFilter *gql.Severity) (*gql.GetTeamIssuesDetailedResponse, error) {
	issues := []gql.GetTeamIssuesDetailedTeamIssuesIssueConnectionNodesIssue{
		&gql.GetTeamIssuesDetailedTeamIssuesIssueConnectionNodesNoRunningInstancesIssue{
			Typename: "NoRunningInstancesIssue",
			Id:       "issue-1",
			TeamEnvironment: gql.GetTeamIssuesDetailedTeamIssuesIssueConnectionNodesIssueTeamEnvironment{
				Environment: gql.GetTeamIssuesDetailedTeamIssuesIssueConnectionNodesIssueTeamEnvironmentEnvironment{
					Name: "prod",
				},
			},
			Severity: gql.SeverityCritical,
			Message:  "Application has no running instances",
			Workload: &gql.GetTeamIssuesDetailedTeamIssuesIssueConnectionNodesNoRunningInstancesIssueWorkloadApplication{
				Name:     "failing-app",
				Typename: "Application",
			},
		},
		&gql.GetTeamIssuesDetailedTeamIssuesIssueConnectionNodesVulnerableImageIssue{
			Typename: "VulnerableImageIssue",
			Id:       "issue-2",
			TeamEnvironment: gql.GetTeamIssuesDetailedTeamIssuesIssueConnectionNodesIssueTeamEnvironment{
				Environment: gql.GetTeamIssuesDetailedTeamIssuesIssueConnectionNodesIssueTeamEnvironmentEnvironment{
					Name: "prod",
				},
			},
			Severity: gql.SeverityWarning,
			Message:  "Image has 5 critical vulnerabilities",
			Workload: &gql.GetTeamIssuesDetailedTeamIssuesIssueConnectionNodesVulnerableImageIssueWorkloadApplication{
				Name:     "vulnerable-app",
				Typename: "Application",
			},
			RiskScore: 85,
			Critical:  5,
		},
		&gql.GetTeamIssuesDetailedTeamIssuesIssueConnectionNodesLastRunFailedIssue{
			Typename: "LastRunFailedIssue",
			Id:       "issue-3",
			TeamEnvironment: gql.GetTeamIssuesDetailedTeamIssuesIssueConnectionNodesIssueTeamEnvironment{
				Environment: gql.GetTeamIssuesDetailedTeamIssuesIssueConnectionNodesIssueTeamEnvironmentEnvironment{
					Name: "dev",
				},
			},
			Severity: gql.SeverityWarning,
			Message:  "Last job run failed with exit code 1",
			Job: gql.GetTeamIssuesDetailedTeamIssuesIssueConnectionNodesLastRunFailedIssueJob{
				Name: "backup-job",
			},
		},
		&gql.GetTeamIssuesDetailedTeamIssuesIssueConnectionNodesMissingSbomIssue{
			Typename: "MissingSbomIssue",
			Id:       "issue-4",
			TeamEnvironment: gql.GetTeamIssuesDetailedTeamIssuesIssueConnectionNodesIssueTeamEnvironment{
				Environment: gql.GetTeamIssuesDetailedTeamIssuesIssueConnectionNodesIssueTeamEnvironmentEnvironment{
					Name: "prod",
				},
			},
			Severity: gql.SeverityTodo,
			Message:  "No SBOM found for image",
			Workload: &gql.GetTeamIssuesDetailedTeamIssuesIssueConnectionNodesMissingSbomIssueWorkloadApplication{
				Name:     "legacy-app",
				Typename: "Application",
			},
		},
	}

	// Apply filters
	var filteredIssues []gql.GetTeamIssuesDetailedTeamIssuesIssueConnectionNodesIssue
	for _, issue := range issues {
		// Filter by environment
		if envFilter != "" && issue.GetTeamEnvironment().Environment.Name != envFilter {
			continue
		}

		// Filter by severity
		if severityFilter != nil && issue.GetSeverity() != *severityFilter {
			continue
		}

		filteredIssues = append(filteredIssues, issue)
	}

	// Apply limit
	if first > 0 && len(filteredIssues) > first {
		filteredIssues = filteredIssues[:first]
	}

	return &gql.GetTeamIssuesDetailedResponse{
		Team: gql.GetTeamIssuesDetailedTeam{
			Issues: gql.GetTeamIssuesDetailedTeamIssuesIssueConnection{
				Nodes: filteredIssues,
				PageInfo: gql.GetTeamIssuesDetailedTeamIssuesIssueConnectionPageInfo{
					HasNextPage: false,
					EndCursor:   "",
					TotalCount:  len(filteredIssues),
				},
			},
		},
	}, nil
}

// GetTeamWorkloadUtilization returns mock CPU and memory utilization for all workloads.
func (c *MockClient) GetTeamWorkloadUtilization(ctx context.Context, slug string) (*gql.GetTeamWorkloadUtilizationResponse, error) {
	// Mock CPU utilization data
	cpuUtilization := []gql.GetTeamWorkloadUtilizationTeamCpuUtilizationWorkloadUtilizationData{
		{
			Workload: &gql.GetTeamWorkloadUtilizationTeamCpuUtilizationWorkloadUtilizationDataWorkloadApplication{
				Typename: "Application",
				Name:     "healthy-app",
				TeamEnvironment: gql.GetTeamWorkloadUtilizationTeamCpuUtilizationWorkloadUtilizationDataWorkloadTeamEnvironment{
					Environment: gql.GetTeamWorkloadUtilizationTeamCpuUtilizationWorkloadUtilizationDataWorkloadTeamEnvironmentEnvironment{
						Name: "prod",
					},
				},
			},
			Requested: 0.4,  // 400m CPU requested (2 instances * 200m)
			Used:      0.08, // 80m CPU actually used - significant waste!
		},
		{
			Workload: &gql.GetTeamWorkloadUtilizationTeamCpuUtilizationWorkloadUtilizationDataWorkloadApplication{
				Typename: "Application",
				Name:     "healthy-app",
				TeamEnvironment: gql.GetTeamWorkloadUtilizationTeamCpuUtilizationWorkloadUtilizationDataWorkloadTeamEnvironment{
					Environment: gql.GetTeamWorkloadUtilizationTeamCpuUtilizationWorkloadUtilizationDataWorkloadTeamEnvironmentEnvironment{
						Name: "dev",
					},
				},
			},
			Requested: 0.2,  // 200m CPU requested
			Used:      0.15, // 150m CPU used - reasonable utilization
		},
		{
			Workload: &gql.GetTeamWorkloadUtilizationTeamCpuUtilizationWorkloadUtilizationDataWorkloadJob{
				Typename: "Job",
				Name:     "batch-job",
				TeamEnvironment: gql.GetTeamWorkloadUtilizationTeamCpuUtilizationWorkloadUtilizationDataWorkloadTeamEnvironment{
					Environment: gql.GetTeamWorkloadUtilizationTeamCpuUtilizationWorkloadUtilizationDataWorkloadTeamEnvironmentEnvironment{
						Name: "prod",
					},
				},
			},
			Requested: 0.5,  // 500m CPU requested
			Used:      0.45, // 450m CPU used - good utilization
		},
		{
			Workload: &gql.GetTeamWorkloadUtilizationTeamCpuUtilizationWorkloadUtilizationDataWorkloadJob{
				Typename: "Job",
				Name:     "cron-job",
				TeamEnvironment: gql.GetTeamWorkloadUtilizationTeamCpuUtilizationWorkloadUtilizationDataWorkloadTeamEnvironment{
					Environment: gql.GetTeamWorkloadUtilizationTeamCpuUtilizationWorkloadUtilizationDataWorkloadTeamEnvironmentEnvironment{
						Name: "prod",
					},
				},
			},
			Requested: 0.25, // 250m CPU requested
			Used:      0.02, // 20m CPU used - very wasteful!
		},
	}

	// Mock memory utilization data (in bytes)
	memoryUtilization := []gql.GetTeamWorkloadUtilizationTeamMemoryUtilizationWorkloadUtilizationData{
		{
			Workload: &gql.GetTeamWorkloadUtilizationTeamMemoryUtilizationWorkloadUtilizationDataWorkloadApplication{
				Typename: "Application",
				Name:     "healthy-app",
				TeamEnvironment: gql.GetTeamWorkloadUtilizationTeamMemoryUtilizationWorkloadUtilizationDataWorkloadTeamEnvironment{
					Environment: gql.GetTeamWorkloadUtilizationTeamMemoryUtilizationWorkloadUtilizationDataWorkloadTeamEnvironmentEnvironment{
						Name: "prod",
					},
				},
			},
			Requested: 536870912, // 512 MiB requested (2 instances * 256 MiB)
			Used:      134217728, // 128 MiB used - 75% waste
		},
		{
			Workload: &gql.GetTeamWorkloadUtilizationTeamMemoryUtilizationWorkloadUtilizationDataWorkloadApplication{
				Typename: "Application",
				Name:     "healthy-app",
				TeamEnvironment: gql.GetTeamWorkloadUtilizationTeamMemoryUtilizationWorkloadUtilizationDataWorkloadTeamEnvironment{
					Environment: gql.GetTeamWorkloadUtilizationTeamMemoryUtilizationWorkloadUtilizationDataWorkloadTeamEnvironmentEnvironment{
						Name: "dev",
					},
				},
			},
			Requested: 268435456, // 256 MiB requested
			Used:      201326592, // 192 MiB used - good utilization
		},
		{
			Workload: &gql.GetTeamWorkloadUtilizationTeamMemoryUtilizationWorkloadUtilizationDataWorkloadJob{
				Typename: "Job",
				Name:     "batch-job",
				TeamEnvironment: gql.GetTeamWorkloadUtilizationTeamMemoryUtilizationWorkloadUtilizationDataWorkloadTeamEnvironment{
					Environment: gql.GetTeamWorkloadUtilizationTeamMemoryUtilizationWorkloadUtilizationDataWorkloadTeamEnvironmentEnvironment{
						Name: "prod",
					},
				},
			},
			Requested: 1073741824, // 1 GiB requested
			Used:      859832320,  // ~820 MiB used - good utilization
		},
		{
			Workload: &gql.GetTeamWorkloadUtilizationTeamMemoryUtilizationWorkloadUtilizationDataWorkloadJob{
				Typename: "Job",
				Name:     "cron-job",
				TeamEnvironment: gql.GetTeamWorkloadUtilizationTeamMemoryUtilizationWorkloadUtilizationDataWorkloadTeamEnvironment{
					Environment: gql.GetTeamWorkloadUtilizationTeamMemoryUtilizationWorkloadUtilizationDataWorkloadTeamEnvironmentEnvironment{
						Name: "prod",
					},
				},
			},
			Requested: 536870912, // 512 MiB requested
			Used:      52428800,  // 50 MiB used - very wasteful!
		},
	}

	return &gql.GetTeamWorkloadUtilizationResponse{
		Team: gql.GetTeamWorkloadUtilizationTeam{
			Slug:              slug,
			CpuUtilization:    cpuUtilization,
			MemoryUtilization: memoryUtilization,
		},
	}, nil
}
