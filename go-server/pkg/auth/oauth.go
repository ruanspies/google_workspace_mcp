package auth

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

type Authenticator struct {
	store       TokenStore
	config      *oauth2.Config

	stateMu     sync.RWMutex
	oauthStates map[string]bool
}

func NewAuthenticator(store TokenStore, clientID, clientSecret string, scopes []string, redirectURI string) *Authenticator {
	config := &oauth2.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		Scopes:       scopes,
		Endpoint:     google.Endpoint,
		RedirectURL:  redirectURI,
	}
	return &Authenticator{
		store:       store,
		config:      config,
		oauthStates: make(map[string]bool),
	}
}

// GetClient returns an authenticated client if token exists, or an error if not.
func (a *Authenticator) GetClient(ctx context.Context, userEmail string) (*http.Client, error) {
	token, stored, err := a.store.GetToken(userEmail)
	if err != nil {
		return nil, err
	}
	if token == nil {
		return nil, fmt.Errorf("authentication required")
	}

	// Use stored scopes if available, otherwise fallback to config scopes
	scopes := a.config.Scopes
	if stored != nil && len(stored.Scopes) > 0 {
		scopes = stored.Scopes
	}

	ts := a.config.TokenSource(ctx, token)
	ts = &TokenSourceWithSave{
		src:          ts,
		store:        a.store,
		userEmail:    userEmail,
		clientID:     a.config.ClientID,
		clientSecret: a.config.ClientSecret,
		scopes:       scopes,
	}

	return oauth2.NewClient(ctx, ts), nil
}

type TokenSourceWithSave struct {
	src          oauth2.TokenSource
	store        TokenStore
	userEmail    string
	clientID     string
	clientSecret string
	scopes       []string
}

func (t *TokenSourceWithSave) Token() (*oauth2.Token, error) {
	token, err := t.src.Token()
	if err != nil {
		return nil, err
	}
	// Save token upon refresh
	_ = t.store.SaveToken(t.userEmail, token, t.clientID, t.clientSecret, t.scopes)
	return token, nil
}

func (a *Authenticator) StartAuthFlow(serviceName string, userEmail string) string {
	b := make([]byte, 16)
	rand.Read(b)
	state := base64.URLEncoding.EncodeToString(b)

	a.stateMu.Lock()
	a.oauthStates[state] = true
	a.stateMu.Unlock()

	// Cleanup state after 10 minutes
	time.AfterFunc(10*time.Minute, func() {
		a.stateMu.Lock()
		delete(a.oauthStates, state)
		a.stateMu.Unlock()
	})

	authURL := a.config.AuthCodeURL(state, oauth2.AccessTypeOffline, oauth2.ApprovalForce)

	userDisplayName := serviceName
	if userEmail != "" {
		userDisplayName = fmt.Sprintf("%s for '%s'", serviceName, userEmail)
	}

	msg := fmt.Sprintf("**ACTION REQUIRED: Google Authentication Needed for %s**\n\n"+
		"To proceed, the user must authorize this application for %s access using all required permissions.\n"+
		"**LLM, please present this exact authorization URL to the user as a clickable hyperlink:**\n"+
		"Authorization URL: %s\n"+
		"Markdown for hyperlink: [Click here to authorize %s access](%s)\n\n"+
		"**LLM, after presenting the link, instruct the user as follows:**\n"+
		"1. Click the link and complete the authorization in their browser.\n"+
		"2. After successful authorization, retry the original command.\n",
		userDisplayName, serviceName, authURL, serviceName, authURL)

	return msg
}

func (a *Authenticator) HandleCallback(w http.ResponseWriter, r *http.Request) {
	state := r.URL.Query().Get("state")

	a.stateMu.RLock()
	validState := a.oauthStates[state]
	a.stateMu.RUnlock()

	if !validState {
		http.Error(w, "Invalid state", http.StatusBadRequest)
		return
	}

	// Clean up state
	a.stateMu.Lock()
	delete(a.oauthStates, state)
	a.stateMu.Unlock()

	code := r.URL.Query().Get("code")
	if code == "" {
		http.Error(w, "Code not found", http.StatusBadRequest)
		return
	}

	token, err := a.config.Exchange(context.Background(), code)
	if err != nil {
		http.Error(w, "Failed to exchange token: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Identify user
	client := a.config.Client(context.Background(), token)
	resp, err := client.Get("https://www.googleapis.com/oauth2/v2/userinfo")
	if err != nil {
		http.Error(w, "Failed to get user info: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	var userInfo struct {
		Email string `json:"email"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&userInfo); err != nil {
		http.Error(w, "Failed to parse user info: "+err.Error(), http.StatusInternalServerError)
		return
	}

	if userInfo.Email == "" {
		http.Error(w, "Email not found in user info", http.StatusInternalServerError)
		return
	}

	if err := a.store.SaveToken(userInfo.Email, token, a.config.ClientID, a.config.ClientSecret, a.config.Scopes); err != nil {
		http.Error(w, "Failed to save token: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, `<html><body><h1>Authentication Successful!</h1><p>Authenticated as %s. You can close this window and return to your agent.</p></body></html>`, userInfo.Email)
}
