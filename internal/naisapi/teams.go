package naisapi

import (
	"context"

	"github.com/nais/cli/internal/naisapi/gql"
)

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
func GetTeamsWithFilter(ctx context.Context, filter gql.TeamFilter, first int, orderBy gql.TeamOrder) (*gql.GetTeamsWithFilterResponse, error) {
	_ = `# @genqlient
		query GetTeamsWithFilter($first: Int!, $orderBy: TeamOrder, $filter: TeamFilter) {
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
func GetTeamIssues(ctx context.Context, slug string, filter gql.IssueFilter, first int) (*gql.GetTeamIssuesResponse, error) {
	_ = `# @genqlient
		query GetTeamIssues($slug: Slug!, $filter: IssueFilter, $first: Int!) {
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

// GetTeamSecrets returns secrets for a team with optional filtering.
func GetTeamSecrets(ctx context.Context, slug string, filter gql.SecretFilter, first int) (*gql.GetTeamSecretsResponse, error) {
	_ = `# @genqlient
		query GetTeamSecrets($slug: Slug!, $filter: SecretFilter, $first: Int!) {
			team(slug: $slug) {
				secrets(filter: $filter, first: $first) {
					nodes {
						id
						name
						lastModifiedAt
						lastModifiedBy {
							name
							email
						}
						environment {
							name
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

	return gql.GetTeamSecrets(ctx, client, slug, filter, first)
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
func GetTeamVulnerabilitySummary(ctx context.Context, slug string, filter gql.TeamVulnerabilitySummaryFilter) (*gql.GetTeamVulnerabilitySummaryResponse, error) {
	_ = `# @genqlient
		query GetTeamVulnerabilitySummary($slug: Slug!, $filter: TeamVulnerabilitySummaryFilter) {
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
