package webhook

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/zed378/zed-auth/backend/internal/observability"
)

const (
	// MaxAttempts includes the initial request.
	MaxAttempts      = 8
	maxResponseDrain = 4096
)

var ErrSigningKeyTooShort = errors.New("webhook signing key must contain at least 32 bytes")

// Endpoint is the material needed for one delivery. SigningKey must be the
// per-endpoint secret recovered by the worker from protected storage.
type Endpoint struct {
	URL        string
	SigningKey []byte
}

// Event is the tenant-scoped, redacted event envelope sent to a receiver.
type Event struct {
	ID        string         `json:"id"`
	OrgID     string         `json:"org_id"`
	Type      string         `json:"type"`
	ActorID   string         `json:"actor_user_id,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
	Data      map[string]any `json:"data"`
}

// Deliver posts one event and returns only the response status. Response
// bodies are intentionally not retained or included in errors: receivers can
// put secrets in error pages, and a delivery log is not a second secret store.
func Deliver(ctx context.Context, policy URLPolicy, endpoint Endpoint, event Event, now time.Time) (int, error) {
	if len(endpoint.SigningKey) < 32 {
		return 0, ErrSigningKeyTooShort
	}
	u, err := parseEndpoint(endpoint.URL)
	if err != nil {
		return 0, err
	}
	if !policy.hostAllowed(u.Hostname()) {
		return 0, errors.New("webhook host is not allow-listed")
	}
	return deliverWithClient(ctx, policy.HTTPClient(), endpoint, event, now)
}

func deliverWithClient(ctx context.Context, client *http.Client, endpoint Endpoint, event Event, now time.Time) (int, error) {
	req, err := buildRequest(ctx, endpoint, event, now)
	if err != nil {
		return 0, err
	}
	response, err := client.Do(req)
	if err != nil {
		return 0, errors.New("webhook delivery request failed")
	}
	defer response.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, maxResponseDrain))
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return response.StatusCode, fmt.Errorf("webhook receiver returned HTTP %d", response.StatusCode)
	}
	return response.StatusCode, nil
}

func buildRequest(ctx context.Context, endpoint Endpoint, event Event, now time.Time) (*http.Request, error) {
	if len(endpoint.SigningKey) < 32 {
		return nil, ErrSigningKeyTooShort
	}
	u, err := parseEndpoint(endpoint.URL)
	if err != nil {
		return nil, err
	}
	clean, err := redactMap(event.Data)
	if err != nil {
		return nil, fmt.Errorf("encode webhook event: %w", err)
	}
	event.Data = clean
	body, err := json.Marshal(event)
	if err != nil {
		return nil, fmt.Errorf("encode webhook event: %w", err)
	}
	timestamp := fmt.Sprintf("%d", now.Unix())
	mac := hmac.New(sha256.New, endpoint.SigningKey)
	_, _ = mac.Write([]byte(timestamp))
	_, _ = mac.Write([]byte("."))
	_, _ = mac.Write(body)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u.String(), bytes.NewReader(body))
	if err != nil {
		return nil, errors.New("webhook request could not be created")
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Zed-Event-ID", event.ID)
	req.Header.Set("X-Zed-Event-Type", event.Type)
	req.Header.Set("X-Zed-Webhook-Timestamp", timestamp)
	req.Header.Set("X-Zed-Webhook-Signature", "v1="+hex.EncodeToString(mac.Sum(nil)))
	return req, nil
}

// RetryDelay returns capped exponential backoff for a 1-based attempt number.
// The queue owner must stop after MaxAttempts; this function does not create an
// unbounded retry path for invalid attempt numbers.
func RetryDelay(attempt int) time.Duration {
	if attempt < 1 || attempt > MaxAttempts {
		return 0
	}
	delay := time.Second
	for i := 1; i < attempt && delay < time.Hour; i++ {
		delay *= 2
	}
	if delay > time.Hour {
		return time.Hour
	}
	return delay
}

func redactMap(input map[string]any) (map[string]any, error) {
	if input == nil {
		return map[string]any{}, nil
	}
	out := make(map[string]any, len(input))
	for key, value := range input {
		if observability.IsSensitiveKey(key) {
			out[key] = observability.Redacted
			continue
		}
		clean, err := redactValue(value)
		if err != nil {
			return nil, err
		}
		out[key] = clean
	}
	return out, nil
}

func redactValue(value any) (any, error) {
	switch v := value.(type) {
	case map[string]any:
		return redactMap(v)
	case []any:
		out := make([]any, len(v))
		for i := range v {
			clean, err := redactValue(v[i])
			if err != nil {
				return nil, err
			}
			out[i] = clean
		}
		return out, nil
	default:
		return value, nil
	}
}
