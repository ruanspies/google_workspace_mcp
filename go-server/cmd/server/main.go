package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/taylorwilsdon/google-workspace-mcp-go/pkg/auth"
	"github.com/taylorwilsdon/google-workspace-mcp-go/pkg/server"
	"github.com/taylorwilsdon/google-workspace-mcp-go/pkg/tools/appscript"
	"github.com/taylorwilsdon/google-workspace-mcp-go/pkg/tools/calendar"
	"github.com/taylorwilsdon/google-workspace-mcp-go/pkg/tools/chat"
	"github.com/taylorwilsdon/google-workspace-mcp-go/pkg/tools/docs"
	"github.com/taylorwilsdon/google-workspace-mcp-go/pkg/tools/drive"
	"github.com/taylorwilsdon/google-workspace-mcp-go/pkg/tools/forms"
	"github.com/taylorwilsdon/google-workspace-mcp-go/pkg/tools/gmail"
	"github.com/taylorwilsdon/google-workspace-mcp-go/pkg/tools/search"
	"github.com/taylorwilsdon/google-workspace-mcp-go/pkg/tools/sheets"
	"github.com/taylorwilsdon/google-workspace-mcp-go/pkg/tools/slides"
	"github.com/taylorwilsdon/google-workspace-mcp-go/pkg/tools/tasks"
)

func main() {
	// Load .env
	_ = godotenv.Load() // Ignore error if file doesn't exist

	transport := flag.String("transport", "stdio", "Transport mode: stdio or streamable-http")
	port := flag.Int("port", 8000, "Port for HTTP/SSE server")
	flag.Parse()

	clientID := os.Getenv("GOOGLE_OAUTH_CLIENT_ID")
	clientSecret := os.Getenv("GOOGLE_OAUTH_CLIENT_SECRET")

	if clientID == "" || clientSecret == "" {
		log.Printf("Warning: GOOGLE_OAUTH_CLIENT_ID or GOOGLE_OAUTH_CLIENT_SECRET not set.")
	}

	store, err := auth.NewFileTokenStore("") // Default path
	if err != nil {
		log.Fatalf("Failed to create token store: %v", err)
	}

	baseURI := os.Getenv("WORKSPACE_MCP_BASE_URI")
	if baseURI == "" {
		baseURI = fmt.Sprintf("http://localhost:%d", *port)
	}

	// If external URL is set, use it for redirect
	externalURL := os.Getenv("WORKSPACE_EXTERNAL_URL")
	redirectURI := os.Getenv("GOOGLE_OAUTH_REDIRECT_URI")

	if redirectURI == "" {
		if externalURL != "" {
			redirectURI = fmt.Sprintf("%s/oauth2callback", externalURL)
		} else {
			redirectURI = fmt.Sprintf("%s/oauth2callback", baseURI)
		}
	}

	authenticator := auth.NewAuthenticator(store, clientID, clientSecret, auth.GetScopesForTools(nil), redirectURI)

	wsServer := server.NewWorkspaceServer(authenticator, *port, baseURI)

	// Register tools
	auth.RegisterTools(wsServer.MCPServer, authenticator)
	calendar.Register(wsServer.MCPServer, authenticator)
	gmail.Register(wsServer.MCPServer, authenticator)
	drive.Register(wsServer.MCPServer, authenticator)
	docs.Register(wsServer.MCPServer, authenticator)
	sheets.Register(wsServer.MCPServer, authenticator)
	chat.Register(wsServer.MCPServer, authenticator)
	tasks.Register(wsServer.MCPServer, authenticator)
	slides.Register(wsServer.MCPServer, authenticator)
	forms.Register(wsServer.MCPServer, authenticator)
	search.Register(wsServer.MCPServer, authenticator)
	appscript.Register(wsServer.MCPServer, authenticator)

	if *transport == "streamable-http" || *transport == "sse" {
		log.Printf("Starting HTTP server on :%d", *port)

		sseHandler := mcp.NewSSEHandler(func(r *http.Request) *mcp.Server {
			return wsServer.MCPServer
		}, nil)

		mux := http.NewServeMux()
		mux.Handle("/mcp", sseHandler)

		// Register callback
		mux.HandleFunc("/oauth2callback", authenticator.HandleCallback)
		mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("OK"))
		})

        log.Fatal(http.ListenAndServe(fmt.Sprintf(":%d", *port), mux))
	} else {
		log.Printf("Starting Stdio server")
        // Start callback server in background
		wsServer.StartCallbackServer()

		if err := wsServer.MCPServer.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
			log.Fatalf("Server error: %v", err)
		}
	}
}
