package auth

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"golang.org/x/oauth2"
)

// StoredCredential matches the JSON structure of the Python implementation
type StoredCredential struct {
	Token        string   `json:"token,omitempty"`
	RefreshToken string   `json:"refresh_token,omitempty"`
	TokenURI     string   `json:"token_uri,omitempty"`
	ClientID     string   `json:"client_id,omitempty"`
	ClientSecret string   `json:"client_secret,omitempty"`
	Scopes       []string `json:"scopes,omitempty"`
	Expiry       string   `json:"expiry,omitempty"` // ISO8601 string
}

type TokenStore interface {
	GetToken(userEmail string) (*oauth2.Token, *StoredCredential, error)
	SaveToken(userEmail string, token *oauth2.Token, clientID, clientSecret string, scopes []string) error
	DeleteToken(userEmail string) error
	ListUsers() ([]string, error)
}

type FileTokenStore struct {
	baseDir string
	mu      sync.RWMutex
}

func NewFileTokenStore(baseDir string) (*FileTokenStore, error) {
	if baseDir == "" {
		// Fallback logic
		// 1. WORKSPACE_MCP_CREDENTIALS_DIR
		// 2. GOOGLE_MCP_CREDENTIALS_DIR
		// 3. ~/.google_workspace_mcp/credentials
		// 4. .credentials (cwd)

		baseDir = os.Getenv("WORKSPACE_MCP_CREDENTIALS_DIR")
		if baseDir == "" {
			baseDir = os.Getenv("GOOGLE_MCP_CREDENTIALS_DIR")
		}
		if baseDir == "" {
			home, err := os.UserHomeDir()
			if err == nil {
				baseDir = filepath.Join(home, ".google_workspace_mcp", "credentials")
			} else {
				baseDir = filepath.Join(".", ".credentials")
			}
		}
	}

	// Expand ~
	if strings.HasPrefix(baseDir, "~/") {
		home, _ := os.UserHomeDir()
		baseDir = filepath.Join(home, baseDir[2:])
	}

	// Create directory if it doesn't exist
	if err := os.MkdirAll(baseDir, 0700); err != nil {
		return nil, fmt.Errorf("failed to create credentials directory: %w", err)
	}

	return &FileTokenStore{baseDir: baseDir}, nil
}

func (s *FileTokenStore) getPath(userEmail string) string {
	return filepath.Join(s.baseDir, fmt.Sprintf("%s.json", userEmail))
}

func (s *FileTokenStore) GetToken(userEmail string) (*oauth2.Token, *StoredCredential, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	path := s.getPath(userEmail)
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil, nil // Not found
		}
		return nil, nil, err
	}

	var stored StoredCredential
	if err := json.Unmarshal(data, &stored); err != nil {
		return nil, nil, err
	}

	// Try parsing expiry with multiple layouts
	var expiry time.Time
	if stored.Expiry != "" {
		layouts := []string{
			"2006-01-02T15:04:05.999999",
			time.RFC3339Nano,
			time.RFC3339,
		}
		for _, layout := range layouts {
			if t, err := time.Parse(layout, stored.Expiry); err == nil {
				expiry = t
				break
			}
		}
	}

	token := &oauth2.Token{
		AccessToken:  stored.Token,
		RefreshToken: stored.RefreshToken,
		Expiry:       expiry,
		TokenType:    "Bearer",
	}

	return token, &stored, nil
}

func (s *FileTokenStore) SaveToken(userEmail string, token *oauth2.Token, clientID, clientSecret string, scopes []string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	path := s.getPath(userEmail)

	stored := StoredCredential{
		Token:        token.AccessToken,
		RefreshToken: token.RefreshToken,
		TokenURI:     "https://oauth2.googleapis.com/token", // Default for Google
		ClientID:     clientID,
		ClientSecret: clientSecret,
		Scopes:       scopes,
		Expiry:       token.Expiry.Format("2006-01-02T15:04:05.999999"),
	}

	data, err := json.MarshalIndent(stored, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0600)
}

func (s *FileTokenStore) DeleteToken(userEmail string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	path := s.getPath(userEmail)
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func (s *FileTokenStore) ListUsers() ([]string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	entries, err := os.ReadDir(s.baseDir)
	if err != nil {
		return nil, err
	}

	var users []string
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".json") {
			users = append(users, strings.TrimSuffix(entry.Name(), ".json"))
		}
	}
	sort.Strings(users)
	return users, nil
}
