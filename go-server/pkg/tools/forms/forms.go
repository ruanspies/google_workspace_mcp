package forms

import (
	"context"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/taylorwilsdon/google-workspace-mcp-go/pkg/auth"
	"google.golang.org/api/forms/v1"
	"google.golang.org/api/option"
)

func Register(s *mcp.Server, authenticator *auth.Authenticator) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "create_form",
		Description: "Create a new form using the title given in the provided form message in the request.",
	}, CreateForm(authenticator))

	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_form",
		Description: "Get a form.",
	}, GetForm(authenticator))
}

func NewToolResultText(text string) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: text},
		},
	}
}

type CreateFormInput struct {
	UserGoogleEmail string `json:"user_google_email" jsonschema:"The user's Google email address. Required."`
	Title           string `json:"title" jsonschema:"The title of the form."`
	Description     string `json:"description,omitempty" jsonschema:"The description of the form."`
	DocumentTitle   string `json:"document_title,omitempty" jsonschema:"The document title (shown in browser tab)."`
}

func CreateForm(authenticator *auth.Authenticator) func(context.Context, *mcp.CallToolRequest, CreateFormInput) (*mcp.CallToolResult, struct{}, error) {
	return func(ctx context.Context, req *mcp.CallToolRequest, args CreateFormInput) (*mcp.CallToolResult, struct{}, error) {
		client, err := authenticator.GetClient(ctx, args.UserGoogleEmail)
		if err != nil {
			if err.Error() == "authentication required" {
				msg := authenticator.StartAuthFlow("Google Forms", args.UserGoogleEmail)
				return NewToolResultText(msg), struct{}{}, nil
			}
			return nil, struct{}{}, err
		}

		srv, err := forms.NewService(ctx, option.WithHTTPClient(client))
		if err != nil {
			return nil, struct{}{}, err
		}

		formInfo := &forms.Info{
			Title: args.Title,
		}
		if args.Description != "" {
			formInfo.Description = args.Description
		}
		if args.DocumentTitle != "" {
			formInfo.DocumentTitle = args.DocumentTitle
		}

		formBody := &forms.Form{
			Info: formInfo,
		}

		created, err := srv.Forms.Create(formBody).Do()
		if err != nil {
			return nil, struct{}{}, err
		}

		editURL := fmt.Sprintf("https://docs.google.com/forms/d/%s/edit", created.FormId)
		responderURL := created.ResponderUri
		if responderURL == "" {
			responderURL = fmt.Sprintf("https://docs.google.com/forms/d/%s/viewform", created.FormId)
		}

		msg := fmt.Sprintf("Successfully created form '%s' for %s.\nForm ID: %s\nEdit URL: %s\nResponder URL: %s",
			created.Info.Title, args.UserGoogleEmail, created.FormId, editURL, responderURL)

		return NewToolResultText(msg), struct{}{}, nil
	}
}

type GetFormInput struct {
	UserGoogleEmail string `json:"user_google_email" jsonschema:"The user's Google email address. Required."`
	FormID          string `json:"form_id" jsonschema:"The ID of the form to retrieve."`
}

func GetForm(authenticator *auth.Authenticator) func(context.Context, *mcp.CallToolRequest, GetFormInput) (*mcp.CallToolResult, struct{}, error) {
	return func(ctx context.Context, req *mcp.CallToolRequest, args GetFormInput) (*mcp.CallToolResult, struct{}, error) {
		client, err := authenticator.GetClient(ctx, args.UserGoogleEmail)
		if err != nil {
			if err.Error() == "authentication required" {
				msg := authenticator.StartAuthFlow("Google Forms", args.UserGoogleEmail)
				return NewToolResultText(msg), struct{}{}, nil
			}
			return nil, struct{}{}, err
		}

		srv, err := forms.NewService(ctx, option.WithHTTPClient(client))
		if err != nil {
			return nil, struct{}{}, err
		}

		form, err := srv.Forms.Get(args.FormID).Do()
		if err != nil {
			return nil, struct{}{}, err
		}

		var sb strings.Builder
		sb.WriteString(fmt.Sprintf("Form Details for %s:\n", args.UserGoogleEmail))
		sb.WriteString(fmt.Sprintf("- Title: %q\n", form.Info.Title))
		sb.WriteString(fmt.Sprintf("- Description: %q\n", form.Info.Description))
		sb.WriteString(fmt.Sprintf("- Document Title: %q\n", form.Info.DocumentTitle))
		sb.WriteString(fmt.Sprintf("- Form ID: %s\n", form.FormId))
		sb.WriteString(fmt.Sprintf("- Edit URL: https://docs.google.com/forms/d/%s/edit\n", form.FormId))
		sb.WriteString(fmt.Sprintf("- Responder URL: %s\n", form.ResponderUri))
		sb.WriteString(fmt.Sprintf("- Questions (%d total):\n", len(form.Items)))

		if len(form.Items) == 0 {
			sb.WriteString("  No questions found")
		} else {
			for i, item := range form.Items {
				reqText := ""
				if item.QuestionItem != nil && item.QuestionItem.Question.Required {
					reqText = " (Required)"
				}
				title := item.Title
				if title == "" {
					title = fmt.Sprintf("Question %d", i+1)
				}
				sb.WriteString(fmt.Sprintf("  %d. %s%s\n", i+1, title, reqText))
			}
		}

		return NewToolResultText(sb.String()), struct{}{}, nil
	}
}
