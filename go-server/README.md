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

Currently ported tools:
- **Calendar**: `list_calendars`, `get_events`
- **Auth**: `start_google_auth`

More tools will be ported incrementally.
