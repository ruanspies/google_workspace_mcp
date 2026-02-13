package chat

import (
	"context"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/taylorwilsdon/google-workspace-mcp-go/pkg/auth"
	"google.golang.org/api/chat/v1"
	"google.golang.org/api/option"
)

func Register(s *mcp.Server, authenticator *auth.Authenticator) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_spaces",
		Description: "Lists Google Chat spaces (rooms and direct messages) accessible to the user.",
	}, ListSpaces(authenticator))

	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_messages",
		Description: "Retrieves messages from a Google Chat space.",
	}, GetMessages(authenticator))

	mcp.AddTool(s, &mcp.Tool{
		Name:        "send_message",
		Description: "Sends a message to a Google Chat space.",
	}, SendMessage(authenticator))

	mcp.AddTool(s, &mcp.Tool{
		Name:        "search_messages",
		Description: "Searches for messages in Google Chat spaces by text content.",
	}, SearchMessages(authenticator))
}

func NewToolResultText(text string) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: text},
		},
	}
}

type ListSpacesInput struct {
	UserGoogleEmail string `json:"user_google_email" jsonschema:"The user's Google email address. Required."`
	PageSize        int    `json:"page_size,omitempty" jsonschema:"Maximum number of spaces to return. Defaults to 100."`
}

func ListSpaces(authenticator *auth.Authenticator) func(context.Context, *mcp.CallToolRequest, ListSpacesInput) (*mcp.CallToolResult, struct{}, error) {
	return func(ctx context.Context, req *mcp.CallToolRequest, args ListSpacesInput) (*mcp.CallToolResult, struct{}, error) {
		client, err := authenticator.GetClient(ctx, args.UserGoogleEmail)
		if err != nil {
			if err.Error() == "authentication required" {
				msg := authenticator.StartAuthFlow("Google Chat", args.UserGoogleEmail)
				return NewToolResultText(msg), struct{}{}, nil
			}
			return nil, struct{}{}, err
		}

		chatSrv, err := chat.NewService(ctx, option.WithHTTPClient(client))
		if err != nil {
			return nil, struct{}{}, err
		}

		pageSize := int64(100)
		if args.PageSize > 0 {
			pageSize = int64(args.PageSize)
		}

		resp, err := chatSrv.Spaces.List().PageSize(pageSize).Do()
		if err != nil {
			return nil, struct{}{}, err
		}

		if len(resp.Spaces) == 0 {
			return NewToolResultText("No Chat spaces found."), struct{}{}, nil
		}

		var sb strings.Builder
		sb.WriteString(fmt.Sprintf("Found %d Chat spaces:\n", len(resp.Spaces)))
		for _, space := range resp.Spaces {
			displayName := space.DisplayName
			if displayName == "" {
				displayName = "Unnamed Space"
			}
			sb.WriteString(fmt.Sprintf("- %s (ID: %s, Type: %s)\n", displayName, space.Name, space.SpaceType))
		}

		return NewToolResultText(sb.String()), struct{}{}, nil
	}
}

type GetMessagesInput struct {
	UserGoogleEmail string `json:"user_google_email" jsonschema:"The user's Google email address. Required."`
	SpaceID         string `json:"space_id" jsonschema:"The resource name of the space (e.g. spaces/AAAA...)."`
	PageSize        int    `json:"page_size,omitempty" jsonschema:"Maximum number of messages. Defaults to 50."`
}

func GetMessages(authenticator *auth.Authenticator) func(context.Context, *mcp.CallToolRequest, GetMessagesInput) (*mcp.CallToolResult, struct{}, error) {
	return func(ctx context.Context, req *mcp.CallToolRequest, args GetMessagesInput) (*mcp.CallToolResult, struct{}, error) {
		client, err := authenticator.GetClient(ctx, args.UserGoogleEmail)
		if err != nil {
			if err.Error() == "authentication required" {
				msg := authenticator.StartAuthFlow("Google Chat", args.UserGoogleEmail)
				return NewToolResultText(msg), struct{}{}, nil
			}
			return nil, struct{}{}, err
		}

		chatSrv, err := chat.NewService(ctx, option.WithHTTPClient(client))
		if err != nil {
			return nil, struct{}{}, err
		}

		pageSize := int64(50)
		if args.PageSize > 0 {
			pageSize = int64(args.PageSize)
		}

		// Get space name first
		space, err := chatSrv.Spaces.Get(args.SpaceID).Do()
		spaceName := "Unknown Space"
		if err == nil {
			spaceName = space.DisplayName
		}

		resp, err := chatSrv.Spaces.Messages.List(args.SpaceID).PageSize(pageSize).OrderBy("createTime desc").Do()
		if err != nil {
			return nil, struct{}{}, err
		}

		if len(resp.Messages) == 0 {
			return NewToolResultText(fmt.Sprintf("No messages found in space '%s' (ID: %s).", spaceName, args.SpaceID)), struct{}{}, nil
		}

		var sb strings.Builder
		sb.WriteString(fmt.Sprintf("Messages from '%s' (ID: %s):\n\n", spaceName, args.SpaceID))
		for _, msg := range resp.Messages {
			sender := "Unknown Sender"
			if msg.Sender != nil {
				sender = msg.Sender.DisplayName
			}
			text := "No text content"
			if msg.Text != "" {
				text = msg.Text
			}
			sb.WriteString(fmt.Sprintf("[%s] %s:\n  %s\n  (Message ID: %s)\n", msg.CreateTime, sender, text, msg.Name))
		}

		return NewToolResultText(sb.String()), struct{}{}, nil
	}
}

type SendMessageInput struct {
	UserGoogleEmail string `json:"user_google_email" jsonschema:"The user's Google email address. Required."`
	SpaceID         string `json:"space_id" jsonschema:"The resource name of the space."`
	MessageText     string `json:"message_text" jsonschema:"The message text to send."`
	ThreadKey       string `json:"thread_key,omitempty" jsonschema:"Optional thread key for threading."`
}

func SendMessage(authenticator *auth.Authenticator) func(context.Context, *mcp.CallToolRequest, SendMessageInput) (*mcp.CallToolResult, struct{}, error) {
	return func(ctx context.Context, req *mcp.CallToolRequest, args SendMessageInput) (*mcp.CallToolResult, struct{}, error) {
		client, err := authenticator.GetClient(ctx, args.UserGoogleEmail)
		if err != nil {
			if err.Error() == "authentication required" {
				msg := authenticator.StartAuthFlow("Google Chat", args.UserGoogleEmail)
				return NewToolResultText(msg), struct{}{}, nil
			}
			return nil, struct{}{}, err
		}

		chatSrv, err := chat.NewService(ctx, option.WithHTTPClient(client))
		if err != nil {
			return nil, struct{}{}, err
		}

		msg := &chat.Message{
			Text: args.MessageText,
		}

		call := chatSrv.Spaces.Messages.Create(args.SpaceID, msg)
		if args.ThreadKey != "" {
			call.ThreadKey(args.ThreadKey)
		}

		created, err := call.Do()
		if err != nil {
			return nil, struct{}{}, err
		}

		return NewToolResultText(fmt.Sprintf("Message sent to space '%s' by %s. Message ID: %s, Time: %s",
			args.SpaceID, args.UserGoogleEmail, created.Name, created.CreateTime)), struct{}{}, nil
	}
}

type SearchMessagesInput struct {
	UserGoogleEmail string `json:"user_google_email" jsonschema:"The user's Google email address. Required."`
	Query           string `json:"query" jsonschema:"The search query string."`
	SpaceID         string `json:"space_id,omitempty" jsonschema:"Optional space ID to restrict search."`
	PageSize        int    `json:"page_size,omitempty" jsonschema:"Maximum number of messages to return. Defaults to 25."`
}

func SearchMessages(authenticator *auth.Authenticator) func(context.Context, *mcp.CallToolRequest, SearchMessagesInput) (*mcp.CallToolResult, struct{}, error) {
	return func(ctx context.Context, req *mcp.CallToolRequest, args SearchMessagesInput) (*mcp.CallToolResult, struct{}, error) {
		client, err := authenticator.GetClient(ctx, args.UserGoogleEmail)
		if err != nil {
			if err.Error() == "authentication required" {
				msg := authenticator.StartAuthFlow("Google Chat", args.UserGoogleEmail)
				return NewToolResultText(msg), struct{}{}, nil
			}
			return nil, struct{}{}, err
		}

		chatSrv, err := chat.NewService(ctx, option.WithHTTPClient(client))
		if err != nil {
			return nil, struct{}{}, err
		}

		pageSize := int64(25)
		if args.PageSize > 0 {
			pageSize = int64(args.PageSize)
		}

		// Chat API v1 doesn't have a global search method for messages in the same way.
		// `spaces.messages.list` supports a filter, but only within a parent.
		// If SpaceID is provided, search there. If not, iterating all spaces is expensive.
		// For MVP, we'll implement searching within a space or iterating first 10 spaces.

		var messages []*chat.Message

		if args.SpaceID != "" {
			resp, err := chatSrv.Spaces.Messages.List(args.SpaceID).Filter(fmt.Sprintf("text:%q", args.Query)).PageSize(pageSize).Do()
			if err != nil {
				return nil, struct{}{}, err
			}
			messages = resp.Messages
		} else {
			// Iterate first few spaces
			spacesResp, err := chatSrv.Spaces.List().PageSize(10).Do()
			if err != nil {
				return nil, struct{}{}, err
			}
			for _, space := range spacesResp.Spaces {
				resp, err := chatSrv.Spaces.Messages.List(space.Name).Filter(fmt.Sprintf("text:%q", args.Query)).PageSize(5).Do()
				if err == nil && len(resp.Messages) > 0 {
					messages = append(messages, resp.Messages...)
				}
			}
		}

		if len(messages) == 0 {
			return NewToolResultText(fmt.Sprintf("No messages found matching '%s'.", args.Query)), struct{}{}, nil
		}

		var sb strings.Builder
		sb.WriteString(fmt.Sprintf("Found %d messages matching '%s':\n", len(messages), args.Query))
		for _, msg := range messages {
			sender := "Unknown"
			if msg.Sender != nil {
				sender = msg.Sender.DisplayName
			}
			text := msg.Text
			if len(text) > 100 {
				text = text[:100] + "..."
			}
			sb.WriteString(fmt.Sprintf("- [%s] %s: %s\n", msg.CreateTime, sender, text))
		}

		return NewToolResultText(sb.String()), struct{}{}, nil
	}
}
