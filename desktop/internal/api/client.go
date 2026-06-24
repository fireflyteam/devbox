package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
)

// Client talks to the DevBox backend.
type Client struct {
	BaseURL string
	Token   string
	client  *http.Client
}

// NewClient creates a new API client.
func NewClient(baseURL string) *Client {
	return &Client{
		BaseURL: baseURL,
		client:  &http.Client{},
	}
}

// SetToken configures the JWT token.
func (c *Client) SetToken(token string) {
	c.Token = token
}

func (c *Client) request(method, path string, body io.Reader, contentType string) (*http.Response, error) {
	url := c.BaseURL + path
	req, err := http.NewRequest(method, url, body)
	if err != nil {
		return nil, err
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	return c.client.Do(req)
}

func (c *Client) doJSON(method, path string, payload, out interface{}) error {
	var body io.Reader
	if payload != nil {
		data, err := json.Marshal(payload)
		if err != nil {
			return err
		}
		body = bytes.NewReader(data)
	}

	res, err := c.request(method, path, body, "application/json")
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.StatusCode >= 400 {
		msg, _ := io.ReadAll(res.Body)
		return fmt.Errorf("HTTP %d: %s", res.StatusCode, string(msg))
	}

	if out != nil {
		return json.NewDecoder(res.Body).Decode(out)
	}
	return nil
}

// AuthResponse is returned by login/register.
type AuthResponse struct {
	AccessToken string `json:"access_token"`
	User        User   `json:"user"`
}

// User is a DevBox account.
type User struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
}

// Workspace is a sync root.
type Workspace struct {
	ID             string `json:"id"`
	OrganizationID string `json:"organization_id"`
	Name           string `json:"name"`
}

// FileItem is metadata for a file or folder.
type FileItem struct {
	ID         string `json:"id"`
	Type       string `json:"type"`
	Name       string `json:"name"`
	Path       string `json:"path"`
	Size       int64  `json:"size"`
	MimeType   string `json:"mime_type"`
	Checksum   string `json:"checksum"`
	CreatedAt  string `json:"created_at"`
	UpdatedAt  string `json:"updated_at"`
	VersionCount int `json:"version_count"`
}

// TreeEntry is a single node in a workspace Merkle tree.
type TreeEntry struct {
	Path     string `json:"path"`
	Type     string `json:"type"`
	Size     int64  `json:"size"`
	Checksum string `json:"checksum"`
	ItemID   string `json:"item_id"`
}

// TreeDiffResponse is returned by the server tree diff endpoint.
type TreeDiffResponse struct {
	Root    string                 `json:"root"`
	Changed map[string]interface{} `json:"changed"`
	Items   []TreeEntry            `json:"items"`
}

// Login authenticates and stores the token.
func (c *Client) Login(email, password string) (*AuthResponse, error) {
	var res AuthResponse
	err := c.doJSON("POST", "/api/auth/login", map[string]string{
		"email":    email,
		"password": password,
	}, &res)
	if err != nil {
		return nil, err
	}
	c.Token = res.AccessToken
	return &res, nil
}

// ListWorkspaces returns the user's workspaces.
func (c *Client) ListWorkspaces() ([]Workspace, error) {
	var res []Workspace
	err := c.doJSON("GET", "/api/workspaces", nil, &res)
	return res, err
}

// ListItems returns files/folders in a workspace folder.
func (c *Client) ListItems(workspaceID, parentID string) ([]FileItem, error) {
	path := "/api/workspaces/" + workspaceID + "/items"
	if parentID != "" {
		path += "?parent_id=" + parentID
	}
	var res []FileItem
	err := c.doJSON("GET", path, nil, &res)
	return res, err
}

// UploadFile sends a local file to the server.
func (c *Client) UploadFile(workspaceID, parentID, localPath string) (*FileItem, error) {
	file, err := os.Open(localPath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	part, err := writer.CreateFormFile("file", filepath.Base(localPath))
	if err != nil {
		return nil, err
	}
	if _, err := io.Copy(part, file); err != nil {
		return nil, err
	}
	if parentID != "" {
		_ = writer.WriteField("parent_id", parentID)
	}
	writer.Close()

	res, err := c.request("POST", "/api/workspaces/"+workspaceID+"/upload", &buf, writer.FormDataContentType())
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.StatusCode >= 400 {
		msg, _ := io.ReadAll(res.Body)
		return nil, fmt.Errorf("HTTP %d: %s", res.StatusCode, string(msg))
	}

	var item FileItem
	if err := json.NewDecoder(res.Body).Decode(&item); err != nil {
		return nil, err
	}
	return &item, nil
}

// DownloadFile fetches a file's bytes.
func (c *Client) DownloadFile(itemID string) (io.ReadCloser, error) {
	res, err := c.request("GET", "/api/items/"+itemID+"/download", nil, "")
	if err != nil {
		return nil, err
	}
	if res.StatusCode >= 400 {
		res.Body.Close()
		return nil, fmt.Errorf("HTTP %d", res.StatusCode)
	}
	return res.Body, nil
}

// CreateFolder creates a folder on the server.
func (c *Client) CreateFolder(workspaceID, parentID, name string) (*FileItem, error) {
	payload := map[string]string{"name": name}
	if parentID != "" {
		payload["parent_id"] = parentID
	}
	var item FileItem
	err := c.doJSON("POST", "/api/workspaces/"+workspaceID+"/items", payload, &item)
	return &item, err
}

// DiffWorkspaceTree compares the client's tree entries to the server's tree.
func (c *Client) DiffWorkspaceTree(workspaceID string, entries []TreeEntry) (*TreeDiffResponse, error) {
	payload := map[string]interface{}{"entries": entries}
	var res TreeDiffResponse
	err := c.doJSON("POST", "/api/workspaces/"+workspaceID+"/tree/diff", payload, &res)
	return &res, err
}
