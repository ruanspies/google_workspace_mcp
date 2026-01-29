package tasks

import (
	"context"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/taylorwilsdon/google-workspace-mcp-go/pkg/auth"
	"google.golang.org/api/option"
	"google.golang.org/api/tasks/v1"
)

func Register(s *mcp.Server, authenticator *auth.Authenticator) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_task_lists",
		Description: "List all task lists for the user.",
	}, ListTaskLists(authenticator))

	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_tasks",
		Description: "List all tasks in a specific task list.",
	}, ListTasks(authenticator))

	mcp.AddTool(s, &mcp.Tool{
		Name:        "create_task",
		Description: "Create a new task in a task list.",
	}, CreateTask(authenticator))

	mcp.AddTool(s, &mcp.Tool{
		Name:        "update_task",
		Description: "Update an existing task.",
	}, UpdateTask(authenticator))

	mcp.AddTool(s, &mcp.Tool{
		Name:        "delete_task",
		Description: "Delete a task from a task list.",
	}, DeleteTask(authenticator))
}

func NewToolResultText(text string) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: text},
		},
	}
}

type ListTaskListsInput struct {
	UserGoogleEmail string `json:"user_google_email" jsonschema:"The user's Google email address. Required."`
	MaxResults      int    `json:"max_results,omitempty" jsonschema:"Maximum number of task lists to return. Defaults to 100."`
}

func ListTaskLists(authenticator *auth.Authenticator) func(context.Context, *mcp.CallToolRequest, ListTaskListsInput) (*mcp.CallToolResult, struct{}, error) {
	return func(ctx context.Context, req *mcp.CallToolRequest, args ListTaskListsInput) (*mcp.CallToolResult, struct{}, error) {
		client, err := authenticator.GetClient(ctx, args.UserGoogleEmail)
		if err != nil {
			if err.Error() == "authentication required" {
				msg := authenticator.StartAuthFlow("Google Tasks", args.UserGoogleEmail)
				return NewToolResultText(msg), struct{}{}, nil
			}
			return nil, struct{}{}, err
		}

		srv, err := tasks.NewService(ctx, option.WithHTTPClient(client))
		if err != nil {
			return nil, struct{}{}, err
		}

		maxResults := int64(100)
		if args.MaxResults > 0 {
			maxResults = int64(args.MaxResults)
		}

		resp, err := srv.Tasklists.List().MaxResults(maxResults).Do()
		if err != nil {
			return nil, struct{}{}, err
		}

		if len(resp.Items) == 0 {
			return NewToolResultText("No task lists found."), struct{}{}, nil
		}

		var sb strings.Builder
		sb.WriteString(fmt.Sprintf("Task Lists for %s:\n", args.UserGoogleEmail))
		for _, list := range resp.Items {
			sb.WriteString(fmt.Sprintf("- %s (ID: %s)\n", list.Title, list.Id))
			sb.WriteString(fmt.Sprintf("  Updated: %s\n", list.Updated))
		}

		return NewToolResultText(sb.String()), struct{}{}, nil
	}
}

type ListTasksInput struct {
	UserGoogleEmail string `json:"user_google_email" jsonschema:"The user's Google email address. Required."`
	TaskListID      string `json:"task_list_id" jsonschema:"The ID of the task list to retrieve tasks from."`
	MaxResults      int    `json:"max_results,omitempty" jsonschema:"Maximum number of tasks to return. Defaults to 100."`
	ShowCompleted   *bool  `json:"show_completed,omitempty" jsonschema:"Whether to include completed tasks. Defaults to True."`
	ShowHidden      *bool  `json:"show_hidden,omitempty" jsonschema:"Whether to include hidden tasks. Defaults to False."`
}

func ListTasks(authenticator *auth.Authenticator) func(context.Context, *mcp.CallToolRequest, ListTasksInput) (*mcp.CallToolResult, struct{}, error) {
	return func(ctx context.Context, req *mcp.CallToolRequest, args ListTasksInput) (*mcp.CallToolResult, struct{}, error) {
		client, err := authenticator.GetClient(ctx, args.UserGoogleEmail)
		if err != nil {
			if err.Error() == "authentication required" {
				msg := authenticator.StartAuthFlow("Google Tasks", args.UserGoogleEmail)
				return NewToolResultText(msg), struct{}{}, nil
			}
			return nil, struct{}{}, err
		}

		srv, err := tasks.NewService(ctx, option.WithHTTPClient(client))
		if err != nil {
			return nil, struct{}{}, err
		}

		maxResults := int64(100)
		if args.MaxResults > 0 {
			maxResults = int64(args.MaxResults)
		}

		call := srv.Tasks.List(args.TaskListID).MaxResults(maxResults)

		if args.ShowCompleted != nil {
			call.ShowCompleted(*args.ShowCompleted)
		}
		if args.ShowHidden != nil {
			call.ShowHidden(*args.ShowHidden)
		}

		resp, err := call.Do()
		if err != nil {
			return nil, struct{}{}, err
		}

		if len(resp.Items) == 0 {
			return NewToolResultText(fmt.Sprintf("No tasks found in task list %s.", args.TaskListID)), struct{}{}, nil
		}

		var sb strings.Builder
		sb.WriteString(fmt.Sprintf("Tasks in list %s for %s:\n", args.TaskListID, args.UserGoogleEmail))

		// Simple flat listing for MVP, indentation based on parent can be added later
		for _, task := range resp.Items {
			status := "needsAction"
			if task.Status != "" {
				status = task.Status
			}
			title := "Untitled"
			if task.Title != "" {
				title = task.Title
			}

			sb.WriteString(fmt.Sprintf("- %s (ID: %s)\n", title, task.Id))
			sb.WriteString(fmt.Sprintf("  Status: %s\n", status))
			if task.Due != "" {
				sb.WriteString(fmt.Sprintf("  Due: %s\n", task.Due))
			}
			if task.Notes != "" {
				sb.WriteString(fmt.Sprintf("  Notes: %s\n", task.Notes))
			}
			sb.WriteString("\n")
		}

		return NewToolResultText(sb.String()), struct{}{}, nil
	}
}

type CreateTaskInput struct {
	UserGoogleEmail string `json:"user_google_email" jsonschema:"The user's Google email address. Required."`
	TaskListID      string `json:"task_list_id" jsonschema:"The ID of the task list to create the task in."`
	Title           string `json:"title" jsonschema:"The title of the task."`
	Notes           string `json:"notes,omitempty" jsonschema:"Notes/description for the task."`
	Due             string `json:"due,omitempty" jsonschema:"Due date in RFC 3339 format."`
}

func CreateTask(authenticator *auth.Authenticator) func(context.Context, *mcp.CallToolRequest, CreateTaskInput) (*mcp.CallToolResult, struct{}, error) {
	return func(ctx context.Context, req *mcp.CallToolRequest, args CreateTaskInput) (*mcp.CallToolResult, struct{}, error) {
		client, err := authenticator.GetClient(ctx, args.UserGoogleEmail)
		if err != nil {
			if err.Error() == "authentication required" {
				msg := authenticator.StartAuthFlow("Google Tasks", args.UserGoogleEmail)
				return NewToolResultText(msg), struct{}{}, nil
			}
			return nil, struct{}{}, err
		}

		srv, err := tasks.NewService(ctx, option.WithHTTPClient(client))
		if err != nil {
			return nil, struct{}{}, err
		}

		t := &tasks.Task{
			Title: args.Title,
			Notes: args.Notes,
			Due:   args.Due,
		}

		created, err := srv.Tasks.Insert(args.TaskListID, t).Do()
		if err != nil {
			return nil, struct{}{}, err
		}

		return NewToolResultText(fmt.Sprintf("Task Created for %s:\n- Title: %s\n- ID: %s\n- Status: %s",
			args.UserGoogleEmail, created.Title, created.Id, created.Status)), struct{}{}, nil
	}
}

type UpdateTaskInput struct {
	UserGoogleEmail string `json:"user_google_email" jsonschema:"The user's Google email address. Required."`
	TaskListID      string `json:"task_list_id" jsonschema:"The ID of the task list."`
	TaskID          string `json:"task_id" jsonschema:"The ID of the task to update."`
	Title           string `json:"title,omitempty" jsonschema:"New title for the task."`
	Notes           string `json:"notes,omitempty" jsonschema:"New notes/description for the task."`
	Status          string `json:"status,omitempty" jsonschema:"New status ('needsAction' or 'completed')."`
	Due             string `json:"due,omitempty" jsonschema:"New due date in RFC 3339 format."`
}

func UpdateTask(authenticator *auth.Authenticator) func(context.Context, *mcp.CallToolRequest, UpdateTaskInput) (*mcp.CallToolResult, struct{}, error) {
	return func(ctx context.Context, req *mcp.CallToolRequest, args UpdateTaskInput) (*mcp.CallToolResult, struct{}, error) {
		client, err := authenticator.GetClient(ctx, args.UserGoogleEmail)
		if err != nil {
			if err.Error() == "authentication required" {
				msg := authenticator.StartAuthFlow("Google Tasks", args.UserGoogleEmail)
				return NewToolResultText(msg), struct{}{}, nil
			}
			return nil, struct{}{}, err
		}

		srv, err := tasks.NewService(ctx, option.WithHTTPClient(client))
		if err != nil {
			return nil, struct{}{}, err
		}

		// Get existing
		t, err := srv.Tasks.Get(args.TaskListID, args.TaskID).Do()
		if err != nil {
			return nil, struct{}{}, err
		}

		if args.Title != "" {
			t.Title = args.Title
		}
		if args.Notes != "" {
			t.Notes = args.Notes
		}
		if args.Status != "" {
			t.Status = args.Status
		}
		if args.Due != "" {
			t.Due = args.Due
		}

		updated, err := srv.Tasks.Update(args.TaskListID, args.TaskID, t).Do()
		if err != nil {
			return nil, struct{}{}, err
		}

		return NewToolResultText(fmt.Sprintf("Task Updated for %s:\n- Title: %s\n- ID: %s\n- Status: %s",
			args.UserGoogleEmail, updated.Title, updated.Id, updated.Status)), struct{}{}, nil
	}
}

type DeleteTaskInput struct {
	UserGoogleEmail string `json:"user_google_email" jsonschema:"The user's Google email address. Required."`
	TaskListID      string `json:"task_list_id" jsonschema:"The ID of the task list."`
	TaskID          string `json:"task_id" jsonschema:"The ID of the task to delete."`
}

func DeleteTask(authenticator *auth.Authenticator) func(context.Context, *mcp.CallToolRequest, DeleteTaskInput) (*mcp.CallToolResult, struct{}, error) {
	return func(ctx context.Context, req *mcp.CallToolRequest, args DeleteTaskInput) (*mcp.CallToolResult, struct{}, error) {
		client, err := authenticator.GetClient(ctx, args.UserGoogleEmail)
		if err != nil {
			if err.Error() == "authentication required" {
				msg := authenticator.StartAuthFlow("Google Tasks", args.UserGoogleEmail)
				return NewToolResultText(msg), struct{}{}, nil
			}
			return nil, struct{}{}, err
		}

		srv, err := tasks.NewService(ctx, option.WithHTTPClient(client))
		if err != nil {
			return nil, struct{}{}, err
		}

		err = srv.Tasks.Delete(args.TaskListID, args.TaskID).Do()
		if err != nil {
			return nil, struct{}{}, err
		}

		return NewToolResultText(fmt.Sprintf("Task %s has been deleted from task list %s.", args.TaskID, args.TaskListID)), struct{}{}, nil
	}
}
