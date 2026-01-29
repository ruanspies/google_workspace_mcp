package slides

import (
	"context"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/taylorwilsdon/google-workspace-mcp-go/pkg/auth"
	"google.golang.org/api/option"
	"google.golang.org/api/slides/v1"
)

func Register(s *mcp.Server, authenticator *auth.Authenticator) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "create_presentation",
		Description: "Create a new Google Slides presentation.",
	}, CreatePresentation(authenticator))

	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_presentation",
		Description: "Get details about a Google Slides presentation.",
	}, GetPresentation(authenticator))
}

func NewToolResultText(text string) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: text},
		},
	}
}

type CreatePresentationInput struct {
	UserGoogleEmail string `json:"user_google_email" jsonschema:"The user's Google email address. Required."`
	Title           string `json:"title,omitempty" jsonschema:"The title for the new presentation. Defaults to 'Untitled Presentation'."`
}

func CreatePresentation(authenticator *auth.Authenticator) func(context.Context, *mcp.CallToolRequest, CreatePresentationInput) (*mcp.CallToolResult, struct{}, error) {
	return func(ctx context.Context, req *mcp.CallToolRequest, args CreatePresentationInput) (*mcp.CallToolResult, struct{}, error) {
		client, err := authenticator.GetClient(ctx, args.UserGoogleEmail)
		if err != nil {
			if err.Error() == "authentication required" {
				msg := authenticator.StartAuthFlow("Google Slides", args.UserGoogleEmail)
				return NewToolResultText(msg), struct{}{}, nil
			}
			return nil, struct{}{}, err
		}

		srv, err := slides.NewService(ctx, option.WithHTTPClient(client))
		if err != nil {
			return nil, struct{}{}, err
		}

		title := args.Title
		if title == "" {
			title = "Untitled Presentation"
		}

		p := &slides.Presentation{
			Title: title,
		}

		created, err := srv.Presentations.Create(p).Do()
		if err != nil {
			return nil, struct{}{}, err
		}

		presentationURL := fmt.Sprintf("https://docs.google.com/presentation/d/%s/edit", created.PresentationId)

		msg := fmt.Sprintf("Presentation Created Successfully for %s:\n"+
			"- Title: %s\n"+
			"- Presentation ID: %s\n"+
			"- URL: %s\n",
			args.UserGoogleEmail, created.Title, created.PresentationId, presentationURL)

		return NewToolResultText(msg), struct{}{}, nil
	}
}

type GetPresentationInput struct {
	UserGoogleEmail string `json:"user_google_email" jsonschema:"The user's Google email address. Required."`
	PresentationID  string `json:"presentation_id" jsonschema:"The ID of the presentation to retrieve."`
}

func GetPresentation(authenticator *auth.Authenticator) func(context.Context, *mcp.CallToolRequest, GetPresentationInput) (*mcp.CallToolResult, struct{}, error) {
	return func(ctx context.Context, req *mcp.CallToolRequest, args GetPresentationInput) (*mcp.CallToolResult, struct{}, error) {
		client, err := authenticator.GetClient(ctx, args.UserGoogleEmail)
		if err != nil {
			if err.Error() == "authentication required" {
				msg := authenticator.StartAuthFlow("Google Slides", args.UserGoogleEmail)
				return NewToolResultText(msg), struct{}{}, nil
			}
			return nil, struct{}{}, err
		}

		srv, err := slides.NewService(ctx, option.WithHTTPClient(client))
		if err != nil {
			return nil, struct{}{}, err
		}

		p, err := srv.Presentations.Get(args.PresentationID).Do()
		if err != nil {
			return nil, struct{}{}, err
		}

		var sb strings.Builder
		sb.WriteString(fmt.Sprintf("Presentation Details for %s:\n", args.UserGoogleEmail))
		sb.WriteString(fmt.Sprintf("- Title: %s\n", p.Title))
		sb.WriteString(fmt.Sprintf("- Presentation ID: %s\n", p.PresentationId))
		sb.WriteString(fmt.Sprintf("- URL: https://docs.google.com/presentation/d/%s/edit\n", p.PresentationId))
		sb.WriteString(fmt.Sprintf("- Total Slides: %d\n", len(p.Slides)))

		if p.PageSize != nil {
			width := "Unknown"
			height := "Unknown"
			unit := ""
			if p.PageSize.Width != nil {
				width = fmt.Sprintf("%g", p.PageSize.Width.Magnitude)
				unit = p.PageSize.Width.Unit
			}
			if p.PageSize.Height != nil {
				height = fmt.Sprintf("%g", p.PageSize.Height.Magnitude)
			}
			sb.WriteString(fmt.Sprintf("- Page Size: %s x %s %s\n", width, height, unit))
		}

		sb.WriteString("\nSlides Breakdown:\n")
		if len(p.Slides) == 0 {
			sb.WriteString("  No slides found")
		} else {
			for i, slide := range p.Slides {
				sb.WriteString(fmt.Sprintf("  Slide %d: ID %s, %d element(s)\n", i+1, slide.ObjectId, len(slide.PageElements)))
			}
		}

		return NewToolResultText(sb.String()), struct{}{}, nil
	}
}
