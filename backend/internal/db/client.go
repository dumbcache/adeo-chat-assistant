package db

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Client struct {
	baseURL    string
	oauth      *OAuthClient
	httpClient *http.Client
}

func NewClient(
	baseURL string,
	oauth *OAuthClient,
) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		oauth:   oauth,
		httpClient: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
}

type APIError struct {
	StatusCode int
	Body       string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("ORDS request failed: HTTP %d: %s", e.StatusCode, e.Body)
}

func (c *Client) do(
	ctx context.Context,
	method string,
	endpoint string,
	query url.Values,
	body any,
	result any,
) error {
	requestURL := c.baseURL + "/" + strings.TrimLeft(endpoint, "/")

	if query != nil {
		requestURL += "?" + query.Encode()
	}

	var requestBody io.Reader

	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("marshal ORDS request: %w", err)
		}

		requestBody = bytes.NewReader(data)
	}

	req, err := http.NewRequestWithContext(
		ctx,
		method,
		requestURL,
		requestBody,
	)
	if err != nil {
		return fmt.Errorf("create ORDS request: %w", err)
	}

	token, err := c.oauth.AccessToken(ctx)
	if err != nil {
		return fmt.Errorf("get ORDS access token: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")

	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("execute ORDS request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		responseBody, readErr := io.ReadAll(
			io.LimitReader(resp.Body, 1<<20),
		)
		if readErr != nil {
			return fmt.Errorf(
				"ORDS returned HTTP %d; unable to read response body: %w",
				resp.StatusCode,
				readErr,
			)
		}

		return &APIError{
			StatusCode: resp.StatusCode,
			Body:       string(responseBody),
		}
	}

	if result == nil {
		return nil
	}

	if err := json.NewDecoder(resp.Body).Decode(result); err != nil {
		return fmt.Errorf("decode ORDS response: %w", err)
	}

	return nil
}

func pathSegment(value string) string {
	return url.PathEscape(value)
}
