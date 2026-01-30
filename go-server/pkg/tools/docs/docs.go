package docs

import (
	"context"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/taylorwilsdon/google-workspace-mcp-go/pkg/auth"
	"google.golang.org/api/docs/v1"
	"google.golang.org/api/drive/v3"
	"google.golang.org/api/option"
)

func Register(s *mcp.Server, authenticator *auth.Authenticator) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_doc_content",
		Description: "Retrieves content of a Google Doc.",
	}, GetDocContent(authenticator))

	mcp.AddTool(s, &mcp.Tool{
		Name:        "create_doc",
		Description: "Creates a new Google Doc and optionally inserts initial content.",
	}, CreateDoc(authenticator))

	mcp.AddTool(s, &mcp.Tool{
		Name:        "modify_doc_text",
		Description: "Modifies text in a Google Doc - can insert/replace text.",
	}, ModifyDocText(authenticator))

	mcp.AddTool(s, &mcp.Tool{
		Name:        "insert_doc_elements",
		Description: "Inserts structural elements like tables or page breaks into a Google Doc.",
	}, InsertDocElements(authenticator))

	mcp.AddTool(s, &mcp.Tool{
		Name:        "find_and_replace_doc",
		Description: "Finds and replaces text throughout a Google Doc.",
	}, FindAndReplaceDoc(authenticator))
}

func NewToolResultText(text string) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: text},
		},
	}
}

type GetDocContentInput struct {
	UserGoogleEmail string `json:"user_google_email" jsonschema:"The user's Google email address. Required."`
	DocumentID      string `json:"document_id" jsonschema:"Google Doc ID."`
}

func GetDocContent(authenticator *auth.Authenticator) func(context.Context, *mcp.CallToolRequest, GetDocContentInput) (*mcp.CallToolResult, struct{}, error) {
	return func(ctx context.Context, req *mcp.CallToolRequest, args GetDocContentInput) (*mcp.CallToolResult, struct{}, error) {
		client, err := authenticator.GetClient(ctx, args.UserGoogleEmail)
		if err != nil {
			if err.Error() == "authentication required" {
				msg := authenticator.StartAuthFlow("Google Docs", args.UserGoogleEmail)
				return NewToolResultText(msg), struct{}{}, nil
			}
			return nil, struct{}{}, err
		}

		// Check file type with Drive API
		driveSrv, err := drive.NewService(ctx, option.WithHTTPClient(client))
		if err != nil {
			return nil, struct{}{}, err
		}

		f, err := driveSrv.Files.Get(args.DocumentID).Fields("id, name, mimeType, webViewLink").Do()
		if err != nil {
			return nil, struct{}{}, err
		}

		if f.MimeType != "application/vnd.google-apps.document" {
			return nil, struct{}{}, fmt.Errorf("file is not a Google Doc (mimeType: %s). Use get_drive_file_content for other file types", f.MimeType)
		}

		docsSrv, err := docs.NewService(ctx, option.WithHTTPClient(client))
		if err != nil {
			return nil, struct{}{}, err
		}

		doc, err := docsSrv.Documents.Get(args.DocumentID).Do()
		if err != nil {
			return nil, struct{}{}, err
		}

		content := extractText(doc.Body.Content)

		header := fmt.Sprintf("File: %q (ID: %s)\nLink: %s\n\n--- CONTENT ---\n", f.Name, f.Id, f.WebViewLink)
		return NewToolResultText(header + content), struct{}{}, nil
	}
}

func extractText(elements []*docs.StructuralElement) string {
	var sb strings.Builder
	for _, el := range elements {
		if el.Paragraph != nil {
			for _, elem := range el.Paragraph.Elements {
				if elem.TextRun != nil {
					sb.WriteString(elem.TextRun.Content)
				}
			}
		} else if el.Table != nil {
			for _, row := range el.Table.TableRows {
				for _, cell := range row.TableCells {
					sb.WriteString(extractText(cell.Content))
					sb.WriteString("\t")
				}
				sb.WriteString("\n")
			}
		}
	}
	return sb.String()
}

type CreateDocInput struct {
	UserGoogleEmail string `json:"user_google_email" jsonschema:"The user's Google email address. Required."`
	Title           string `json:"title" jsonschema:"Title of the new document."`
	Content         string `json:"content,omitempty" jsonschema:"Initial content."`
}

func CreateDoc(authenticator *auth.Authenticator) func(context.Context, *mcp.CallToolRequest, CreateDocInput) (*mcp.CallToolResult, struct{}, error) {
	return func(ctx context.Context, req *mcp.CallToolRequest, args CreateDocInput) (*mcp.CallToolResult, struct{}, error) {
		client, err := authenticator.GetClient(ctx, args.UserGoogleEmail)
		if err != nil {
			if err.Error() == "authentication required" {
				msg := authenticator.StartAuthFlow("Google Docs", args.UserGoogleEmail)
				return NewToolResultText(msg), struct{}{}, nil
			}
			return nil, struct{}{}, err
		}

		docsSrv, err := docs.NewService(ctx, option.WithHTTPClient(client))
		if err != nil {
			return nil, struct{}{}, err
		}

		doc := &docs.Document{
			Title: args.Title,
		}

		created, err := docsSrv.Documents.Create(doc).Do()
		if err != nil {
			return nil, struct{}{}, err
		}

		if args.Content != "" {
			reqs := []*docs.Request{
				{
					InsertText: &docs.InsertTextRequest{
						Text: args.Content,
						Location: &docs.Location{
							Index: 1,
						},
					},
				},
			}
			_, err = docsSrv.Documents.BatchUpdate(created.DocumentId, &docs.BatchUpdateDocumentRequest{Requests: reqs}).Do()
			if err != nil {
				return nil, struct{}{}, err
			}
		}

		link := fmt.Sprintf("https://docs.google.com/document/d/%s/edit", created.DocumentId)
		msg := fmt.Sprintf("Created Google Doc '%s' (ID: %s) for %s. Link: %s", args.Title, created.DocumentId, args.UserGoogleEmail, link)
		return NewToolResultText(msg), struct{}{}, nil
	}
}

type ModifyDocTextInput struct {
	UserGoogleEmail string `json:"user_google_email" jsonschema:"The user's Google email address. Required."`
	DocumentID      string `json:"document_id" jsonschema:"ID of the document to update."`
	StartIndex      int64  `json:"start_index" jsonschema:"Start position for operation (0-based)."`
	EndIndex        int64  `json:"end_index,omitempty" jsonschema:"End position for replacement (optional)."`
	Text            string `json:"text" jsonschema:"New text to insert or replace with."`
}

func ModifyDocText(authenticator *auth.Authenticator) func(context.Context, *mcp.CallToolRequest, ModifyDocTextInput) (*mcp.CallToolResult, struct{}, error) {
	return func(ctx context.Context, req *mcp.CallToolRequest, args ModifyDocTextInput) (*mcp.CallToolResult, struct{}, error) {
		client, err := authenticator.GetClient(ctx, args.UserGoogleEmail)
		if err != nil {
			if err.Error() == "authentication required" {
				msg := authenticator.StartAuthFlow("Google Docs", args.UserGoogleEmail)
				return NewToolResultText(msg), struct{}{}, nil
			}
			return nil, struct{}{}, err
		}

		docsSrv, err := docs.NewService(ctx, option.WithHTTPClient(client))
		if err != nil {
			return nil, struct{}{}, err
		}

		var requests []*docs.Request

		if args.EndIndex > args.StartIndex {
			// Replace
			if args.StartIndex == 0 {
				// Insert at 1, delete original
				requests = append(requests, &docs.Request{
					InsertText: &docs.InsertTextRequest{
						Text: args.Text,
						Location: &docs.Location{Index: 1},
					},
				})
				requests = append(requests, &docs.Request{
					DeleteContentRange: &docs.DeleteContentRangeRequest{
						Range: &docs.Range{
							StartIndex: 1 + int64(len(args.Text)),
							EndIndex:   args.EndIndex + int64(len(args.Text)),
						},
					},
				})
			} else {
				requests = append(requests, &docs.Request{
					DeleteContentRange: &docs.DeleteContentRangeRequest{
						Range: &docs.Range{
							StartIndex: args.StartIndex,
							EndIndex:   args.EndIndex,
						},
					},
				})
				requests = append(requests, &docs.Request{
					InsertText: &docs.InsertTextRequest{
						Text: args.Text,
						Location: &docs.Location{Index: args.StartIndex},
					},
				})
			}
		} else {
			// Insert
			idx := args.StartIndex
			if idx == 0 {
				idx = 1
			}
			requests = append(requests, &docs.Request{
				InsertText: &docs.InsertTextRequest{
					Text: args.Text,
					Location: &docs.Location{Index: idx},
				},
			})
		}

		_, err = docsSrv.Documents.BatchUpdate(args.DocumentID, &docs.BatchUpdateDocumentRequest{Requests: requests}).Do()
		if err != nil {
			return nil, struct{}{}, err
		}

		link := fmt.Sprintf("https://docs.google.com/document/d/%s/edit", args.DocumentID)
		return NewToolResultText(fmt.Sprintf("Modified document %s. Link: %s", args.DocumentID, link)), struct{}{}, nil
	}
}

type InsertDocElementsInput struct {
	UserGoogleEmail string `json:"user_google_email" jsonschema:"The user's Google email address. Required."`
	DocumentID      string `json:"document_id" jsonschema:"ID of the document to update."`
	ElementType     string `json:"element_type" jsonschema:"Type of element to insert ('page_break')."`
	Index           int64  `json:"index" jsonschema:"Position to insert element (0-based)."`
}

func InsertDocElements(authenticator *auth.Authenticator) func(context.Context, *mcp.CallToolRequest, InsertDocElementsInput) (*mcp.CallToolResult, struct{}, error) {
	return func(ctx context.Context, req *mcp.CallToolRequest, args InsertDocElementsInput) (*mcp.CallToolResult, struct{}, error) {
		client, err := authenticator.GetClient(ctx, args.UserGoogleEmail)
		if err != nil {
			if err.Error() == "authentication required" {
				msg := authenticator.StartAuthFlow("Google Docs", args.UserGoogleEmail)
				return NewToolResultText(msg), struct{}{}, nil
			}
			return nil, struct{}{}, err
		}

		docsSrv, err := docs.NewService(ctx, option.WithHTTPClient(client))
		if err != nil {
			return nil, struct{}{}, err
		}

		idx := args.Index
		if idx == 0 {
			idx = 1
		}

		var requests []*docs.Request
		if args.ElementType == "page_break" {
			requests = append(requests, &docs.Request{
				InsertPageBreak: &docs.InsertPageBreakRequest{
					Location: &docs.Location{Index: idx},
				},
			})
		} else {
			return nil, struct{}{}, fmt.Errorf("unsupported element type: %s", args.ElementType)
		}

		_, err = docsSrv.Documents.BatchUpdate(args.DocumentID, &docs.BatchUpdateDocumentRequest{Requests: requests}).Do()
		if err != nil {
			return nil, struct{}{}, err
		}

		return NewToolResultText(fmt.Sprintf("Inserted %s at index %d.", args.ElementType, idx)), struct{}{}, nil
	}
}

type FindAndReplaceDocInput struct {
	UserGoogleEmail string `json:"user_google_email" jsonschema:"The user's Google email address. Required."`
	DocumentID      string `json:"document_id" jsonschema:"ID of the document to update."`
	FindText        string `json:"find_text" jsonschema:"Text to search for."`
	ReplaceText     string `json:"replace_text" jsonschema:"Text to replace with."`
}

func FindAndReplaceDoc(authenticator *auth.Authenticator) func(context.Context, *mcp.CallToolRequest, FindAndReplaceDocInput) (*mcp.CallToolResult, struct{}, error) {
	return func(ctx context.Context, req *mcp.CallToolRequest, args FindAndReplaceDocInput) (*mcp.CallToolResult, struct{}, error) {
		client, err := authenticator.GetClient(ctx, args.UserGoogleEmail)
		if err != nil {
			if err.Error() == "authentication required" {
				msg := authenticator.StartAuthFlow("Google Docs", args.UserGoogleEmail)
				return NewToolResultText(msg), struct{}{}, nil
			}
			return nil, struct{}{}, err
		}

		docsSrv, err := docs.NewService(ctx, option.WithHTTPClient(client))
		if err != nil {
			return nil, struct{}{}, err
		}

		requests := []*docs.Request{
			{
				ReplaceAllText: &docs.ReplaceAllTextRequest{
					ContainsText: &docs.SubstringMatchCriteria{
						Text:      args.FindText,
						MatchCase: true,
					},
					ReplaceText: args.ReplaceText,
				},
			},
		}

		resp, err := docsSrv.Documents.BatchUpdate(args.DocumentID, &docs.BatchUpdateDocumentRequest{Requests: requests}).Do()
		if err != nil {
			return nil, struct{}{}, err
		}

		count := int64(0)
		if len(resp.Replies) > 0 && resp.Replies[0].ReplaceAllText != nil {
			count = resp.Replies[0].ReplaceAllText.OccurrencesChanged
		}

		return NewToolResultText(fmt.Sprintf("Replaced %d occurrences of '%s' with '%s'.", count, args.FindText, args.ReplaceText)), struct{}{}, nil
	}
}
