package drive

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/taylorwilsdon/google-workspace-mcp-go/pkg/auth"
	"google.golang.org/api/drive/v3"
	"google.golang.org/api/option"
)

func Register(s *mcp.Server, authenticator *auth.Authenticator) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "search_drive_files",
		Description: "Searches for files and folders within a user's Google Drive.",
	}, SearchDriveFiles(authenticator))

	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_drive_file_content",
		Description: "Retrieves the content of a specific Google Drive file by ID.",
	}, GetDriveFileContent(authenticator))

	mcp.AddTool(s, &mcp.Tool{
		Name:        "create_drive_file",
		Description: "Creates a new file in Google Drive.",
	}, CreateDriveFile(authenticator))

	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_drive_items",
		Description: "Lists files and folders, supporting shared drives.",
	}, ListDriveItems(authenticator))

	mcp.AddTool(s, &mcp.Tool{
		Name:        "share_drive_file",
		Description: "Shares a Google Drive file or folder with a user, group, domain, or anyone with the link.",
	}, ShareDriveFile(authenticator))

	mcp.AddTool(s, &mcp.Tool{
		Name:        "update_drive_file",
		Description: "Updates metadata and properties of a Google Drive file.",
	}, UpdateDriveFile(authenticator))

	mcp.AddTool(s, &mcp.Tool{
		Name:        "copy_drive_file",
		Description: "Creates a copy of an existing Google Drive file.",
	}, CopyDriveFile(authenticator))

	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_drive_file_download_url",
		Description: "Gets a download URL for a Google Drive file.",
	}, GetDriveFileDownloadUrl(authenticator))
}

func NewToolResultText(text string) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: text},
		},
	}
}

// Helper regexes for query detection
var driveQueryPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\b\w+\s*(=|!=|>|<)\s*['"].*?['"]`),
	regexp.MustCompile(`(?i)\b\w+\s*(=|!=|>|<)\s*\d+`),
	regexp.MustCompile(`(?i)\bcontains\b`),
	regexp.MustCompile(`(?i)\bin\s+parents\b`),
	regexp.MustCompile(`(?i)\bhas\s*\{`),
	regexp.MustCompile(`(?i)\btrashed\s*=\s*(true|false)\b`),
	regexp.MustCompile(`(?i)\bstarred\s*=\s*(true|false)\b`),
	regexp.MustCompile(`(?i)['"][^'"]+['"]\s+in\s+parents`),
	regexp.MustCompile(`(?i)\bfullText\s+contains\b`),
	regexp.MustCompile(`(?i)\bname\s*(=|contains)\b`),
	regexp.MustCompile(`(?i)\bmimeType\s*(=|!=)\b`),
}

type SearchDriveFilesInput struct {
	UserGoogleEmail            string `json:"user_google_email" jsonschema:"The user's Google email address. Required."`
	Query                      string `json:"query" jsonschema:"The search query string. Supports Google Drive search operators."`
	PageSize                   int    `json:"page_size,omitempty" jsonschema:"The maximum number of files to return. Defaults to 10."`
	DriveID                    string `json:"drive_id,omitempty" jsonschema:"ID of the shared drive to search."`
	IncludeItemsFromAllDrives  bool   `json:"include_items_from_all_drives,omitempty" jsonschema:"Whether shared drive items should be included in results. Defaults to True."`
	Corpora                    string `json:"corpora,omitempty" jsonschema:"Bodies of items to query (e.g., 'user', 'domain', 'drive', 'allDrives')."`
}

func SearchDriveFiles(authenticator *auth.Authenticator) func(context.Context, *mcp.CallToolRequest, SearchDriveFilesInput) (*mcp.CallToolResult, struct{}, error) {
	return func(ctx context.Context, req *mcp.CallToolRequest, args SearchDriveFilesInput) (*mcp.CallToolResult, struct{}, error) {
		client, err := authenticator.GetClient(ctx, args.UserGoogleEmail)
		if err != nil {
			if err.Error() == "authentication required" {
				msg := authenticator.StartAuthFlow("Google Drive", args.UserGoogleEmail)
				return NewToolResultText(msg), struct{}{}, nil
			}
			return nil, struct{}{}, err
		}

		srv, err := drive.NewService(ctx, option.WithHTTPClient(client))
		if err != nil {
			return nil, struct{}{}, err
		}

		isStructured := false
		for _, p := range driveQueryPatterns {
			if p.MatchString(args.Query) {
				isStructured = true
				break
			}
		}

		finalQuery := args.Query
		if !isStructured {
			escaped := strings.ReplaceAll(args.Query, "'", "\\'")
			finalQuery = fmt.Sprintf("fullText contains '%s'", escaped)
		}

		pageSize := int64(10)
		if args.PageSize > 0 {
			pageSize = int64(args.PageSize)
		}

		call := srv.Files.List().Q(finalQuery).PageSize(pageSize).
			Fields("nextPageToken, files(id, name, mimeType, webViewLink, iconLink, modifiedTime, size)").
			SupportsAllDrives(true).
			IncludeItemsFromAllDrives(args.IncludeItemsFromAllDrives)

		if args.DriveID != "" {
			call.DriveId(args.DriveID)
			if args.Corpora != "" {
				call.Corpora(args.Corpora)
			} else {
				call.Corpora("drive")
			}
		} else if args.Corpora != "" {
			call.Corpora(args.Corpora)
		}

		list, err := call.Do()
		if err != nil {
			return nil, struct{}{}, err
		}

		if len(list.Files) == 0 {
			return NewToolResultText(fmt.Sprintf("No files found for '%s'.", args.Query)), struct{}{}, nil
		}

		var sb strings.Builder
		sb.WriteString(fmt.Sprintf("Found %d files for %s matching '%s':\n", len(list.Files), args.UserGoogleEmail, args.Query))
		for _, f := range list.Files {
			sizeStr := ""
			if f.Size > 0 {
				sizeStr = fmt.Sprintf(", Size: %d", f.Size)
			}
			sb.WriteString(fmt.Sprintf("- Name: %q (ID: %s, Type: %s%s, Modified: %s) Link: %s\n",
				f.Name, f.Id, f.MimeType, sizeStr, f.ModifiedTime, f.WebViewLink))
		}

		return NewToolResultText(sb.String()), struct{}{}, nil
	}
}

type GetDriveFileContentInput struct {
	UserGoogleEmail string `json:"user_google_email" jsonschema:"The user's Google email address. Required."`
	FileID          string `json:"file_id" jsonschema:"Drive file ID."`
}

func GetDriveFileContent(authenticator *auth.Authenticator) func(context.Context, *mcp.CallToolRequest, GetDriveFileContentInput) (*mcp.CallToolResult, struct{}, error) {
	return func(ctx context.Context, req *mcp.CallToolRequest, args GetDriveFileContentInput) (*mcp.CallToolResult, struct{}, error) {
		client, err := authenticator.GetClient(ctx, args.UserGoogleEmail)
		if err != nil {
			if err.Error() == "authentication required" {
				msg := authenticator.StartAuthFlow("Google Drive", args.UserGoogleEmail)
				return NewToolResultText(msg), struct{}{}, nil
			}
			return nil, struct{}{}, err
		}

		srv, err := drive.NewService(ctx, option.WithHTTPClient(client))
		if err != nil {
			return nil, struct{}{}, err
		}

		f, err := srv.Files.Get(args.FileID).Fields("id, name, mimeType, webViewLink").SupportsAllDrives(true).Do()
		if err != nil {
			return nil, struct{}{}, err
		}

		exportMimeType := ""
		switch f.MimeType {
		case "application/vnd.google-apps.document":
			exportMimeType = "text/plain"
		case "application/vnd.google-apps.spreadsheet":
			exportMimeType = "text/csv"
		case "application/vnd.google-apps.presentation":
			exportMimeType = "text/plain"
		}

		var resp *http.Response
		if exportMimeType != "" {
			resp, err = srv.Files.Export(args.FileID, exportMimeType).Download()
		} else {
			resp, err = srv.Files.Get(args.FileID).Download()
		}
		if err != nil {
			return nil, struct{}{}, err
		}
		defer resp.Body.Close()

		content, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, struct{}{}, err
		}

		bodyText := string(content)
		if len(content) > 100000 {
			bodyText = bodyText[:100000] + "\n...[truncated]"
		}

		header := fmt.Sprintf("File: %q (ID: %s, Type: %s)\nLink: %s\n\n--- CONTENT ---\n",
			f.Name, f.Id, f.MimeType, f.WebViewLink)

		return NewToolResultText(header + bodyText), struct{}{}, nil
	}
}

type CreateDriveFileInput struct {
	UserGoogleEmail string `json:"user_google_email" jsonschema:"The user's Google email address. Required."`
	FileName        string `json:"file_name" jsonschema:"The name for the new file."`
	Content         string `json:"content,omitempty" jsonschema:"The content to write to the file."`
	FolderID        string `json:"folder_id,omitempty" jsonschema:"The ID of the parent folder. Defaults to 'root'."`
	MimeType        string `json:"mime_type,omitempty" jsonschema:"The MIME type of the file. Defaults to 'text/plain'."`
}

func CreateDriveFile(authenticator *auth.Authenticator) func(context.Context, *mcp.CallToolRequest, CreateDriveFileInput) (*mcp.CallToolResult, struct{}, error) {
	return func(ctx context.Context, req *mcp.CallToolRequest, args CreateDriveFileInput) (*mcp.CallToolResult, struct{}, error) {
		client, err := authenticator.GetClient(ctx, args.UserGoogleEmail)
		if err != nil {
			if err.Error() == "authentication required" {
				msg := authenticator.StartAuthFlow("Google Drive", args.UserGoogleEmail)
				return NewToolResultText(msg), struct{}{}, nil
			}
			return nil, struct{}{}, err
		}

		srv, err := drive.NewService(ctx, option.WithHTTPClient(client))
		if err != nil {
			return nil, struct{}{}, err
		}

		if args.Content == "" {
			return nil, struct{}{}, fmt.Errorf("content is required")
		}

		folderID := args.FolderID
		if folderID == "" {
			folderID = "root"
		}

		mimeType := args.MimeType
		if mimeType == "" {
			mimeType = "text/plain"
		}

		f := &drive.File{
			Name:    args.FileName,
			Parents: []string{folderID},
			MimeType: mimeType,
		}

		media := strings.NewReader(args.Content)
		res, err := srv.Files.Create(f).Media(media).Fields("id, name, webViewLink").SupportsAllDrives(true).Do()
		if err != nil {
			return nil, struct{}{}, err
		}

		msg := fmt.Sprintf("Successfully created file '%s' (ID: %s) in folder '%s'. Link: %s",
			res.Name, res.Id, folderID, res.WebViewLink)
		return NewToolResultText(msg), struct{}{}, nil
	}
}

type ListDriveItemsInput struct {
	UserGoogleEmail string `json:"user_google_email" jsonschema:"The user's Google email address. Required."`
	FolderID        string `json:"folder_id,omitempty" jsonschema:"The ID of the Google Drive folder. Defaults to 'root'."`
	PageSize        int    `json:"page_size,omitempty" jsonschema:"The maximum number of items to return. Defaults to 100."`
}

func ListDriveItems(authenticator *auth.Authenticator) func(context.Context, *mcp.CallToolRequest, ListDriveItemsInput) (*mcp.CallToolResult, struct{}, error) {
	return func(ctx context.Context, req *mcp.CallToolRequest, args ListDriveItemsInput) (*mcp.CallToolResult, struct{}, error) {
		client, err := authenticator.GetClient(ctx, args.UserGoogleEmail)
		if err != nil {
			if err.Error() == "authentication required" {
				msg := authenticator.StartAuthFlow("Google Drive", args.UserGoogleEmail)
				return NewToolResultText(msg), struct{}{}, nil
			}
			return nil, struct{}{}, err
		}

		srv, err := drive.NewService(ctx, option.WithHTTPClient(client))
		if err != nil {
			return nil, struct{}{}, err
		}

		folderID := args.FolderID
		if folderID == "" {
			folderID = "root"
		}

		query := fmt.Sprintf("'%s' in parents and trashed=false", folderID)

		pageSize := int64(100)
		if args.PageSize > 0 {
			pageSize = int64(args.PageSize)
		}

		list, err := srv.Files.List().Q(query).PageSize(pageSize).
			Fields("nextPageToken, files(id, name, mimeType, webViewLink, iconLink, modifiedTime, size)").
			SupportsAllDrives(true).
			IncludeItemsFromAllDrives(true).
			Do()
		if err != nil {
			return nil, struct{}{}, err
		}

		if len(list.Files) == 0 {
			return NewToolResultText(fmt.Sprintf("No items found in folder '%s'.", folderID)), struct{}{}, nil
		}

		var sb strings.Builder
		sb.WriteString(fmt.Sprintf("Found %d items in folder '%s':\n", len(list.Files), folderID))
		for _, f := range list.Files {
			sizeStr := ""
			if f.Size > 0 {
				sizeStr = fmt.Sprintf(", Size: %d", f.Size)
			}
			sb.WriteString(fmt.Sprintf("- Name: %q (ID: %s, Type: %s%s, Modified: %s) Link: %s\n",
				f.Name, f.Id, f.MimeType, sizeStr, f.ModifiedTime, f.WebViewLink))
		}

		return NewToolResultText(sb.String()), struct{}{}, nil
	}
}

type ShareDriveFileInput struct {
	UserGoogleEmail string `json:"user_google_email" jsonschema:"The user's Google email address. Required."`
	FileID          string `json:"file_id" jsonschema:"The ID of the file or folder to share. Required."`
	ShareWith       string `json:"share_with,omitempty" jsonschema:"Email address (for user/group), domain name (for domain), or omit for 'anyone'."`
	Role            string `json:"role,omitempty" jsonschema:"Permission role - 'reader', 'commenter', or 'writer'. Defaults to 'reader'."`
	ShareType       string `json:"share_type,omitempty" jsonschema:"Type of sharing - 'user', 'group', 'domain', or 'anyone'. Defaults to 'user'."`
}

func ShareDriveFile(authenticator *auth.Authenticator) func(context.Context, *mcp.CallToolRequest, ShareDriveFileInput) (*mcp.CallToolResult, struct{}, error) {
	return func(ctx context.Context, req *mcp.CallToolRequest, args ShareDriveFileInput) (*mcp.CallToolResult, struct{}, error) {
		client, err := authenticator.GetClient(ctx, args.UserGoogleEmail)
		if err != nil {
			if err.Error() == "authentication required" {
				msg := authenticator.StartAuthFlow("Google Drive", args.UserGoogleEmail)
				return NewToolResultText(msg), struct{}{}, nil
			}
			return nil, struct{}{}, err
		}

		srv, err := drive.NewService(ctx, option.WithHTTPClient(client))
		if err != nil {
			return nil, struct{}{}, err
		}

		role := args.Role
		if role == "" {
			role = "reader"
		}
		shareType := args.ShareType
		if shareType == "" {
			shareType = "user"
		}

		perm := &drive.Permission{
			Role: role,
			Type: shareType,
		}

		if shareType == "user" || shareType == "group" {
			if args.ShareWith == "" {
				return nil, struct{}{}, fmt.Errorf("share_with is required for user/group")
			}
			perm.EmailAddress = args.ShareWith
		} else if shareType == "domain" {
			if args.ShareWith == "" {
				return nil, struct{}{}, fmt.Errorf("share_with is required for domain")
			}
			perm.Domain = args.ShareWith
		}

		_, err = srv.Permissions.Create(args.FileID, perm).SupportsAllDrives(true).Do()
		if err != nil {
			return nil, struct{}{}, err
		}

		return NewToolResultText(fmt.Sprintf("Successfully shared file '%s'.", args.FileID)), struct{}{}, nil
	}
}

type UpdateDriveFileInput struct {
	UserGoogleEmail string `json:"user_google_email" jsonschema:"The user's Google email address. Required."`
	FileID          string `json:"file_id" jsonschema:"The ID of the file to update."`
	Name            string `json:"name,omitempty" jsonschema:"New name for the file."`
	Description     string `json:"description,omitempty" jsonschema:"New description for the file."`
	Starred         *bool  `json:"starred,omitempty" jsonschema:"Whether to star/unstar the file."`
	Trashed         *bool  `json:"trashed,omitempty" jsonschema:"Whether to move file to/from trash."`
}

func UpdateDriveFile(authenticator *auth.Authenticator) func(context.Context, *mcp.CallToolRequest, UpdateDriveFileInput) (*mcp.CallToolResult, struct{}, error) {
	return func(ctx context.Context, req *mcp.CallToolRequest, args UpdateDriveFileInput) (*mcp.CallToolResult, struct{}, error) {
		client, err := authenticator.GetClient(ctx, args.UserGoogleEmail)
		if err != nil {
			if err.Error() == "authentication required" {
				msg := authenticator.StartAuthFlow("Google Drive", args.UserGoogleEmail)
				return NewToolResultText(msg), struct{}{}, nil
			}
			return nil, struct{}{}, err
		}

		srv, err := drive.NewService(ctx, option.WithHTTPClient(client))
		if err != nil {
			return nil, struct{}{}, err
		}

		f := &drive.File{}
		if args.Name != "" {
			f.Name = args.Name
		}
		if args.Description != "" {
			f.Description = args.Description
		}
		if args.Starred != nil {
			f.Starred = *args.Starred
		}
		if args.Trashed != nil {
			f.Trashed = *args.Trashed
		}

		updated, err := srv.Files.Update(args.FileID, f).SupportsAllDrives(true).Do()
		if err != nil {
			return nil, struct{}{}, err
		}

		return NewToolResultText(fmt.Sprintf("Successfully updated file '%s' (ID: %s).", updated.Name, updated.Id)), struct{}{}, nil
	}
}

type CopyDriveFileInput struct {
	UserGoogleEmail string `json:"user_google_email" jsonschema:"The user's Google email address. Required."`
	FileID          string `json:"file_id" jsonschema:"The ID of the file to copy."`
	NewName         string `json:"new_name,omitempty" jsonschema:"New name for the copied file."`
	ParentFolderID  string `json:"parent_folder_id,omitempty" jsonschema:"The ID of the folder where the copy should be created."`
}

func CopyDriveFile(authenticator *auth.Authenticator) func(context.Context, *mcp.CallToolRequest, CopyDriveFileInput) (*mcp.CallToolResult, struct{}, error) {
	return func(ctx context.Context, req *mcp.CallToolRequest, args CopyDriveFileInput) (*mcp.CallToolResult, struct{}, error) {
		client, err := authenticator.GetClient(ctx, args.UserGoogleEmail)
		if err != nil {
			if err.Error() == "authentication required" {
				msg := authenticator.StartAuthFlow("Google Drive", args.UserGoogleEmail)
				return NewToolResultText(msg), struct{}{}, nil
			}
			return nil, struct{}{}, err
		}

		srv, err := drive.NewService(ctx, option.WithHTTPClient(client))
		if err != nil {
			return nil, struct{}{}, err
		}

		f := &drive.File{}
		if args.NewName != "" {
			f.Name = args.NewName
		}
		if args.ParentFolderID != "" {
			f.Parents = []string{args.ParentFolderID}
		}

		copied, err := srv.Files.Copy(args.FileID, f).SupportsAllDrives(true).Do()
		if err != nil {
			return nil, struct{}{}, err
		}

		return NewToolResultText(fmt.Sprintf("Successfully copied file. New ID: %s, Name: %s", copied.Id, copied.Name)), struct{}{}, nil
	}
}

type GetDriveFileDownloadUrlInput struct {
	UserGoogleEmail string `json:"user_google_email" jsonschema:"The user's Google email address. Required."`
	FileID          string `json:"file_id" jsonschema:"The Google Drive file ID."`
}

func GetDriveFileDownloadUrl(authenticator *auth.Authenticator) func(context.Context, *mcp.CallToolRequest, GetDriveFileDownloadUrlInput) (*mcp.CallToolResult, struct{}, error) {
	return func(ctx context.Context, req *mcp.CallToolRequest, args GetDriveFileDownloadUrlInput) (*mcp.CallToolResult, struct{}, error) {
		client, err := authenticator.GetClient(ctx, args.UserGoogleEmail)
		if err != nil {
			if err.Error() == "authentication required" {
				msg := authenticator.StartAuthFlow("Google Drive", args.UserGoogleEmail)
				return NewToolResultText(msg), struct{}{}, nil
			}
			return nil, struct{}{}, err
		}

		srv, err := drive.NewService(ctx, option.WithHTTPClient(client))
		if err != nil {
			return nil, struct{}{}, err
		}

		f, err := srv.Files.Get(args.FileID).Fields("webContentLink", "webViewLink", "name").SupportsAllDrives(true).Do()
		if err != nil {
			return nil, struct{}{}, err
		}

		if f.WebContentLink == "" {
			return NewToolResultText(fmt.Sprintf("No download link available for '%s'. It might be a Google Doc/Sheet/Slide which requires export.", f.Name)), struct{}{}, nil
		}

		return NewToolResultText(fmt.Sprintf("Download URL for '%s': %s", f.Name, f.WebContentLink)), struct{}{}, nil
	}
}
