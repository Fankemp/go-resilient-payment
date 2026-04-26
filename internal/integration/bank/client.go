package bank

import (
	"context"
	"fmt"
	"math"
	"math/rand"
	"net/http"
	"time"
)

type Client struct {
	httpClient *http.Client
	baseURL    string
}

func NewClient(baseURL string, timeout time.Duration) *Client {
	return &Client{
		httpClient: &http.Client{Timeout: timeout},
		baseURL:    baseURL,
	}
}

func (c *Client) IsRetryable(resp *http.Response, err error) bool {
	if err != nil {
		return true
	}
	return resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500
}

func (c *Client) CalculateBackoff(attempt int) time.Duration {
	baseDelay := 500 * time.Millisecond
	backoff := float64(baseDelay) * math.Pow(2, float64(attempt))
	return time.Duration(rand.Int63n(int64(backoff)))
}

func (c *Client) Pay(ctx context.Context, amount float64, name string) error {
	maxRetries := 5

	for attempt := 0; attempt < maxRetries; attempt++ {
		if err := ctx.Err(); err != nil {
			return err
		}

		req, _ := http.NewRequestWithContext(ctx, "POST", c.baseURL+"/pay", nil)
		resp, err := c.httpClient.Do(req)

		if err == nil && resp.StatusCode == http.StatusOK {
			resp.Body.Close()
			return nil
		}

		if !c.IsRetryable(resp, err) {
			if resp != nil {
				return fmt.Errorf("bank returned non-retryable error: %d", resp.StatusCode)
			}
			return fmt.Errorf("network error: %w", err)
		}

		if resp != nil {
			resp.Body.Close()
		}

		wait := c.CalculateBackoff(attempt)
		fmt.Printf("Attempt %d failed, retrying in %v...\n", attempt+1, wait)

		select {
		case <-time.After(wait):
		case <-ctx.Done():
			return ctx.Err()
		}
	}

	return fmt.Errorf("failed to pay after %d retries", maxRetries)
}
