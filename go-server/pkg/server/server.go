package server

import (
	"fmt"
	"log"
	"net/http"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/taylorwilsdon/google-workspace-mcp-go/pkg/auth"
)

type WorkspaceServer struct {
	MCPServer *mcp.Server
	Auth      *auth.Authenticator
	Port      int
	BaseURI   string
}

func NewWorkspaceServer(auth *auth.Authenticator, port int, baseURI string) *WorkspaceServer {
	s := &WorkspaceServer{
		MCPServer: mcp.NewServer(&mcp.Implementation{
			Name:    "google-workspace",
			Version: "0.1.0",
		}, &mcp.ServerOptions{
            // Add any options if needed, e.g. Logger
        }),
		Auth:    auth,
		Port:    port,
		BaseURI: baseURI,
	}
	return s
}

func (s *WorkspaceServer) StartCallbackServer() {
	mux := http.NewServeMux()
	mux.HandleFunc("/oauth2callback", s.Auth.HandleCallback)
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	addr := fmt.Sprintf(":%d", s.Port)
	srv := &http.Server{
		Addr:    addr,
		Handler: mux,
	}

	go func() {
		log.Printf("Starting callback server on %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("Callback server error: %v", err)
		}
	}()
}
