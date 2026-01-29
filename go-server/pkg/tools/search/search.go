package search

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/taylorwilsdon/google-workspace-mcp-go/pkg/auth"
	"google.golang.org/api/customsearch/v1"
	"google.golang.org/api/option"
)

func Register(s *mcp.Server, authenticator *auth.Authenticator) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "search_custom",
		Description: "Performs a search using Google Custom Search JSON API.",
	}, SearchCustom(authenticator))
}

func NewToolResultText(text string) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: text},
		},
	}
}

type SearchCustomInput struct {
	UserGoogleEmail string `json:"user_google_email" jsonschema:"The user's Google email address. Required."`
	Query           string `json:"q" jsonschema:"The search query. Required."`
	Num             int    `json:"num,omitempty" jsonschema:"Number of results to return (1-10). Defaults to 10."`
	Start           int    `json:"start,omitempty" jsonschema:"The index of the first result to return (1-based). Defaults to 1."`
}

func SearchCustom(authenticator *auth.Authenticator) func(context.Context, *mcp.CallToolRequest, SearchCustomInput) (*mcp.CallToolResult, struct{}, error) {
	return func(ctx context.Context, req *mcp.CallToolRequest, args SearchCustomInput) (*mcp.CallToolResult, struct{}, error) {
		client, err := authenticator.GetClient(ctx, args.UserGoogleEmail)
		if err != nil {
			if err.Error() == "authentication required" {
				msg := authenticator.StartAuthFlow("Google Custom Search", args.UserGoogleEmail)
				return NewToolResultText(msg), struct{}{}, nil
			}
			return nil, struct{}{}, err
		}

		apiKey := os.Getenv("GOOGLE_PSE_API_KEY")
		if apiKey == "" {
			return nil, struct{}{}, fmt.Errorf("GOOGLE_PSE_API_KEY environment variable not set")
		}

		cx := os.Getenv("GOOGLE_PSE_ENGINE_ID")
		if cx == "" {
			return nil, struct{}{}, fmt.Errorf("GOOGLE_PSE_ENGINE_ID environment variable not set")
		}

		// Note: customsearch API often uses API key directly, not necessarily OAuth user context,
		// but the tool requires user_google_email for consistency and potential quota attribution.
		// However, standard Google API client usage in Go with `option.WithAPIKey` is common for this.
		// If we use the authenticated client, it will attach the Bearer token.
		// We'll use the authenticated client + API key.

		srv, err := customsearch.NewService(ctx, option.WithHTTPClient(client), option.WithAPIKey(apiKey))
		if err != nil {
			return nil, struct{}{}, err
		}

		num := int64(10)
		if args.Num > 0 {
			num = int64(args.Num)
		}

		start := int64(1)
		if args.Start > 0 {
			start = int64(args.Start)
		}

		resp, err := srv.Cse.List().Cx(cx).Q(args.Query).Num(num).Start(start).Do()
		if err != nil {
			return nil, struct{}{}, err
		}

		var sb strings.Builder
		sb.WriteString(fmt.Sprintf("Search Results for %s:\n", args.UserGoogleEmail))
		sb.WriteString(fmt.Sprintf("- Query: %q\n", args.Query))

		if resp.SearchInformation != nil {
			sb.WriteString(fmt.Sprintf("- Total Results: %s\n", resp.SearchInformation.TotalResults))
			sb.WriteString(fmt.Sprintf("- Search Time: %.3f seconds\n", resp.SearchInformation.SearchTime))
		}

		sb.WriteString(fmt.Sprintf("- Results Returned: %d\n\n", len(resp.Items)))

		if len(resp.Items) == 0 {
			sb.WriteString("No results found.")
		} else {
			sb.WriteString("Results:\n")
			for i, item := range resp.Items {
				snippet := strings.ReplaceAll(item.Snippet, "\n", " ")
				sb.WriteString(fmt.Sprintf("\n%d. %s\n", int(start)+i, item.Title))
				sb.WriteString(fmt.Sprintf("   URL: %s\n", item.Link))
				sb.WriteString(fmt.Sprintf("   Snippet: %s\n", snippet))
			}
		}

		return NewToolResultText(sb.String()), struct{}{}, nil
	}
}
