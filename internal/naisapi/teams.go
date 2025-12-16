package naisapi

import (
	"context"

	"github.com/nais/cli/internal/naisapi/gql"
)

// GetTeamMembersPaginated returns the members of a team with pagination support.
func GetTeamMembersPaginated(ctx context.Context, slug string, first int, after string) (*gql.GetTeamMembersPaginatedResponse, error) {
	_ = `# @genqlient
		query GetTeamMembersPaginated(
			$slug: Slug!,
			$first: Int!,
			# @genqlient(omitempty: true)
			$after: Cursor
		) {
			team(slug: $slug) {
				members(first: $first, after: $after) {
					nodes {
						role
						user {
							name
							email
						}
					}
					pageInfo {
						hasNextPage
						endCursor
						totalCount
					}
				}
			}
		}
	`

	client, err := GraphqlClient(ctx)
	if err != nil {
		return nil, err
	}

	return gql.GetTeamMembersPaginated(ctx, client, slug, first, after)
}

// GetTeam returns a single team by slug with full details.
func GetTeam(ctx context.Context, slug string) (*gql.GetTeamBySlugResponse, error) {
	_ = `# @genqlient
		query GetTeamBySlug($slug: Slug!) {
			team(slug: $slug) {
				slug
				purpose
				slackChannel
				lastSuccessfulSync
				deletionInProgress
				viewerIsOwner
				viewerIsMember
				externalResources {
					entraIDGroup {
						groupID
					}
					gitHubTeam {
						slug
					}
					googleGroup {
						email
					}
					googleArtifactRegistry {
						repository
					}
				}
				inventoryCounts {
					applications { total }
					jobs { total }
					sqlInstances { total }
					buckets { total }
					bigQueryDatasets { total }
					kafkaTopics { total }
					openSearches { total }
					valkeys { total }
				}
			}
		}
	`

	client, err := GraphqlClient(ctx)
	if err != nil {
		return nil, err
	}

	return gql.GetTeamBySlug(ctx, client, slug)
}

// GetTeamEnvironments returns the environments for a team.
func GetTeamEnvironments(ctx context.Context, slug string) (*gql.GetTeamEnvironmentsResponse, error) {
	_ = `# @genqlient
		query GetTeamEnvironments($slug: Slug!) {
			team(slug: $slug) {
				environments {
					environment {
						name
					}
					slackAlertsChannel
				}
			}
		}
	`

	client, err := GraphqlClient(ctx)
	if err != nil {
		return nil, err
	}

	return gql.GetTeamEnvironments(ctx, client, slug)
}

// GetTeamsWithFilter returns teams matching the filter criteria.
func GetTeamsWithFilter(ctx context.Context, filter *gql.TeamFilter, first int, orderBy *gql.TeamOrder) (*gql.GetTeamsWithFilterResponse, error) {
	_ = `# @genqlient
		query GetTeamsWithFilter(
			$first: Int!,
			# @genqlient(pointer: true, omitempty: true)
			$orderBy: TeamOrder,
			# @genqlient(pointer: true, omitempty: true)
			$filter: TeamFilter
		) {
			teams(first: $first, orderBy: $orderBy, filter: $filter) {
				nodes {
					slug
					purpose
					slackChannel
				}
				pageInfo {
					hasNextPage
					endCursor
					totalCount
				}
			}
		}
	`

	client, err := GraphqlClient(ctx)
	if err != nil {
		return nil, err
	}

	return gql.GetTeamsWithFilter(ctx, client, first, orderBy, filter)
}

// GetTeamDeployments returns recent deployments for a team.
func GetTeamDeployments(ctx context.Context, slug string, first int) (*gql.GetTeamDeploymentsResponse, error) {
	_ = `# @genqlient
		query GetTeamDeployments($slug: Slug!, $first: Int!) {
			team(slug: $slug) {
				deployments(first: $first) {
					nodes {
						id
						createdAt
						teamSlug
						environmentName
						repository
						deployerUsername
						commitSha
						triggerUrl
						resources {
							nodes {
								id
								kind
								name
							}
						}
						statuses {
							nodes {
								id
								state
								message
								createdAt
							}
						}
					}
					pageInfo {
						hasNextPage
						endCursor
						totalCount
					}
				}
			}
		}
	`

	client, err := GraphqlClient(ctx)
	if err != nil {
		return nil, err
	}

	return gql.GetTeamDeployments(ctx, client, slug, first)
}

// GetTeamIssues returns issues for a team with optional filtering.
func GetTeamIssues(ctx context.Context, slug string, filter *gql.IssueFilter, first int) (*gql.GetTeamIssuesResponse, error) {
	_ = `# @genqlient
		query GetTeamIssues(
			$slug: Slug!,
			# @genqlient(pointer: true, omitempty: true)
			$filter: IssueFilter,
			$first: Int!
		) {
			team(slug: $slug) {
				issues(filter: $filter, first: $first) {
					nodes {
						id
						teamEnvironment {
							environment {
								name
							}
						}
						severity
						message
					}
					pageInfo {
						hasNextPage
						endCursor
						totalCount
					}
				}
			}
		}
	`

	client, err := GraphqlClient(ctx)
	if err != nil {
		return nil, err
	}

	return gql.GetTeamIssues(ctx, client, slug, filter, first)
}

// GetTeamIssuesDetailed returns issues for a team with workload information.
func GetTeamIssuesDetailed(ctx context.Context, slug string, first int, envFilter string, severityFilter *gql.Severity) (*gql.GetTeamIssuesDetailedResponse, error) {
	_ = `# @genqlient
		query GetTeamIssuesDetailed(
			$slug: Slug!,
			$first: Int!,
			# @genqlient(pointer: true, omitempty: true)
			$filter: IssueFilter
		) {
			team(slug: $slug) {
				issues(first: $first, filter: $filter) {
					nodes {
						__typename
						id
						teamEnvironment {
							environment {
								name
							}
						}
						severity
						message
						... on NoRunningInstancesIssue {
							workload {
								name
								__typename
							}
						}
						... on LastRunFailedIssue {
							job {
								name
							}
						}
						... on FailedSynchronizationIssue {
							workload {
								name
								__typename
							}
						}
						... on InvalidSpecIssue {
							workload {
								name
								__typename
							}
						}
						... on MissingSbomIssue {
							workload {
								name
								__typename
							}
						}
						... on VulnerableImageIssue {
							workload {
								name
								__typename
							}
							riskScore
							critical
						}
						... on DeprecatedRegistryIssue {
							workload {
								name
								__typename
							}
						}
						... on DeprecatedIngressIssue {
							application {
								name
								__typename
							}
						}
						... on SqlInstanceStateIssue {
							sqlInstance {
								name
							}
						}
						... on SqlInstanceVersionIssue {
							sqlInstance {
								name
							}
						}
						... on OpenSearchIssue {
							openSearch {
								name
							}
						}
						... on ValkeyIssue {
							valkey {
								name
							}
						}
					}
					pageInfo {
						hasNextPage
						endCursor
						totalCount
					}
				}
			}
		}
	`

	client, err := GraphqlClient(ctx)
	if err != nil {
		return nil, err
	}

	var filter *gql.IssueFilter
	if envFilter != "" || severityFilter != nil {
		filter = &gql.IssueFilter{}
		if envFilter != "" {
			filter.Environments = []string{envFilter}
		}
		if severityFilter != nil {
			filter.Severity = *severityFilter
		}
	}

	return gql.GetTeamIssuesDetailed(ctx, client, slug, first, filter)
}

// GetTeamRepositories returns repositories for a team.
func GetTeamRepositories(ctx context.Context, slug string, first int) (*gql.GetTeamRepositoriesResponse, error) {
	_ = `# @genqlient
		query GetTeamRepositories($slug: Slug!, $first: Int!) {
			team(slug: $slug) {
				repositories(first: $first) {
					nodes {
						id
						name
					}
					pageInfo {
						hasNextPage
						endCursor
						totalCount
					}
				}
			}
		}
	`

	client, err := GraphqlClient(ctx)
	if err != nil {
		return nil, err
	}

	return gql.GetTeamRepositories(ctx, client, slug, first)
}

// GetTeamVulnerabilitySummary returns vulnerability summary for a team.
func GetTeamVulnerabilitySummary(ctx context.Context, slug string, filter *gql.TeamVulnerabilitySummaryFilter) (*gql.GetTeamVulnerabilitySummaryResponse, error) {
	_ = `# @genqlient
		query GetTeamVulnerabilitySummary(
			$slug: Slug!,
			# @genqlient(pointer: true, omitempty: true)
			$filter: TeamVulnerabilitySummaryFilter
		) {
			team(slug: $slug) {
				vulnerabilitySummary(filter: $filter) {
					critical
					high
					medium
					low
					unassigned
					riskScore
					sbomCount
					coverage
				}
			}
		}
	`

	client, err := GraphqlClient(ctx)
	if err != nil {
		return nil, err
	}

	return gql.GetTeamVulnerabilitySummary(ctx, client, slug, filter)
}

// GetTeamCost returns cost information for a team.
func GetTeamCost(ctx context.Context, slug string) (*gql.GetTeamCostResponse, error) {
	_ = `# @genqlient
		query GetTeamCost($slug: Slug!) {
			team(slug: $slug) {
				cost {
					monthlySummary {
						sum
						series {
							date
							cost
						}
					}
				}
			}
		}
	`

	client, err := GraphqlClient(ctx)
	if err != nil {
		return nil, err
	}

	return gql.GetTeamCost(ctx, client, slug)
}

// GetAppVulnerabilities returns detailed vulnerability information for an application's image.
func GetAppVulnerabilities(ctx context.Context, teamSlug, appName, environment string, first int, severity *gql.ImageVulnerabilitySeverity) (*gql.GetAppVulnerabilitiesResponse, error) {
	_ = `# @genqlient
	# @genqlient(for: "ImageVulnerabilityFilter.severity", omitempty: true)
	query GetAppVulnerabilities(
		$teamSlug: Slug!,
		$appName: String!,
		$env: [String!],
		$first: Int!,
		# @genqlient(pointer: true, omitempty: true)
		$filter: ImageVulnerabilityFilter
	) {
		team(slug: $teamSlug) {
			applications(filter: { name: $appName, environments: $env }, first: 1) {
				nodes {
					name
					teamEnvironment {
						environment {
							name
						}
					}
					image {
						name
						tag
						vulnerabilities(first: $first, filter: $filter) {
							nodes {
								id
								identifier
								severity
								description
								package
								vulnerabilityDetailsLink
							}
							pageInfo {
								hasNextPage
								endCursor
								totalCount
							}
						}
					}
				}
			}
		}
	}
	`

	client, err := GraphqlClient(ctx)
	if err != nil {
		return nil, err
	}

	envs := []string{environment}
	var filter *gql.ImageVulnerabilityFilter
	if severity != nil {
		filter = &gql.ImageVulnerabilityFilter{
			Severity: *severity,
		}
	}

	return gql.GetAppVulnerabilities(ctx, client, teamSlug, appName, envs, first, filter)
}

// GetTeamAlerts returns alerts for a team with optional filtering.
func GetTeamAlerts(ctx context.Context, slug string, first int, envFilter string, stateFilter []gql.AlertState) (*gql.GetTeamAlertsResponse, error) {
	_ = `# @genqlient
		query GetTeamAlerts(
			$slug: Slug!,
			$first: Int!,
			# @genqlient(pointer: true, omitempty: true)
			$filter: TeamAlertsFilter
		) {
			team(slug: $slug) {
				alerts(first: $first, filter: $filter) {
					nodes {
						id
						name
						state
						query
						duration
						teamEnvironment {
							environment {
								name
							}
						}
						... on PrometheusAlert {
							ruleGroup
							alarms {
								action
								consequence
								summary
								state
								value
								since
							}
						}
					}
					pageInfo {
						hasNextPage
						endCursor
						totalCount
					}
				}
			}
		}
	`

	client, err := GraphqlClient(ctx)
	if err != nil {
		return nil, err
	}

	var filter *gql.TeamAlertsFilter
	if envFilter != "" || len(stateFilter) > 0 {
		filter = &gql.TeamAlertsFilter{}
		if envFilter != "" {
			filter.Environments = []string{envFilter}
		}
		if len(stateFilter) > 0 {
			filter.States = stateFilter
		}
	}

	return gql.GetTeamAlerts(ctx, client, slug, first, filter)
}

// GetJobVulnerabilities returns detailed vulnerability information for a job's image.
func GetJobVulnerabilities(ctx context.Context, teamSlug, jobName, environment string, first int, severity *gql.ImageVulnerabilitySeverity) (*gql.GetJobVulnerabilitiesResponse, error) {
	_ = `# @genqlient
	# @genqlient(for: "ImageVulnerabilityFilter.severity", omitempty: true)
	query GetJobVulnerabilities(
		$teamSlug: Slug!,
		$jobName: String!,
		$env: [String!],
		$first: Int!,
		# @genqlient(pointer: true, omitempty: true)
		$filter: ImageVulnerabilityFilter
	) {
		team(slug: $teamSlug) {
			jobs(filter: { name: $jobName, environments: $env }, first: 1) {
				nodes {
					name
					teamEnvironment {
						environment {
							name
						}
					}
					image {
						name
						tag
						vulnerabilities(first: $first, filter: $filter) {
							nodes {
								id
								identifier
								severity
								description
								package
								vulnerabilityDetailsLink
							}
							pageInfo {
								hasNextPage
								endCursor
								totalCount
							}
						}
					}
				}
			}
		}
	}
	`

	client, err := GraphqlClient(ctx)
	if err != nil {
		return nil, err
	}

	envs := []string{environment}
	var filter *gql.ImageVulnerabilityFilter
	if severity != nil {
		filter = &gql.ImageVulnerabilityFilter{
			Severity: *severity,
		}
	}

	return gql.GetJobVulnerabilities(ctx, client, teamSlug, jobName, envs, first, filter)
}

// GetTeamWorkloadUtilization returns CPU and memory utilization for all workloads in a team.
func GetTeamWorkloadUtilization(ctx context.Context, slug string) (*gql.GetTeamWorkloadUtilizationResponse, error) {
	_ = `# @genqlient
		query GetTeamWorkloadUtilization($slug: Slug!) {
			team(slug: $slug) {
				slug
				cpuUtilization: workloadUtilization(resourceType: CPU) {
					workload {
						__typename
						name
						teamEnvironment {
							environment {
								name
							}
						}
					}
					requested
					used
				}
				memoryUtilization: workloadUtilization(resourceType: MEMORY) {
					workload {
						__typename
						name
						teamEnvironment {
							environment {
								name
							}
						}
					}
					requested
					used
				}
			}
		}
	`

	client, err := GraphqlClient(ctx)
	if err != nil {
		return nil, err
	}

	return gql.GetTeamWorkloadUtilization(ctx, client, slug)
}
