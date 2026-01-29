package calendar

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/taylorwilsdon/google-workspace-mcp-go/pkg/auth"
	"google.golang.org/api/calendar/v3"
	"google.golang.org/api/option"
)

func Register(s *mcp.Server, authenticator *auth.Authenticator) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_calendars",
		Description: "Retrieves a list of calendars accessible to the authenticated user.",
	}, ListCalendars(authenticator))

	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_events",
		Description: "Retrieves events from a specified Google Calendar.",
	}, GetEvents(authenticator))
}

func NewToolResultText(text string) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: text},
		},
	}
}

type ListCalendarsInput struct {
	UserGoogleEmail string `json:"user_google_email" jsonschema:"The user's Google email address. Required."`
}

func ListCalendars(authenticator *auth.Authenticator) func(context.Context, *mcp.CallToolRequest, ListCalendarsInput) (*mcp.CallToolResult, struct{}, error) {
	return func(ctx context.Context, req *mcp.CallToolRequest, args ListCalendarsInput) (*mcp.CallToolResult, struct{}, error) {
		client, err := authenticator.GetClient(ctx, args.UserGoogleEmail)
		if err != nil {
			if err.Error() == "authentication required" {
				msg := authenticator.StartAuthFlow("Google Calendar", args.UserGoogleEmail)
				return NewToolResultText(msg), struct{}{}, nil
			}
			return nil, struct{}{}, err
		}

		srv, err := calendar.NewService(ctx, option.WithHTTPClient(client))
		if err != nil {
			return nil, struct{}{}, err
		}

		list, err := srv.CalendarList.List().Do()
		if err != nil {
			return nil, struct{}{}, err
		}

		if len(list.Items) == 0 {
			msg := fmt.Sprintf("No calendars found for %s.", args.UserGoogleEmail)
			return NewToolResultText(msg), struct{}{}, nil
		}

		var sb strings.Builder
		sb.WriteString(fmt.Sprintf("Successfully listed %d calendars for %s:\n", len(list.Items), args.UserGoogleEmail))
		for _, cal := range list.Items {
			primary := ""
			if cal.Primary {
				primary = " (Primary)"
			}
			sb.WriteString(fmt.Sprintf("- %q%s (ID: %s)\n", cal.Summary, primary, cal.Id))
		}

		result := sb.String()
		return NewToolResultText(result), struct{}{}, nil
	}
}

type GetEventsInput struct {
	UserGoogleEmail string `json:"user_google_email" jsonschema:"The user's Google email address. Required."`
	CalendarID      string `json:"calendar_id,omitempty" jsonschema:"The ID of the calendar to query. Defaults to 'primary'."`
	EventID         string `json:"event_id,omitempty" jsonschema:"The ID of a specific event to retrieve."`
	TimeMin         string `json:"time_min,omitempty" jsonschema:"The start of the time range (inclusive) in RFC3339 format."`
	TimeMax         string `json:"time_max,omitempty" jsonschema:"The end of the time range (exclusive) in RFC3339 format."`
	MaxResults      int    `json:"max_results,omitempty" jsonschema:"The maximum number of events to return. Defaults to 25."`
	Query           string `json:"query,omitempty" jsonschema:"A keyword to search for within event fields."`
	Detailed        bool   `json:"detailed,omitempty" jsonschema:"Whether to return detailed event information."`
}

func GetEvents(authenticator *auth.Authenticator) func(context.Context, *mcp.CallToolRequest, GetEventsInput) (*mcp.CallToolResult, struct{}, error) {
	return func(ctx context.Context, req *mcp.CallToolRequest, args GetEventsInput) (*mcp.CallToolResult, struct{}, error) {
		client, err := authenticator.GetClient(ctx, args.UserGoogleEmail)
		if err != nil {
			if err.Error() == "authentication required" {
				msg := authenticator.StartAuthFlow("Google Calendar", args.UserGoogleEmail)
				return NewToolResultText(msg), struct{}{}, nil
			}
			return nil, struct{}{}, err
		}

		srv, err := calendar.NewService(ctx, option.WithHTTPClient(client))
		if err != nil {
			return nil, struct{}{}, err
		}

		calendarID := args.CalendarID
		if calendarID == "" {
			calendarID = "primary"
		}

		if args.EventID != "" {
			event, err := srv.Events.Get(calendarID, args.EventID).Do()
			if err != nil {
				return nil, struct{}{}, err
			}
			// Format single event
			result := fmt.Sprintf("Event: %s (ID: %s) at %s", event.Summary, event.Id, getEventTime(event))
			return NewToolResultText(result), struct{}{}, nil
		}

		call := srv.Events.List(calendarID)
		if args.TimeMin != "" {
			call.TimeMin(args.TimeMin)
		} else {
			call.TimeMin(time.Now().Format(time.RFC3339))
		}
		if args.TimeMax != "" {
			call.TimeMax(args.TimeMax)
		}
		if args.MaxResults > 0 {
			call.MaxResults(int64(args.MaxResults))
		} else {
			call.MaxResults(25)
		}
		if args.Query != "" {
			call.Q(args.Query)
		}
		call.SingleEvents(true)
		call.OrderBy("startTime")

		events, err := call.Do()
		if err != nil {
			return nil, struct{}{}, err
		}

		if len(events.Items) == 0 {
			msg := fmt.Sprintf("No events found in calendar '%s' for %s.", calendarID, args.UserGoogleEmail)
			return NewToolResultText(msg), struct{}{}, nil
		}

		var sb strings.Builder
		sb.WriteString(fmt.Sprintf("Successfully retrieved %d events:\n", len(events.Items)))
		for _, item := range events.Items {
			start := getEventTime(item)
			sb.WriteString(fmt.Sprintf("- %q (Start: %s) ID: %s\n", item.Summary, start, item.Id))
			if args.Detailed {
				sb.WriteString(fmt.Sprintf("  Description: %s\n", item.Description))
				sb.WriteString(fmt.Sprintf("  Location: %s\n", item.Location))
				sb.WriteString(fmt.Sprintf("  Link: %s\n", item.HtmlLink))
				if len(item.Attendees) > 0 {
					var attendees []string
					for _, a := range item.Attendees {
						attendees = append(attendees, fmt.Sprintf("%s (%s)", a.Email, a.ResponseStatus))
					}
					sb.WriteString(fmt.Sprintf("  Attendees: %s\n", strings.Join(attendees, ", ")))
				}
			}
		}

		result := sb.String()
		return NewToolResultText(result), struct{}{}, nil
	}
}

func getEventTime(event *calendar.Event) string {
	if event.Start != nil {
		if event.Start.DateTime != "" {
			return event.Start.DateTime
		}
		return event.Start.Date
	}
	return "Unknown"
}
