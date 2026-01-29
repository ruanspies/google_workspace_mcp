package gmail

import (
	"context"
	"encoding/base64"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/taylorwilsdon/google-workspace-mcp-go/pkg/auth"
	"google.golang.org/api/gmail/v1"
	"google.golang.org/api/option"
)

func Register(s *mcp.Server, authenticator *auth.Authenticator) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "search_gmail_messages",
		Description: "Searches messages in a user's Gmail account based on a query.",
	}, SearchGmailMessages(authenticator))

	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_gmail_message_content",
		Description: "Retrieves the full content of a specific Gmail message.",
	}, GetGmailMessageContent(authenticator))

	mcp.AddTool(s, &mcp.Tool{
		Name:        "send_gmail_message",
		Description: "Sends an email using the user's Gmail account.",
	}, SendGmailMessage(authenticator))

	mcp.AddTool(s, &mcp.Tool{
		Name:        "modify_gmail_message_labels",
		Description: "Adds or removes labels from a Gmail message.",
	}, ModifyGmailMessageLabels(authenticator))

	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_gmail_labels",
		Description: "Lists all labels in the user's Gmail account.",
	}, ListGmailLabels(authenticator))
}

func NewToolResultText(text string) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: text},
		},
	}
}

type SearchGmailMessagesInput struct {
	UserGoogleEmail string `json:"user_google_email" jsonschema:"The user's Google email address. Required."`
	Query           string `json:"query" jsonschema:"The search query. Supports standard Gmail search operators."`
	PageSize        int    `json:"page_size,omitempty" jsonschema:"The maximum number of messages to return. Defaults to 10."`
	PageToken       string `json:"page_token,omitempty" jsonschema:"Token for retrieving the next page of results."`
}

func SearchGmailMessages(authenticator *auth.Authenticator) func(context.Context, *mcp.CallToolRequest, SearchGmailMessagesInput) (*mcp.CallToolResult, struct{}, error) {
	return func(ctx context.Context, req *mcp.CallToolRequest, args SearchGmailMessagesInput) (*mcp.CallToolResult, struct{}, error) {
		client, err := authenticator.GetClient(ctx, args.UserGoogleEmail)
		if err != nil {
			if err.Error() == "authentication required" {
				msg := authenticator.StartAuthFlow("Gmail", args.UserGoogleEmail)
				return NewToolResultText(msg), struct{}{}, nil
			}
			return nil, struct{}{}, err
		}

		srv, err := gmail.NewService(ctx, option.WithHTTPClient(client))
		if err != nil {
			return nil, struct{}{}, err
		}

		pageSize := int64(10)
		if args.PageSize > 0 {
			pageSize = int64(args.PageSize)
		}

		call := srv.Users.Messages.List("me").Q(args.Query).MaxResults(pageSize)
		if args.PageToken != "" {
			call.PageToken(args.PageToken)
		}

		resp, err := call.Do()
		if err != nil {
			return nil, struct{}{}, err
		}

		if len(resp.Messages) == 0 {
			return NewToolResultText(fmt.Sprintf("No messages found for query: '%s'", args.Query)), struct{}{}, nil
		}

		var sb strings.Builder
		sb.WriteString(fmt.Sprintf("Found %d messages matching '%s':\n\n", len(resp.Messages), args.Query))
		sb.WriteString("📧 MESSAGES:\n")

		for i, msg := range resp.Messages {
			sb.WriteString(fmt.Sprintf("  %d. Message ID: %s\n", i+1, msg.Id))
			sb.WriteString(fmt.Sprintf("     Web Link: https://mail.google.com/mail/u/0/#all/%s\n", msg.Id))
			sb.WriteString(fmt.Sprintf("     Thread ID: %s\n", msg.ThreadId))
			sb.WriteString(fmt.Sprintf("     Thread Link: https://mail.google.com/mail/u/0/#all/%s\n\n", msg.ThreadId))
		}

		sb.WriteString("💡 USAGE:\n")
		sb.WriteString("  • Pass the Message IDs to get_gmail_message_content()\n")

		if resp.NextPageToken != "" {
			sb.WriteString(fmt.Sprintf("\n📄 PAGINATION: To get the next page, call search_gmail_messages again with page_token='%s'", resp.NextPageToken))
		}

		return NewToolResultText(sb.String()), struct{}{}, nil
	}
}

type GetGmailMessageContentInput struct {
	UserGoogleEmail string `json:"user_google_email" jsonschema:"The user's Google email address. Required."`
	MessageID       string `json:"message_id" jsonschema:"The unique ID of the Gmail message to retrieve."`
}

func GetGmailMessageContent(authenticator *auth.Authenticator) func(context.Context, *mcp.CallToolRequest, GetGmailMessageContentInput) (*mcp.CallToolResult, struct{}, error) {
	return func(ctx context.Context, req *mcp.CallToolRequest, args GetGmailMessageContentInput) (*mcp.CallToolResult, struct{}, error) {
		client, err := authenticator.GetClient(ctx, args.UserGoogleEmail)
		if err != nil {
			if err.Error() == "authentication required" {
				msg := authenticator.StartAuthFlow("Gmail", args.UserGoogleEmail)
				return NewToolResultText(msg), struct{}{}, nil
			}
			return nil, struct{}{}, err
		}

		srv, err := gmail.NewService(ctx, option.WithHTTPClient(client))
		if err != nil {
			return nil, struct{}{}, err
		}

		msg, err := srv.Users.Messages.Get("me", args.MessageID).Format("full").Do()
		if err != nil {
			return nil, struct{}{}, err
		}

		headers := make(map[string]string)
		for _, h := range msg.Payload.Headers {
			headers[h.Name] = h.Value
		}

		var sb strings.Builder
		sb.WriteString(fmt.Sprintf("Subject: %s\n", headers["Subject"]))
		sb.WriteString(fmt.Sprintf("From:    %s\n", headers["From"]))
		sb.WriteString(fmt.Sprintf("Date:    %s\n", headers["Date"]))

		if val, ok := headers["Message-ID"]; ok {
			sb.WriteString(fmt.Sprintf("Message-ID: %s\n", val))
		}
		if val, ok := headers["To"]; ok {
			sb.WriteString(fmt.Sprintf("To:      %s\n", val))
		}
		if val, ok := headers["Cc"]; ok {
			sb.WriteString(fmt.Sprintf("Cc:      %s\n", val))
		}

		body := extractBody(msg.Payload)
		sb.WriteString(fmt.Sprintf("\n--- BODY ---\n%s", body))

		return NewToolResultText(sb.String()), struct{}{}, nil
	}
}

func extractBody(payload *gmail.MessagePart) string {
	if payload == nil {
		return ""
	}

	var textBody, htmlBody string

	var traverse func(*gmail.MessagePart)
	traverse = func(part *gmail.MessagePart) {
		if part.MimeType == "text/plain" && textBody == "" {
			data, _ := base64.URLEncoding.DecodeString(part.Body.Data)
			textBody = string(data)
		} else if part.MimeType == "text/html" && htmlBody == "" {
			data, _ := base64.URLEncoding.DecodeString(part.Body.Data)
			htmlBody = string(data)
		}

		for _, p := range part.Parts {
			traverse(p)
		}
	}

	if payload.Body != nil && payload.Body.Data != "" {
		data, _ := base64.URLEncoding.DecodeString(payload.Body.Data)
		if payload.MimeType == "text/plain" {
			textBody = string(data)
		} else if payload.MimeType == "text/html" {
			htmlBody = string(data)
		}
	}

	traverse(payload)

	if textBody != "" {
		return textBody
	}
	// Simplified: return HTML if no text body (in real impl, we'd strip tags)
	return htmlBody
}

type SendGmailMessageInput struct {
	UserGoogleEmail string `json:"user_google_email" jsonschema:"The user's Google email address. Required."`
	To              string `json:"to" jsonschema:"Recipient email address."`
	Subject         string `json:"subject" jsonschema:"Email subject."`
	Body            string `json:"body" jsonschema:"Email body content."`
	Cc              string `json:"cc,omitempty" jsonschema:"Optional CC email address."`
	Bcc             string `json:"bcc,omitempty" jsonschema:"Optional BCC email address."`
}

func SendGmailMessage(authenticator *auth.Authenticator) func(context.Context, *mcp.CallToolRequest, SendGmailMessageInput) (*mcp.CallToolResult, struct{}, error) {
	return func(ctx context.Context, req *mcp.CallToolRequest, args SendGmailMessageInput) (*mcp.CallToolResult, struct{}, error) {
		client, err := authenticator.GetClient(ctx, args.UserGoogleEmail)
		if err != nil {
			if err.Error() == "authentication required" {
				msg := authenticator.StartAuthFlow("Gmail", args.UserGoogleEmail)
				return NewToolResultText(msg), struct{}{}, nil
			}
			return nil, struct{}{}, err
		}

		srv, err := gmail.NewService(ctx, option.WithHTTPClient(client))
		if err != nil {
			return nil, struct{}{}, err
		}

		msgStr := fmt.Sprintf("From: %s\r\n", args.UserGoogleEmail)
		msgStr += fmt.Sprintf("To: %s\r\n", args.To)
		if args.Cc != "" {
			msgStr += fmt.Sprintf("Cc: %s\r\n", args.Cc)
		}
		if args.Bcc != "" {
			msgStr += fmt.Sprintf("Bcc: %s\r\n", args.Bcc)
		}
		msgStr += fmt.Sprintf("Subject: %s\r\n", args.Subject)
		msgStr += "\r\n" + args.Body

		raw := base64.URLEncoding.EncodeToString([]byte(msgStr))

		gMsg := &gmail.Message{
			Raw: raw,
		}

		sent, err := srv.Users.Messages.Send("me", gMsg).Do()
		if err != nil {
			return nil, struct{}{}, err
		}

		return NewToolResultText(fmt.Sprintf("Email sent! Message ID: %s", sent.Id)), struct{}{}, nil
	}
}

type ModifyGmailMessageLabelsInput struct {
	UserGoogleEmail string   `json:"user_google_email" jsonschema:"The user's Google email address. Required."`
	MessageID       string   `json:"message_id" jsonschema:"The ID of the message to modify."`
	AddLabelIds     []string `json:"add_label_ids,omitempty" jsonschema:"Label IDs to add to the message."`
	RemoveLabelIds  []string `json:"remove_label_ids,omitempty" jsonschema:"Label IDs to remove from the message."`
}

func ModifyGmailMessageLabels(authenticator *auth.Authenticator) func(context.Context, *mcp.CallToolRequest, ModifyGmailMessageLabelsInput) (*mcp.CallToolResult, struct{}, error) {
	return func(ctx context.Context, req *mcp.CallToolRequest, args ModifyGmailMessageLabelsInput) (*mcp.CallToolResult, struct{}, error) {
		client, err := authenticator.GetClient(ctx, args.UserGoogleEmail)
		if err != nil {
			if err.Error() == "authentication required" {
				msg := authenticator.StartAuthFlow("Gmail", args.UserGoogleEmail)
				return NewToolResultText(msg), struct{}{}, nil
			}
			return nil, struct{}{}, err
		}

		srv, err := gmail.NewService(ctx, option.WithHTTPClient(client))
		if err != nil {
			return nil, struct{}{}, err
		}

		reqBody := &gmail.BatchModifyMessagesRequest{
			Ids: []string{args.MessageID},
			AddLabelIds: args.AddLabelIds,
			RemoveLabelIds: args.RemoveLabelIds,
		}

		err = srv.Users.Messages.BatchModify("me", reqBody).Do()
		if err != nil {
			return nil, struct{}{}, err
		}

		return NewToolResultText(fmt.Sprintf("Message labels updated successfully!\nMessage ID: %s", args.MessageID)), struct{}{}, nil
	}
}

type ListGmailLabelsInput struct {
	UserGoogleEmail string `json:"user_google_email" jsonschema:"The user's Google email address. Required."`
}

func ListGmailLabels(authenticator *auth.Authenticator) func(context.Context, *mcp.CallToolRequest, ListGmailLabelsInput) (*mcp.CallToolResult, struct{}, error) {
	return func(ctx context.Context, req *mcp.CallToolRequest, args ListGmailLabelsInput) (*mcp.CallToolResult, struct{}, error) {
		client, err := authenticator.GetClient(ctx, args.UserGoogleEmail)
		if err != nil {
			if err.Error() == "authentication required" {
				msg := authenticator.StartAuthFlow("Gmail", args.UserGoogleEmail)
				return NewToolResultText(msg), struct{}{}, nil
			}
			return nil, struct{}{}, err
		}

		srv, err := gmail.NewService(ctx, option.WithHTTPClient(client))
		if err != nil {
			return nil, struct{}{}, err
		}

		resp, err := srv.Users.Labels.List("me").Do()
		if err != nil {
			return nil, struct{}{}, err
		}

		if len(resp.Labels) == 0 {
			return NewToolResultText("No labels found."), struct{}{}, nil
		}

		var sb strings.Builder
		sb.WriteString(fmt.Sprintf("Found %d labels:\n\n", len(resp.Labels)))

		for _, label := range resp.Labels {
			sb.WriteString(fmt.Sprintf("  • %s (ID: %s, Type: %s)\n", label.Name, label.Id, label.Type))
		}

		return NewToolResultText(sb.String()), struct{}{}, nil
	}
}
