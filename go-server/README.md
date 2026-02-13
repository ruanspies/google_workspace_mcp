# Google Workspace MCP Server (Go Port)

This is a Go port of the Google Workspace MCP Server.

## Prerequisites

- Go 1.24+
- Google Cloud Project with OAuth 2.0 credentials

## Installation

```bash
cd go-server
go mod tidy
go build -o google-workspace-mcp ./cmd/server
```

## Configuration

Set the following environment variables:

```bash
export GOOGLE_OAUTH_CLIENT_ID="your-client-id"
export GOOGLE_OAUTH_CLIENT_SECRET="your-secret"
```

For Google Custom Search (PSE):
```bash
export GOOGLE_PSE_API_KEY="your-api-key"
export GOOGLE_PSE_ENGINE_ID="your-engine-id"
```

Optionally:
```bash
export WORKSPACE_MCP_BASE_URI="http://localhost:8000"
export WORKSPACE_EXTERNAL_URL="https://your-domain.com" # if behind proxy
```

## Usage

### Stdio Mode (Default)

```bash
./google-workspace-mcp
```

### HTTP/SSE Mode

```bash
./google-workspace-mcp --transport sse --port 8000
```

## Supported Tools

- **Calendar**: `list_calendars`, `get_events`
- **Gmail**: `search_gmail_messages`, `get_gmail_message_content`, `send_gmail_message`, `modify_gmail_message_labels`, `list_gmail_labels`
- **Drive**: `search_drive_files`, `get_drive_file_content`, `create_drive_file`, `list_drive_items`, `share_drive_file`
- **Docs**: `get_doc_content`, `create_doc`, `modify_doc_text`
- **Sheets**: `list_spreadsheets`, `read_sheet_values`, `modify_sheet_values`, `create_spreadsheet`
- **Chat**: `list_spaces`, `get_messages`, `send_message`
- **Tasks**: `list_task_lists`, `list_tasks`, `create_task`, `update_task`, `delete_task`
- **Slides**: `create_presentation`, `get_presentation`
- **Forms**: `create_form`, `get_form`
- **Search**: `search_custom`
- **Apps Script**: `list_script_projects`, `create_script_project`
- **Auth**: `start_google_auth`
