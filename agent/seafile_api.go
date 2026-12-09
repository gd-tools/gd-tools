package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
)

const seafileAdminAPI = "/api/v2.1/admin/"

type seafileAPI struct {
	client *http.Client
	origin string
	token  string
}

func (api *seafileAPI) request(ctx context.Context, path string, form url.Values, result any) error {
	method := http.MethodGet
	var body io.Reader
	if form != nil {
		method = http.MethodPost
		body = strings.NewReader(form.Encode())
	}
	req, err := http.NewRequestWithContext(ctx, method, api.origin+path, body)
	if err != nil {
		return fmt.Errorf("invalid Seafile API request")
	}
	req.Header.Set("Accept", "application/json")
	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	if api.token != "" {
		req.Header.Set("Authorization", "Bearer "+api.token)
	}

	// HTTP errors and responses can contain credentials echoed by Seahub.
	resp, err := api.client.Do(req)
	if err != nil {
		return seafileHTTPError(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("Seafile API returned HTTP %d", resp.StatusCode)
	}
	const maxBody = 8 << 20
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxBody+1))
	if err != nil {
		return seafileHTTPError(err)
	}
	data = []byte(strings.TrimSpace(string(data)))
	if len(data) > maxBody || string(data) == "null" || json.Unmarshal(data, result) != nil {
		return fmt.Errorf("invalid Seafile API response")
	}
	return nil
}

func seafileHTTPError(err error) error {
	if errors.Is(err, context.Canceled) {
		return context.Canceled
	}
	var networkError net.Error
	if errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &networkError) && networkError.Timeout()) {
		return fmt.Errorf("Seafile API request timed out")
	}
	return fmt.Errorf("Seafile API HTTP communication failed")
}

func (api *seafileAPI) authenticate(ctx context.Context, email, password string) error {
	if email == "" || password == "" {
		return fmt.Errorf("missing Seafile administrator credentials")
	}
	var response struct {
		Token string `json:"token"`
	}
	if err := api.request(ctx, "/api2/auth-token/", url.Values{"username": {email}, "password": {password}}, &response); err != nil {
		return err
	}
	if response.Token == "" || strings.ContainsAny(response.Token, " \t\r\n") {
		return fmt.Errorf("invalid Seafile account token")
	}
	api.token = response.Token
	return nil
}

type seafileUserEntry struct {
	ID    string `json:"email"`
	Email string `json:"contact_email"`
}

type seafileGroupEntry struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type seafileLibraryEntry struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Owner string `json:"owner"`
}

type seafileShareEntry struct {
	Group      int    `json:"group_id"`
	Permission string `json:"permission"`
	Admin      bool   `json:"is_admin"`
}

type seafileMemberWrite struct {
	Success []seafileUserEntry `json:"success"`
	Failed  []json.RawMessage  `json:"failed"`
}

type seafileShareWrite struct {
	Success []seafileShareEntry `json:"success"`
	Failed  []json.RawMessage   `json:"failed"`
}
