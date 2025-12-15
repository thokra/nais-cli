// Package resources provides MCP resource implementations for Nais data.
package resources

import (
	"context"
	"log/slog"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/nais/cli/pkg/mcp/client"
)

// RegisterResources registers all MCP resources with the server.
func RegisterResources(s *server.MCPServer, c client.Client, logger *slog.Logger) {
	ctx := &resourceContext{
		client: c,
		logger: logger,
	}

	// Register schema resource
	registerSchemaResource(s, ctx)
}

// resourceContext holds shared dependencies for resource handlers.
type resourceContext struct {
	client client.Client
	logger *slog.Logger
}

// registerSchemaResource registers the GraphQL schema resource.
func registerSchemaResource(s *server.MCPServer, ctx *resourceContext) {
	schemaResource := mcp.NewResource(
		"nais://schema",
		"GraphQL Schema",
		mcp.WithResourceDescription("The Nais GraphQL API schema"),
		mcp.WithMIMEType("text/plain"),
	)

	s.AddResource(schemaResource, func(reqCtx context.Context, req mcp.ReadResourceRequest) ([]mcp.ResourceContents, error) {
		ctx.logger.Debug("Reading schema resource")

		schema, err := ctx.client.GetSchema(reqCtx)
		if err != nil {
			ctx.logger.Error("Failed to get schema", "error", err)
			return nil, err
		}

		return []mcp.ResourceContents{
			mcp.TextResourceContents{
				URI:      req.Params.URI,
				MIMEType: "text/plain",
				Text:     schema,
			},
		}, nil
	})
}
