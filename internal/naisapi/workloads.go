package naisapi

import (
	"context"
	"time"

	"github.com/nais/cli/internal/naisapi/gql"
)

// GetTeamWorkloadsWithFilter returns workloads for a team with filtering options.
func GetTeamWorkloadsWithFilter(ctx context.Context, slug string, filter *gql.TeamWorkloadsFilter, first int) (*gql.GetTeamWorkloadsWithFilterResponse, error) {
	_ = `# @genqlient
		query GetTeamWorkloadsWithFilter(
			$slug: Slug!,
			# @genqlient(pointer: true, omitempty: true)
			$filter: TeamWorkloadsFilter,
			$first: Int!
		) {
			team(slug: $slug) {
				workloads(filter: $filter, first: $first) {
					nodes {
						__typename
						id
						name
						teamEnvironment {
							environment {
								name
							}
						}
						image {
							name
							tag
							vulnerabilitySummary {
								total
								critical
								high
								medium
								low
								unassigned
								riskScore
							}
						}
						... on Application {
							applicationState: state
							ingresses {
								url
							}
							resources {
								requests {
									cpu
									memory
								}
								limits {
									cpu
									memory
								}
							}
						}
						... on Job {
							jobState: state
							schedule {
								expression
								timeZone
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

	return gql.GetTeamWorkloadsWithFilter(ctx, client, slug, filter, first)
}

// GetApplicationDetails returns detailed information about a specific application.
func GetApplicationDetails(ctx context.Context, teamSlug, appName string, environments []string) (*gql.GetApplicationDetailsResponse, error) {
	_ = `# @genqlient
		query GetApplicationDetails($teamSlug: Slug!, $appName: String!, $environment: [String!]) {
			team(slug: $teamSlug) {
				applications(filter: { name: $appName, environments: $environment }, first: 1) {
					nodes {
						id
						name
						state
						teamEnvironment {
							environment {
								name
							}
						}
						image {
							name
							tag
							vulnerabilitySummary {
								total
								critical
								high
								medium
								low
								unassigned
								riskScore
							}
						}
						resources {
							requests {
								cpu
								memory
							}
							limits {
								cpu
								memory
							}
							scaling {
								minInstances
								maxInstances
								strategies {
									__typename
									... on CPUScalingStrategy {
										threshold
									}
									... on KafkaLagScalingStrategy {
										threshold
										consumerGroup
										topicName
									}
								}
							}
						}
						ingresses {
							url
						}
						manifest {
							content
						}
						instances {
							nodes {
								id
								name
								restarts
								created
								status {
									state
									message
								}
							}
						}
						issues {
							nodes {
								id
								severity
								message
							}
						}
						deployments(first: 5) {
							nodes {
								id
								createdAt
								repository
								deployerUsername
								commitSha
								statuses {
									nodes {
										state
										message
										createdAt
									}
								}
							}
						}
						networkPolicy {
							inbound {
								rules {
									targetWorkloadName
									targetTeamSlug
									mutual
								}
							}
							outbound {
								rules {
									targetWorkloadName
									targetTeamSlug
									mutual
								}
								external {
									target
									ports
								}
							}
						}
						authIntegrations {
							__typename
							... on EntraIDAuthIntegration {
								name
							}
							... on IDPortenAuthIntegration {
								name
							}
							... on MaskinportenAuthIntegration {
								name
							}
							... on TokenXAuthIntegration {
								name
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

	return gql.GetApplicationDetails(ctx, client, teamSlug, appName, environments)
}

// GetJobDetails returns detailed information about a specific job.
func GetJobDetails(ctx context.Context, teamSlug, jobName string, environments []string) (*gql.GetJobDetailsResponse, error) {
	_ = `# @genqlient
		query GetJobDetails($teamSlug: Slug!, $jobName: String!, $environment: [String!]) {
			team(slug: $teamSlug) {
				jobs(filter: { name: $jobName, environments: $environment }, first: 1) {
					nodes {
						id
						name
						state
						schedule {
							expression
							timeZone
						}
						teamEnvironment {
							environment {
								name
							}
						}
						image {
							name
							tag
							vulnerabilitySummary {
								total
								critical
								high
								medium
								low
								unassigned
								riskScore
							}
						}
						resources {
							requests {
								cpu
								memory
							}
							limits {
								cpu
								memory
							}
						}
						manifest {
							content
						}
						runs(first: 10) {
							nodes {
								id
								name
								startTime
								completionTime
								duration
								status {
									state
									message
								}
							}
						}
						issues {
							nodes {
								id
								severity
								message
							}
						}
						deployments(first: 5) {
							nodes {
								id
								createdAt
								repository
								deployerUsername
								commitSha
								statuses {
									nodes {
										state
										message
										createdAt
									}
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

	return gql.GetJobDetails(ctx, client, teamSlug, jobName, environments)
}

// GetApplicationInstancesDetailed returns instances for a specific application.
func GetApplicationInstancesDetailed(ctx context.Context, teamSlug, appName string, environments []string) (*gql.GetApplicationInstancesDetailedResponse, error) {
	_ = `# @genqlient
		query GetApplicationInstancesDetailed($teamSlug: Slug!, $appName: String!, $environment: [String!]) {
			team(slug: $teamSlug) {
				applications(filter: { name: $appName, environments: $environment }, first: 1) {
					nodes {
						name
						teamEnvironment {
							environment {
								name
							}
						}
						instances {
							nodes {
								id
								name
								restarts
								created
								status {
									state
									message
								}
								image {
									name
									tag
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

	return gql.GetApplicationInstancesDetailed(ctx, client, teamSlug, appName, environments)
}

// ListApplicationsPaginated returns a paginated list of applications with minimal data.
func ListApplicationsPaginated(ctx context.Context, teamSlug string, first int, after string, orderField string, orderDir string, envFilter string) (*gql.ListApplicationsPaginatedResponse, error) {
	_ = `# @genqlient
		query ListApplicationsPaginated(
		$teamSlug: Slug!,
		$first: Int!,
		# @genqlient(omitempty: true)
		$after: Cursor,
		# @genqlient(pointer: true, omitempty: true)
		$orderBy: ApplicationOrder,
		# @genqlient(pointer: true, omitempty: true)
		$filter: TeamApplicationsFilter
	) {
			team(slug: $teamSlug) {
				applications(first: $first, after: $after, orderBy: $orderBy, filter: $filter) {
					nodes {
						name
						state
						teamEnvironment {
							environment {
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

	var orderBy *gql.ApplicationOrder
	if orderField != "" {
		orderBy = &gql.ApplicationOrder{
			Field:     gql.ApplicationOrderField(orderField),
			Direction: gql.OrderDirection(orderDir),
		}
	}

	var filter *gql.TeamApplicationsFilter
	if envFilter != "" {
		filter = &gql.TeamApplicationsFilter{
			Environments: []string{envFilter},
		}
	}

	return gql.ListApplicationsPaginated(ctx, client, teamSlug, first, after, orderBy, filter)
}

// ListJobsPaginated returns a paginated list of jobs with minimal data.
func ListJobsPaginated(ctx context.Context, teamSlug string, first int, after string, orderField string, orderDir string, envFilter string) (*gql.ListJobsPaginatedResponse, error) {
	_ = `# @genqlient
		query ListJobsPaginated(
			$teamSlug: Slug!,
			$first: Int!,
			# @genqlient(omitempty: true)
			$after: Cursor,
			# @genqlient(pointer: true, omitempty: true)
			$orderBy: JobOrder,
			# @genqlient(pointer: true, omitempty: true)
			$filter: TeamJobsFilter
		) {
			team(slug: $teamSlug) {
				jobs(first: $first, after: $after, orderBy: $orderBy, filter: $filter) {
					nodes {
						name
						state
						teamEnvironment {
							environment {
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

	var orderBy *gql.JobOrder
	if orderField != "" {
		orderBy = &gql.JobOrder{
			Field:     gql.JobOrderField(orderField),
			Direction: gql.OrderDirection(orderDir),
		}
	}

	var filter *gql.TeamJobsFilter
	if envFilter != "" {
		filter = &gql.TeamJobsFilter{
			Environments: []string{envFilter},
		}
	}

	return gql.ListJobsPaginated(ctx, client, teamSlug, first, after, orderBy, filter)
}

// ListDeploymentsPaginated returns a paginated list of deployments with minimal data.
func ListDeploymentsPaginated(ctx context.Context, teamSlug string, first int, after string) (*gql.ListDeploymentsPaginatedResponse, error) {
	_ = `# @genqlient
		query ListDeploymentsPaginated(
			$teamSlug: Slug!,
			$first: Int!,
			# @genqlient(omitempty: true)
			$after: Cursor
		) {
			team(slug: $teamSlug) {
				deployments(first: $first, after: $after) {
					nodes {
						id
						createdAt
						environmentName
						repository
						deployerUsername
						commitSha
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

	return gql.ListDeploymentsPaginated(ctx, client, teamSlug, first, after)
}

// GetTeamWorkloadCosts returns cost information for all workloads in a team, grouped by environment.
func GetTeamWorkloadCosts(ctx context.Context, teamSlug string, from, to time.Time) (*gql.GetTeamWorkloadCostsResponse, error) {
	_ = `# @genqlient
		query GetTeamWorkloadCosts($teamSlug: Slug!, $from: Date!, $to: Date!) {
			team(slug: $teamSlug) {
				environments {
					environment {
						name
					}
					cost {
						daily(from: $from, to: $to) {
							sum
							series {
								date
								sum
								workloads {
									cost
									workload {
										name
										__typename
									}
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

	return gql.GetTeamWorkloadCosts(ctx, client, teamSlug, from, to)
}

// GetWorkloadLogs is used for setting up log subscriptions - placeholder for SSE-based log streaming.
// Note: Actual log streaming uses SSE subscriptions via TailLog in naisapi.go
