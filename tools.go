package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func registerTools(s *server.MCPServer, c *ZimiClient) {
	s.AddTool(
		mcp.NewTool("search",
			mcp.WithDescription("Full-text search across ZIM knowledge bases. Returns matching articles with titles and snippets."),
			mcp.WithString("q", mcp.Required(), mcp.Description("Search query")),
			mcp.WithString("zim", mcp.Description("Filter by ZIM source name")),
			mcp.WithString("lang", mcp.Description("Filter by language code (e.g. 'en', 'fr')")),
			mcp.WithNumber("limit", mcp.Description("Max results to return (default 5)")),
			mcp.WithNumber("fast", mcp.Description("Set to 1 for title-only matching (faster)")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			q, err := req.RequireString("q")
			if err != nil {
				return nil, err
			}
			body, err := c.Search(
				q,
				req.GetString("zim", ""),
				req.GetString("lang", ""),
				req.GetInt("limit", 0),
				req.GetInt("fast", 0),
			)
			if err != nil {
				return nil, err
			}
			return mcp.NewToolResultText(string(body)), nil
		},
	)

	s.AddTool(
		mcp.NewTool("read",
			mcp.WithDescription("Read a ZIM article as plain text given its ZIM source and path."),
			mcp.WithString("zim", mcp.Required(), mcp.Description("ZIM source name")),
			mcp.WithString("path", mcp.Required(), mcp.Description("Article path within the ZIM")),
			mcp.WithNumber("max_length", mcp.Description("Maximum characters to return (default 8000)")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			zim, err := req.RequireString("zim")
			if err != nil {
				return nil, err
			}
			path, err := req.RequireString("path")
			if err != nil {
				return nil, err
			}
			body, err := c.Read(zim, path, req.GetInt("max_length", 0))
			if err != nil {
				return nil, err
			}
			return mcp.NewToolResultText(string(body)), nil
		},
	)

	s.AddTool(
		mcp.NewTool("suggest",
			mcp.WithDescription("Title autocomplete: returns article title suggestions matching a prefix query."),
			mcp.WithString("q", mcp.Required(), mcp.Description("Prefix query for autocomplete")),
			mcp.WithString("zim", mcp.Description("Filter by ZIM source name")),
			mcp.WithNumber("limit", mcp.Description("Max suggestions to return (default 10)")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			q, err := req.RequireString("q")
			if err != nil {
				return nil, err
			}
			body, err := c.Suggest(q, req.GetString("zim", ""), req.GetInt("limit", 0))
			if err != nil {
				return nil, err
			}
			return mcp.NewToolResultText(string(body)), nil
		},
	)

	s.AddTool(
		mcp.NewTool("list_sources",
			mcp.WithDescription("List all available ZIM knowledge base sources with metadata (name, language, article count, etc)."),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			body, err := c.List()
			if err != nil {
				return nil, err
			}
			return mcp.NewToolResultText(string(body)), nil
		},
	)

	s.AddTool(
		mcp.NewTool("article_languages",
			mcp.WithDescription("List all languages an article is available in across ZIM sources."),
			mcp.WithString("zim", mcp.Required(), mcp.Description("ZIM source name")),
			mcp.WithString("path", mcp.Required(), mcp.Description("Article path within the ZIM")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			zim, err := req.RequireString("zim")
			if err != nil {
				return nil, err
			}
			path, err := req.RequireString("path")
			if err != nil {
				return nil, err
			}
			body, err := c.ArticleLanguages(zim, path)
			if err != nil {
				return nil, err
			}
			return mcp.NewToolResultText(string(body)), nil
		},
	)

	s.AddTool(
		mcp.NewTool("snippet",
			mcp.WithDescription("Get a short text snippet/preview of a ZIM article."),
			mcp.WithString("zim", mcp.Required(), mcp.Description("ZIM source name")),
			mcp.WithString("path", mcp.Required(), mcp.Description("Article path within the ZIM")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			zim, err := req.RequireString("zim")
			if err != nil {
				return nil, err
			}
			path, err := req.RequireString("path")
			if err != nil {
				return nil, err
			}
			body, err := c.Snippet(zim, path)
			if err != nil {
				return nil, err
			}
			return mcp.NewToolResultText(string(body)), nil
		},
	)

	s.AddTool(
		mcp.NewTool("random",
			mcp.WithDescription("Get a random article from a ZIM knowledge base."),
			mcp.WithString("zim", mcp.Required(), mcp.Description("ZIM source name")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			zim, err := req.RequireString("zim")
			if err != nil {
				return nil, err
			}
			body, err := c.Random(zim)
			if err != nil {
				return nil, err
			}
			return mcp.NewToolResultText(string(body)), nil
		},
	)

	s.AddTool(
		mcp.NewTool("resolve",
			mcp.WithDescription("Resolve one or more external URLs to their ZIM article paths. Use 'url' for a single URL or 'urls' (comma-separated) for batch resolution."),
			mcp.WithString("url", mcp.Description("Single external URL to resolve")),
			mcp.WithString("urls", mcp.Description("Comma-separated list of URLs for batch resolution")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			single := req.GetString("url", "")
			multi := req.GetString("urls", "")
			if single == "" && multi == "" {
				return nil, fmt.Errorf("provide 'url' for single resolution or 'urls' for batch")
			}
			if multi != "" {
				parts := strings.Split(multi, ",")
				for i, p := range parts {
					parts[i] = strings.TrimSpace(p)
				}
				body, err := c.ResolveBatch(parts)
				if err != nil {
					return nil, err
				}
				return mcp.NewToolResultText(string(body)), nil
			}
			body, err := c.Resolve(single)
			if err != nil {
				return nil, err
			}
			return mcp.NewToolResultText(string(body)), nil
		},
	)

	s.AddTool(
		mcp.NewTool("health",
			mcp.WithDescription("Check Zimi API health and version information."),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			body, err := c.Health()
			if err != nil {
				return nil, err
			}
			return mcp.NewToolResultText(string(body)), nil
		},
	)
}
