package slack

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const APIURL = "https://slack.com/api"

type Client struct {
	apiURL string
	token  string
	http   *http.Client
}

func NewClient(apiURL, token string) *Client {
	return &Client{apiURL: apiURL, token: token, http: &http.Client{Timeout: 10 * time.Second}}
}

func (c *Client) PostMessage(ctx context.Context, channelOrUserID, text string) error {
	body, err := json.Marshal(map[string]any{"channel": channelOrUserID, "text": text, "unfurl_links": false})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.apiURL+"/chat.postMessage", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	return c.send(req, nil)
}

func (c *Client) DirectMessage(ctx context.Context, email, text string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.apiURL+"/users.lookupByEmail?email="+url.QueryEscape(email), nil)
	if err != nil {
		return err
	}
	var found struct {
		User struct {
			ID string `json:"id"`
		} `json:"user"`
	}
	if err := c.send(req, &found); err != nil {
		return err
	}
	return c.PostMessage(ctx, found.User.ID, text)
}

func (c *Client) send(req *http.Request, out any) error {
	req.Header.Set("Authorization", "Bearer "+c.token)
	res, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	var raw json.RawMessage
	if err := json.NewDecoder(res.Body).Decode(&raw); err != nil {
		return fmt.Errorf("slack %s: status %d: %w", req.URL.Path, res.StatusCode, err)
	}
	var result struct {
		OK    bool   `json:"ok"`
		Error string `json:"error"`
	}
	if err := json.Unmarshal(raw, &result); err != nil {
		return err
	}
	if !result.OK {
		return fmt.Errorf("slack %s: %s", req.URL.Path, result.Error)
	}
	if out == nil {
		return nil
	}
	return json.Unmarshal(raw, out)
}

func Escape(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(s)
}
