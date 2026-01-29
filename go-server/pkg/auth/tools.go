package auth

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type StartGoogleAuthInput struct {
	UserGoogleEmail string `json:"user_google_email" jsonschema:"The user's Google email address. Required."`
}

func RegisterTools(s *mcp.Server, authenticator *Authenticator) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "start_google_auth",
		Description: "Manually initiate Google OAuth authentication flow.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args StartGoogleAuthInput) (*mcp.CallToolResult, struct{}, error) {
		msg := authenticator.StartAuthFlow("Google Workspace", args.UserGoogleEmail)
		return &mcp.CallToolResult{
			Content: []mcp.Content{&mcp.TextContent{Text: msg}},
		}, struct{}{}, nil
	})
}
