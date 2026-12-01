package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type Client struct {
	BaseURL    string
	Token      string
	HTTPClient *http.Client
}

func NewClient(baseURL string) *Client {
	return &Client{
		BaseURL: baseURL,
		HTTPClient: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
}

func (c *Client) Request(
	method string,
	endpoint string,
	data any,
	result any,
) error {

	var body bytes.Buffer

	if data != nil {
		if err := json.NewEncoder(&body).Encode(data); err != nil {
			return err
		}
	}

	req, err := http.NewRequest(
		method,
		c.BaseURL+endpoint,
		&body,
	)

	if err != nil {
		return err
	}

	req.Header.Set("Accept", "application/json")

	if data != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	if c.Token != "" {
		req.Header.Set(
			"Authorization",
			"Bearer "+c.Token,
		)
	}

	response, err := c.HTTPClient.Do(req)

	if err != nil {
		return fmt.Errorf("serveur inaccessible : %w", err)
	}

	defer response.Body.Close()

	if response.StatusCode < 200 || response.StatusCode >= 300 {

		var apiError struct {
			Message string `json:"message"`
		}

		json.NewDecoder(response.Body).Decode(&apiError)

		return fmt.Errorf(
			"HTTP %d : %s",
			response.StatusCode,
			apiError.Message,
		)
	}

	if result != nil {
		return json.NewDecoder(response.Body).Decode(result)
	}

	return nil
}
