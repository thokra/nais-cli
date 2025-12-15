package naisapi

import (
	"context"

	"github.com/nais/cli/internal/naisapi/gql"
)

// Search performs a search across entities in the Nais API.
func Search(ctx context.Context, filter gql.SearchFilter, first int) (*gql.SearchResponse, error) {
	_ = `# @genqlient
		query Search($filter: SearchFilter!, $first: Int!) {
			search(filter: $filter, first: $first) {
				nodes {
					__typename
					... on Application {
						id
						name
						teamEnvironment {
							environment {
								name
							}
						}
						team {
							slug
						}
						applicationState: state
					}
					... on Job {
						id
						name
						teamEnvironment {
							environment {
								name
							}
						}
						team {
							slug
						}
						jobState: state
					}
					... on Team {
						id
						slug
						purpose
					}
					... on SqlInstance {
						id
						name
						team {
							slug
						}
						teamEnvironment {
							environment {
								name
							}
						}
					}
					... on Bucket {
						id
						name
						team {
							slug
						}
						teamEnvironment {
							environment {
								name
							}
						}
					}
					... on BigQueryDataset {
						id
						name
						team {
							slug
						}
						teamEnvironment {
							environment {
								name
							}
						}
					}
					... on OpenSearch {
						id
						name
						team {
							slug
						}
						teamEnvironment {
							environment {
								name
							}
						}
					}
					... on Valkey {
						id
						name
						team {
							slug
						}
						teamEnvironment {
							environment {
								name
							}
						}
					}
					... on KafkaTopic {
						id
						name
						team {
							slug
						}
						teamEnvironment {
							environment {
								name
							}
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
	`

	client, err := GraphqlClient(ctx)
	if err != nil {
		return nil, err
	}

	return gql.Search(ctx, client, filter, first)
}
