package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"lab9/internal/model"
)

var (
	ErrUnauthorized = errors.New("unauthorized: missing or invalid session token")
	ErrNotFound     = errors.New("resource not found")
	ErrServerDown   = errors.New("server is unavailable")
)

// Config options for initializing an API Client.
type Config struct {
	BaseURL      string
	Timeout      time.Duration
	SessionStore SessionStorage
	ClientID     string
}

// Client is an HTTP API client for interacting with the user management server.
type Client struct {
	baseURL      string
	httpClient   *http.Client
	sessionStore SessionStorage
	clientID     string

	mu      sync.RWMutex
	session *model.SessionInfo
}

// New creates a new Client instance.
func New(cfg Config) (*Client, error) {
	if cfg.BaseURL == "" {
		cfg.BaseURL = "http://localhost:8080"
	}

	parsedURL, err := url.Parse(cfg.BaseURL)
	if err != nil || parsedURL.Scheme == "" || parsedURL.Host == "" {
		return nil, fmt.Errorf("invalid base URL %q: %w", cfg.BaseURL, err)
	}

	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = 10 * time.Second
	}

	transport := &http.Transport{
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 20,
		IdleConnTimeout:     90 * time.Second,
	}

	httpClient := &http.Client{
		Transport: transport,
		Timeout:   timeout,
	}

	store := cfg.SessionStore
	if store == nil {
		store = NewFileSessionStore(".session.json")
	}

	clientID := cfg.ClientID
	if clientID == "" {
		clientID = fmt.Sprintf("client-%d", time.Now().UnixNano()%100000)
	}

	c := &Client{
		baseURL:      strings.TrimRight(cfg.BaseURL, "/"),
		httpClient:   httpClient,
		sessionStore: store,
		clientID:     clientID,
	}

	// Try loading existing session
	if sess, err := store.Load(); err == nil && sess != nil {
		c.session = sess
	}

	return c, nil
}

// ClientID returns the identifier of this client instance.
func (c *Client) ClientID() string {
	return c.clientID
}

// BaseURL returns the configured base URL.
func (c *Client) BaseURL() string {
	return c.baseURL
}

// SetBaseURL updates the target base URL.
func (c *Client) SetBaseURL(u string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.baseURL = strings.TrimRight(u, "/")
}

// Session returns current session info if logged in.
func (c *Client) Session() *model.SessionInfo {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.session == nil {
		return nil
	}
	copySess := *c.session
	return &copySess
}

// IsAuthenticated reports whether the client has an active session token.
func (c *Client) IsAuthenticated() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.session != nil && c.session.Token != ""
}

// SetToken manually assigns a session token (e.g. for testing or pasting).
func (c *Client) SetToken(token string, username string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if token == "" {
		c.session = nil
		return c.sessionStore.Clear()
	}

	sess := &model.SessionInfo{
		Token:     token,
		Username:  username,
		ServerURL: c.baseURL,
		LoggedAt:  time.Now(),
		ExpiresAt: time.Now().Add(24 * time.Hour),
	}
	c.session = sess
	return c.sessionStore.Save(sess)
}

// Health checks if the server is up and reachable.
func (c *Client) Health(ctx context.Context) (map[string]any, error) {
	req, err := c.newRequest(ctx, http.MethodGet, "/health", nil)
	if err != nil {
		return nil, err
	}

	var result map[string]any
	if err := c.do(req, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// Login authenticates with username and password against the server, storing the received session token.
func (c *Client) Login(ctx context.Context, username, password string) (*model.LoginResponse, error) {
	payload := model.LoginRequest{
		Username: username,
		Password: password,
	}

	req, err := c.newRequest(ctx, http.MethodPost, "/auth/login", payload)
	if err != nil {
		return nil, err
	}

	var resp model.LoginResponse
	if err := c.do(req, &resp); err != nil {
		return nil, err
	}

	c.mu.Lock()
	sess := &model.SessionInfo{
		Token:     resp.Token,
		Username:  resp.Username,
		ServerURL: c.baseURL,
		LoggedAt:  time.Now(),
		ExpiresAt: resp.ExpiresAt,
	}
	c.session = sess
	_ = c.sessionStore.Save(sess)
	c.mu.Unlock()

	return &resp, nil
}

// Logout clears the local session and notifies the server if supported.
func (c *Client) Logout(ctx context.Context) error {
	c.mu.Lock()
	token := ""
	if c.session != nil {
		token = c.session.Token
	}
	c.session = nil
	_ = c.sessionStore.Clear()
	c.mu.Unlock()

	if token != "" {
		// Attempt notification to server (best-effort)
		if req, err := c.newRequest(ctx, http.MethodPost, "/auth/logout", nil); err == nil {
			req.Header.Set("Authorization", "Bearer "+token)
			resp, err := c.httpClient.Do(req)
			if err == nil {
				_ = resp.Body.Close()
			}
		}
	}
	return nil
}

// ListUsers queries users with optional filtering and pagination.
func (c *Client) ListUsers(ctx context.Context, filter model.UserFilter, pagination model.Pagination) (*model.PaginatedResponse[model.User], error) {
	vals := url.Values{}
	if pagination.Page > 0 {
		vals.Set("page", strconv.Itoa(pagination.Page))
	}
	if pagination.Limit > 0 {
		vals.Set("limit", strconv.Itoa(pagination.Limit))
	}
	if filter.Name != "" {
		vals.Set("name", filter.Name)
	}
	if filter.Email != "" {
		vals.Set("email", filter.Email)
	}
	if filter.MinAge != nil {
		vals.Set("min_age", strconv.Itoa(*filter.MinAge))
	}
	if filter.MaxAge != nil {
		vals.Set("max_age", strconv.Itoa(*filter.MaxAge))
	}

	path := "/users"
	if qs := vals.Encode(); qs != "" {
		path += "?" + qs
	}

	req, err := c.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var result model.PaginatedResponse[model.User]
	if err := c.do(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetUser fetches a single user by ID.
func (c *Client) GetUser(ctx context.Context, id int64) (*model.User, error) {
	if id <= 0 {
		return nil, errors.New("user ID must be positive")
	}

	req, err := c.newRequest(ctx, http.MethodGet, fmt.Sprintf("/users/%d", id), nil)
	if err != nil {
		return nil, err
	}

	var user model.User
	if err := c.do(req, &user); err != nil {
		return nil, err
	}
	return &user, nil
}

// CreateUser sends a request to register a new user.
func (c *Client) CreateUser(ctx context.Context, input model.CreateUserRequest) (*model.User, error) {
	req, err := c.newRequest(ctx, http.MethodPost, "/users", input)
	if err != nil {
		return nil, err
	}

	var created model.User
	if err := c.do(req, &created); err != nil {
		return nil, err
	}
	return &created, nil
}

// UpdateUser sends a request to update an existing user by ID.
func (c *Client) UpdateUser(ctx context.Context, id int64, input model.UpdateUserRequest) (*model.User, error) {
	if id <= 0 {
		return nil, errors.New("user ID must be positive")
	}

	req, err := c.newRequest(ctx, http.MethodPut, fmt.Sprintf("/users/%d", id), input)
	if err != nil {
		return nil, err
	}

	var updated model.User
	if err := c.do(req, &updated); err != nil {
		return nil, err
	}
	return &updated, nil
}

// DeleteUser removes a user by ID.
func (c *Client) DeleteUser(ctx context.Context, id int64) error {
	if id <= 0 {
		return errors.New("user ID must be positive")
	}

	req, err := c.newRequest(ctx, http.MethodDelete, fmt.Sprintf("/users/%d", id), nil)
	if err != nil {
		return err
	}

	return c.do(req, nil)
}

// newRequest constructs an *http.Request with appropriate headers and authentication.
func (c *Client) newRequest(ctx context.Context, method, path string, body any) (*http.Request, error) {
	c.mu.RLock()
	targetURL := c.baseURL + path
	token := ""
	if c.session != nil {
		token = c.session.Token
	}
	c.mu.RUnlock()

	var bodyReader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to encode request payload: %w", err)
		}
		bodyReader = bytes.NewReader(b)
	}

	req, err := http.NewRequestWithContext(ctx, method, targetURL, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP request: %w", err)
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-Client-ID", c.clientID)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	// Attach session token in standard Authorization header and X-Session-Token header
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("X-Session-Token", token)
	}

	return req, nil
}

// do executes an HTTP request and decodes the response or handles errors.
func (c *Client) do(req *http.Request, target any) error {
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrServerDown, err)
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response body: %w", err)
	}

	// Success status codes: 200 OK, 201 Created, 204 No Content
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		if target == nil || resp.StatusCode == http.StatusNoContent || len(bodyBytes) == 0 {
			return nil
		}
		if err := json.Unmarshal(bodyBytes, target); err != nil {
			return fmt.Errorf("failed to parse JSON response: %w", err)
		}
		return nil
	}

	// Handle Unauthorized (401)
	if resp.StatusCode == http.StatusUnauthorized {
		c.mu.Lock()
		c.session = nil
		_ = c.sessionStore.Clear()
		c.mu.Unlock()
		return ErrUnauthorized
	}

	// Handle Not Found (404)
	if resp.StatusCode == http.StatusNotFound {
		var apiErr model.APIError
		if err := json.Unmarshal(bodyBytes, &apiErr); err == nil && apiErr.ErrorMsg != "" {
			return &apiErr
		}
		return ErrNotFound
	}

	// Try unmarshaling structured error response
	var apiErr model.APIError
	if err := json.Unmarshal(bodyBytes, &apiErr); err == nil && (apiErr.ErrorMsg != "" || apiErr.Code != 0) {
		if apiErr.Code == 0 {
			apiErr.Code = resp.StatusCode
		}
		return &apiErr
	}

	// Fallback to plain status error
	return &model.APIError{
		Code:     resp.StatusCode,
		ErrorMsg: fmt.Sprintf("HTTP %s: %s", resp.Status, strings.TrimSpace(string(bodyBytes))),
	}
}
