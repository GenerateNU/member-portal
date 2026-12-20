package portal

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
)

type Profile struct {
	NUID           string   `json:"nuid"`
	Email          string   `json:"email"`
	FullName       string   `json:"full_name"`
	Roles          []string `json:"roles"`
	Major          string   `json:"major,omitempty"`
	GraduationYear int      `json:"graduation_year,omitempty"`
	GithubUsername string   `json:"github_username,omitempty"`
}

var ErrNoProfile = errors.New("no portal profile for this account")

type Client struct {
	baseURL string
	http    *http.Client
}

func NewClient(baseURL string) *Client {
	return &Client{baseURL: baseURL, http: &http.Client{Timeout: 10 * time.Second}}
}

func (c *Client) ProfileForToken(ctx context.Context, token string) (*Profile, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/users/me", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")

	res, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("portal /users/me: %w", err)
	}
	defer res.Body.Close()

	switch res.StatusCode {
	case http.StatusOK:
		var p Profile
		if err := json.NewDecoder(res.Body).Decode(&p); err != nil {
			return nil, fmt.Errorf("portal /users/me: decoding: %w", err)
		}
		return &p, nil
	case http.StatusNotFound:
		return nil, ErrNoProfile
	default:
		return nil, fmt.Errorf("portal /users/me: status %d", res.StatusCode)
	}
}
