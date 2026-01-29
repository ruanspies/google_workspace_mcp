package appscript

import (
	"context"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/taylorwilsdon/google-workspace-mcp-go/pkg/auth"
	"google.golang.org/api/drive/v3"
	"google.golang.org/api/option"
	"google.golang.org/api/script/v1"
)

func Register(s *mcp.Server, authenticator *auth.Authenticator) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_script_projects",
		Description: "Lists Google Apps Script projects accessible to the user.",
	}, ListScriptProjects(authenticator))

	mcp.AddTool(s, &mcp.Tool{
		Name:        "create_script_project",
		Description: "Creates a new Apps Script project.",
	}, CreateScriptProject(authenticator))
}

func NewToolResultText(text string) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: text},
		},
	}
}

type ListScriptProjectsInput struct {
	UserGoogleEmail string `json:"user_google_email" jsonschema:"The user's Google email address. Required."`
	PageSize        int    `json:"page_size,omitempty" jsonschema:"Number of results per page. Defaults to 50."`
}

func ListScriptProjects(authenticator *auth.Authenticator) func(context.Context, *mcp.CallToolRequest, ListScriptProjectsInput) (*mcp.CallToolResult, struct{}, error) {
	return func(ctx context.Context, req *mcp.CallToolRequest, args ListScriptProjectsInput) (*mcp.CallToolResult, struct{}, error) {
		client, err := authenticator.GetClient(ctx, args.UserGoogleEmail)
		if err != nil {
			if err.Error() == "authentication required" {
				msg := authenticator.StartAuthFlow("Google Apps Script", args.UserGoogleEmail)
				return NewToolResultText(msg), struct{}{}, nil
			}
			return nil, struct{}{}, err
		}

		driveSrv, err := drive.NewService(ctx, option.WithHTTPClient(client))
		if err != nil {
			return nil, struct{}{}, err
		}

		pageSize := int64(50)
		if args.PageSize > 0 {
			pageSize = int64(args.PageSize)
		}

		q := "mimeType='application/vnd.google-apps.script' and trashed=false"
		resp, err := driveSrv.Files.List().Q(q).PageSize(pageSize).
			Fields("nextPageToken, files(id, name, createdTime, modifiedTime)").
			OrderBy("modifiedTime desc").Do()
		if err != nil {
			return nil, struct{}{}, err
		}

		if len(resp.Files) == 0 {
			return NewToolResultText("No Apps Script projects found."), struct{}{}, nil
		}

		var sb strings.Builder
		sb.WriteString(fmt.Sprintf("Found %d Apps Script projects:\n", len(resp.Files)))
		for _, f := range resp.Files {
			sb.WriteString(fmt.Sprintf("- %s (ID: %s) Created: %s Modified: %s\n", f.Name, f.Id, f.CreatedTime, f.ModifiedTime))
		}

		return NewToolResultText(sb.String()), struct{}{}, nil
	}
}

type CreateScriptProjectInput struct {
	UserGoogleEmail string `json:"user_google_email" jsonschema:"The user's Google email address. Required."`
	Title           string `json:"title" jsonschema:"Project title."`
	ParentID        string `json:"parent_id,omitempty" jsonschema:"Optional Drive folder ID or bound container ID."`
}

func CreateScriptProject(authenticator *auth.Authenticator) func(context.Context, *mcp.CallToolRequest, CreateScriptProjectInput) (*mcp.CallToolResult, struct{}, error) {
	return func(ctx context.Context, req *mcp.CallToolRequest, args CreateScriptProjectInput) (*mcp.CallToolResult, struct{}, error) {
		client, err := authenticator.GetClient(ctx, args.UserGoogleEmail)
		if err != nil {
			if err.Error() == "authentication required" {
				msg := authenticator.StartAuthFlow("Google Apps Script", args.UserGoogleEmail)
				return NewToolResultText(msg), struct{}{}, nil
			}
			return nil, struct{}{}, err
		}

		scriptSrv, err := script.NewService(ctx, option.WithHTTPClient(client))
		if err != nil {
			return nil, struct{}{}, err
		}

		reqBody := &script.CreateProjectRequest{
			Title: args.Title,
		}
		if args.ParentID != "" {
			reqBody.ParentId = args.ParentID
		}

		project, err := scriptSrv.Projects.Create(reqBody).Do()
		if err != nil {
			return nil, struct{}{}, err
		}

		editURL := fmt.Sprintf("https://script.google.com/d/%s/edit", project.ScriptId)
		msg := fmt.Sprintf("Created Apps Script project: %s\nScript ID: %s\nEdit URL: %s", args.Title, project.ScriptId, editURL)

		return NewToolResultText(msg), struct{}{}, nil
	}
}
