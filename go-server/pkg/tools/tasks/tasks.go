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

	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_task",
		Description: "Get details of a specific task.",
	}, GetTask(authenticator))

	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_task_list",
		Description: "Get details of a specific task list.",
	}, GetTaskList(authenticator))

	mcp.AddTool(s, &mcp.Tool{
		Name:        "create_task_list",
		Description: "Create a new task list.",
	}, CreateTaskList(authenticator))

	mcp.AddTool(s, &mcp.Tool{
		Name:        "update_task_list",
		Description: "Update an existing task list.",
	}, UpdateTaskList(authenticator))

	mcp.AddTool(s, &mcp.Tool{
		Name:        "delete_task_list",
		Description: "Delete a task list. Note: This will also delete all tasks in the list.",
	}, DeleteTaskList(authenticator))

	mcp.AddTool(s, &mcp.Tool{
		Name:        "move_task",
		Description: "Move a task to a different position or parent within the same list, or to a different list.",
	}, MoveTask(authenticator))

	mcp.AddTool(s, &mcp.Tool{
		Name:        "clear_completed_tasks",
		Description: "Clear all completed tasks from a task list. The tasks will be marked as hidden.",
	}, ClearCompletedTasks(authenticator))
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

type GetTaskListInput struct {
	UserGoogleEmail string `json:"user_google_email" jsonschema:"The user's Google email address. Required."`
	TaskListID      string `json:"task_list_id" jsonschema:"The ID of the task list to retrieve."`
}

func GetTaskList(authenticator *auth.Authenticator) func(context.Context, *mcp.CallToolRequest, GetTaskListInput) (*mcp.CallToolResult, struct{}, error) {
	return func(ctx context.Context, req *mcp.CallToolRequest, args GetTaskListInput) (*mcp.CallToolResult, struct{}, error) {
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

		list, err := srv.Tasklists.Get(args.TaskListID).Do()
		if err != nil {
			return nil, struct{}{}, err
		}

		var sb strings.Builder
		sb.WriteString(fmt.Sprintf("Task List Details for %s:\n", args.UserGoogleEmail))
		sb.WriteString(fmt.Sprintf("- Title: %s\n", list.Title))
		sb.WriteString(fmt.Sprintf("- ID: %s\n", list.Id))
		sb.WriteString(fmt.Sprintf("- Updated: %s\n", list.Updated))
		sb.WriteString(fmt.Sprintf("- Self Link: %s\n", list.SelfLink))

		return NewToolResultText(sb.String()), struct{}{}, nil
	}
}

type CreateTaskListInput struct {
	UserGoogleEmail string `json:"user_google_email" jsonschema:"The user's Google email address. Required."`
	Title           string `json:"title" jsonschema:"The title of the new task list."`
}

func CreateTaskList(authenticator *auth.Authenticator) func(context.Context, *mcp.CallToolRequest, CreateTaskListInput) (*mcp.CallToolResult, struct{}, error) {
	return func(ctx context.Context, req *mcp.CallToolRequest, args CreateTaskListInput) (*mcp.CallToolResult, struct{}, error) {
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

		list := &tasks.TaskList{
			Title: args.Title,
		}

		created, err := srv.Tasklists.Insert(list).Do()
		if err != nil {
			return nil, struct{}{}, err
		}

		var sb strings.Builder
		sb.WriteString(fmt.Sprintf("Task List Created for %s:\n", args.UserGoogleEmail))
		sb.WriteString(fmt.Sprintf("- Title: %s\n", created.Title))
		sb.WriteString(fmt.Sprintf("- ID: %s\n", created.Id))
		sb.WriteString(fmt.Sprintf("- Created: %s\n", created.Updated))

		return NewToolResultText(sb.String()), struct{}{}, nil
	}
}

type UpdateTaskListInput struct {
	UserGoogleEmail string `json:"user_google_email" jsonschema:"The user's Google email address. Required."`
	TaskListID      string `json:"task_list_id" jsonschema:"The ID of the task list to update."`
	Title           string `json:"title" jsonschema:"The new title for the task list."`
}

func UpdateTaskList(authenticator *auth.Authenticator) func(context.Context, *mcp.CallToolRequest, UpdateTaskListInput) (*mcp.CallToolResult, struct{}, error) {
	return func(ctx context.Context, req *mcp.CallToolRequest, args UpdateTaskListInput) (*mcp.CallToolResult, struct{}, error) {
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

		list := &tasks.TaskList{
			Id:    args.TaskListID,
			Title: args.Title,
		}

		updated, err := srv.Tasklists.Update(args.TaskListID, list).Do()
		if err != nil {
			return nil, struct{}{}, err
		}

		var sb strings.Builder
		sb.WriteString(fmt.Sprintf("Task List Updated for %s:\n", args.UserGoogleEmail))
		sb.WriteString(fmt.Sprintf("- Title: %s\n", updated.Title))
		sb.WriteString(fmt.Sprintf("- ID: %s\n", updated.Id))
		sb.WriteString(fmt.Sprintf("- Updated: %s\n", updated.Updated))

		return NewToolResultText(sb.String()), struct{}{}, nil
	}
}

type DeleteTaskListInput struct {
	UserGoogleEmail string `json:"user_google_email" jsonschema:"The user's Google email address. Required."`
	TaskListID      string `json:"task_list_id" jsonschema:"The ID of the task list to delete."`
}

func DeleteTaskList(authenticator *auth.Authenticator) func(context.Context, *mcp.CallToolRequest, DeleteTaskListInput) (*mcp.CallToolResult, struct{}, error) {
	return func(ctx context.Context, req *mcp.CallToolRequest, args DeleteTaskListInput) (*mcp.CallToolResult, struct{}, error) {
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

		err = srv.Tasklists.Delete(args.TaskListID).Do()
		if err != nil {
			return nil, struct{}{}, err
		}

		return NewToolResultText(fmt.Sprintf("Task list %s has been deleted for %s.", args.TaskListID, args.UserGoogleEmail)), struct{}{}, nil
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

type GetTaskInput struct {
	UserGoogleEmail string `json:"user_google_email" jsonschema:"The user's Google email address. Required."`
	TaskListID      string `json:"task_list_id" jsonschema:"The ID of the task list containing the task."`
	TaskID          string `json:"task_id" jsonschema:"The ID of the task to retrieve."`
}

func GetTask(authenticator *auth.Authenticator) func(context.Context, *mcp.CallToolRequest, GetTaskInput) (*mcp.CallToolResult, struct{}, error) {
	return func(ctx context.Context, req *mcp.CallToolRequest, args GetTaskInput) (*mcp.CallToolResult, struct{}, error) {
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

		task, err := srv.Tasks.Get(args.TaskListID, args.TaskID).Do()
		if err != nil {
			return nil, struct{}{}, err
		}

		var sb strings.Builder
		sb.WriteString(fmt.Sprintf("Task Details for %s:\n", args.UserGoogleEmail))

		title := "Untitled"
		if task.Title != "" {
			title = task.Title
		}
		sb.WriteString(fmt.Sprintf("- Title: %s\n", title))
		sb.WriteString(fmt.Sprintf("- ID: %s\n", task.Id))
		sb.WriteString(fmt.Sprintf("- Status: %s\n", task.Status))
		sb.WriteString(fmt.Sprintf("- Updated: %s\n", task.Updated))

		if task.Due != "" {
			sb.WriteString(fmt.Sprintf("- Due Date: %s\n", task.Due))
		}
		if task.Notes != "" {
			sb.WriteString(fmt.Sprintf("- Notes: %s\n", task.Notes))
		}
		if task.Parent != "" {
			sb.WriteString(fmt.Sprintf("- Parent Task ID: %s\n", task.Parent))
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
	Parent          string `json:"parent,omitempty" jsonschema:"Parent task ID (for subtasks)."`
	Previous        string `json:"previous,omitempty" jsonschema:"Previous sibling task ID (for positioning)."`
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

		call := srv.Tasks.Insert(args.TaskListID, t)
		if args.Parent != "" {
			call.Parent(args.Parent)
		}
		if args.Previous != "" {
			call.Previous(args.Previous)
		}

		created, err := call.Do()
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

type MoveTaskInput struct {
	UserGoogleEmail string `json:"user_google_email" jsonschema:"The user's Google email address. Required."`
	TaskListID      string `json:"task_list_id" jsonschema:"The ID of the current task list."`
	TaskID          string `json:"task_id" jsonschema:"The ID of the task to move."`
	Parent          string `json:"parent,omitempty" jsonschema:"New parent task ID (for making it a subtask)."`
	Previous        string `json:"previous,omitempty" jsonschema:"Previous sibling task ID (for positioning)."`
	DestinationList string `json:"destination_task_list,omitempty" jsonschema:"Destination task list ID (for moving between lists)."`
}

func MoveTask(authenticator *auth.Authenticator) func(context.Context, *mcp.CallToolRequest, MoveTaskInput) (*mcp.CallToolResult, struct{}, error) {
	return func(ctx context.Context, req *mcp.CallToolRequest, args MoveTaskInput) (*mcp.CallToolResult, struct{}, error) {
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

		call := srv.Tasks.Move(args.TaskListID, args.TaskID)
		if args.Parent != "" {
			call.Parent(args.Parent)
		}
		if args.Previous != "" {
			call.Previous(args.Previous)
		}
		if args.DestinationList != "" {
			call.DestinationTasklist(args.DestinationList)
		}

		updated, err := call.Do()
		if err != nil {
			return nil, struct{}{}, err
		}

		return NewToolResultText(fmt.Sprintf("Task Moved for %s:\n- Title: %s\n- ID: %s",
			args.UserGoogleEmail, updated.Title, updated.Id)), struct{}{}, nil
	}
}

type ClearCompletedTasksInput struct {
	UserGoogleEmail string `json:"user_google_email" jsonschema:"The user's Google email address. Required."`
	TaskListID      string `json:"task_list_id" jsonschema:"The ID of the task list."`
}

func ClearCompletedTasks(authenticator *auth.Authenticator) func(context.Context, *mcp.CallToolRequest, ClearCompletedTasksInput) (*mcp.CallToolResult, struct{}, error) {
	return func(ctx context.Context, req *mcp.CallToolRequest, args ClearCompletedTasksInput) (*mcp.CallToolResult, struct{}, error) {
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

		err = srv.Tasks.Clear(args.TaskListID).Do()
		if err != nil {
			return nil, struct{}{}, err
		}

		return NewToolResultText(fmt.Sprintf("All completed tasks have been cleared from task list %s.", args.TaskListID)), struct{}{}, nil
	}
}
