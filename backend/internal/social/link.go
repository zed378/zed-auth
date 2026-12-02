package social

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

// LinkStartLifetime bounds how long a single-use hosted link-start handle from
// POST /v1/me/identities/{provider}/link remains valid.
const LinkStartLifetime = 5 * time.Minute

// LinkStart binds an authenticated linking start request to the caller's user,
// organization, session, and target provider before the browser hits the hosted
// start endpoint.
type LinkStart struct {
	UserID    string    `json:"user_id"`
	OrgID     string    `json:"org_id"`
	SessionID string    `json:"session_id"`
	Provider  Provider  `json:"provider"`
	ExpiresAt time.Time `json:"expires_at"`
}

// LinkStartStore issues and consumes single-use hosted link-start tokens in
// Redis under a hashed key so raw handles never sit at rest in Redis.
type LinkStartStore struct {
	client stateRedis
	now    func() time.Time
}

// NewLinkStartStore constructs a LinkStartStore backed by Redis.
func NewLinkStartStore(client redis.UniversalClient) *LinkStartStore {
	return &LinkStartStore{client: client, now: time.Now}
}

// Issue creates and stores a single-use link-start handle and returns the opaque
// plaintext token for inclusion in the hosted start URL.
func (s *LinkStartStore) Issue(ctx context.Context, start LinkStart) (string, error) {
	if !validLinkStart(start) {
		return "", ErrInvalidStateBinding
	}
	if s == nil || s.client == nil {
		return "", ErrStateUnavailable
	}
	token, err := randomStateToken()
	if err != nil {
		return "", ErrStateUnavailable
	}
	start.ExpiresAt = s.now().UTC().Add(LinkStartLifetime)
	raw, err := json.Marshal(start)
	if err != nil {
		return "", ErrStateUnavailable
	}
	ok, err := s.client.SetNX(ctx, linkStartKey(token), raw, LinkStartLifetime).Result()
	if err != nil || !ok {
		return "", ErrStateUnavailable
	}
	return token, nil
}

// Consume atomically reads and deletes a link-start handle and validates that
// it matches the expected provider and live browser session identity.
func (s *LinkStartStore) Consume(ctx context.Context, token string, provider Provider, userID, orgID, sessionID string) (LinkStart, error) {
	if !validStateToken(token) || !provider.Valid() {
		return LinkStart{}, ErrInvalidState
	}
	if s == nil || s.client == nil {
		return LinkStart{}, ErrStateUnavailable
	}
	raw, err := s.client.GetDel(ctx, linkStartKey(token)).Result()
	if errors.Is(err, redis.Nil) {
		return LinkStart{}, ErrInvalidState
	}
	if err != nil {
		return LinkStart{}, ErrStateUnavailable
	}
	if len(raw) > 2048 {
		return LinkStart{}, ErrInvalidState
	}
	var start LinkStart
	if json.Unmarshal([]byte(raw), &start) != nil || !validLinkStart(start) {
		return LinkStart{}, ErrInvalidState
	}
	now := s.now()
	if !start.ExpiresAt.After(now) || start.ExpiresAt.After(now.Add(LinkStartLifetime)) {
		return LinkStart{}, ErrInvalidState
	}
	if start.Provider != provider || start.UserID != userID || start.OrgID != orgID || start.SessionID != sessionID {
		return LinkStart{}, ErrInvalidState
	}
	return start, nil
}

func validLinkStart(start LinkStart) bool {
	userUUID, errU := uuid.Parse(start.UserID)
	orgUUID, errO := uuid.Parse(start.OrgID)
	sessUUID, errS := uuid.Parse(start.SessionID)
	return errU == nil && userUUID != uuid.Nil &&
		errO == nil && orgUUID != uuid.Nil &&
		errS == nil && sessUUID != uuid.Nil &&
		start.Provider.Valid()
}

func linkStartKey(token string) string {
	digest := sha256.Sum256([]byte(token))
	return "social:link_start:" + hex.EncodeToString(digest[:])
}
