package googledrive

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

const (
	APIURL         = "https://www.googleapis.com"
	accessScope    = "https://www.googleapis.com/auth/drive"
	folderMIMEType = "application/vnd.google-apps.folder"
	requestTimeout = 30 * time.Second
)

type Client struct {
	apiURL         string
	parentFolderID string
	http           *http.Client
}

func NewClient(apiURL, parentFolderID string, authorized *http.Client) *Client {
	return &Client{apiURL: apiURL, parentFolderID: parentFolderID, http: authorized}
}

// AuthorizedHTTPClient accepts a service account key or an authorized_user file from gcloud.
func AuthorizedHTTPClient(credentialsJSON string) (*http.Client, error) {
	var file struct {
		Type google.CredentialsType `json:"type"`
	}
	if err := json.Unmarshal([]byte(credentialsJSON), &file); err != nil {
		return nil, errors.New("Google Drive credentials are not valid JSON")
	}
	if file.Type != google.ServiceAccount && file.Type != google.AuthorizedUser {
		return nil, fmt.Errorf("Google Drive credentials have type %q, want service_account or authorized_user", file.Type)
	}
	ctx := context.WithValue(context.Background(), oauth2.HTTPClient, &http.Client{Timeout: requestTimeout})
	credentials, err := google.CredentialsFromJSONWithType(ctx, []byte(credentialsJSON), file.Type, accessScope)
	if err != nil {
		return nil, fmt.Errorf("reading Google Drive credentials: %w", err)
	}
	client := oauth2.NewClient(ctx, credentials.TokenSource)
	client.Timeout = requestTimeout
	return client, nil
}

func (c *Client) CreateFolder(ctx context.Context, name string) (folderID string, err error) {
	folder := map[string]any{"name": name, "mimeType": folderMIMEType, "parents": []string{c.parentFolderID}}
	if folderID, err = c.createdID(c.sendJSON(ctx, http.MethodPost, "/drive/v3/files", folder)); err != nil {
		return "", fmt.Errorf("creating folder: %w", err)
	}
	if _, err = c.sendJSON(ctx, http.MethodPost, filePath(folderID)+"/permissions", map[string]any{"role": "writer", "type": "anyone"}); err != nil {
		return "", errors.Join(fmt.Errorf("sharing folder: %w", err), c.Trash(context.WithoutCancel(ctx), folderID))
	}
	return folderID, nil
}

func (c *Client) UploadFile(ctx context.Context, folderID, filename, contentType string, content []byte) (fileID string, err error) {
	metadata, err := json.Marshal(map[string]any{"name": filename, "mimeType": contentType, "parents": []string{folderID}})
	if err != nil {
		return "", err
	}
	var body bytes.Buffer
	parts := multipart.NewWriter(&body)
	for _, part := range []struct {
		contentType string
		content     []byte
	}{{"application/json; charset=UTF-8", metadata}, {contentType, content}} {
		w, err := parts.CreatePart(textproto.MIMEHeader{"Content-Type": {part.contentType}})
		if err != nil {
			return "", err
		}
		if _, err := w.Write(part.content); err != nil {
			return "", err
		}
	}
	if err := parts.Close(); err != nil {
		return "", err
	}
	fileID, err = c.createdID(c.send(ctx, http.MethodPost, "/upload/drive/v3/files", url.Values{"uploadType": {"multipart"}},
		"multipart/related; boundary="+parts.Boundary(), &body))
	if err != nil {
		return "", fmt.Errorf("uploading file: %w", err)
	}
	return fileID, nil
}

func (c *Client) DownloadFile(ctx context.Context, fileID string) ([]byte, error) {
	return c.send(ctx, http.MethodGet, filePath(fileID), url.Values{"alt": {"media"}}, "", nil)
}

// Trash rather than delete: a shared drive only lets managers delete permanently.
func (c *Client) Trash(ctx context.Context, fileOrFolderID string) error {
	_, err := c.sendJSON(ctx, http.MethodPatch, filePath(fileOrFolderID), map[string]any{"trashed": true})
	return err
}

func (c *Client) FolderURL(folderID string) string {
	return "https://drive.google.com/drive/folders/" + url.PathEscape(folderID)
}

func (c *Client) PreviewURL(fileID string) string {
	return "https://drive.google.com/file/d/" + url.PathEscape(fileID) + "/preview"
}

func filePath(id string) string { return "/drive/v3/files/" + url.PathEscape(id) }

func (c *Client) createdID(response []byte, err error) (string, error) {
	if err != nil {
		return "", err
	}
	var created struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(response, &created); err != nil {
		return "", err
	}
	if created.ID == "" {
		return "", errors.New("Google Drive returned no ID")
	}
	return created.ID, nil
}

func (c *Client) sendJSON(ctx context.Context, method, path string, body any) ([]byte, error) {
	encoded, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	return c.send(ctx, method, path, url.Values{}, "application/json", bytes.NewReader(encoded))
}

func (c *Client) send(ctx context.Context, method, path string, query url.Values, contentType string, body io.Reader) ([]byte, error) {
	query.Set("supportsAllDrives", "true")
	req, err := http.NewRequestWithContext(ctx, method, c.apiURL+path+"?"+query.Encode(), body)
	if err != nil {
		return nil, err
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	res, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	response, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}
	if res.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("Google Drive %s %s: %w", method, path, fs.ErrNotExist)
	}
	if res.StatusCode >= 300 {
		return nil, fmt.Errorf("Google Drive %s %s: status %d: %s", method, path, res.StatusCode, response)
	}
	return response, nil
}
