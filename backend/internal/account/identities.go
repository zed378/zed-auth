package account

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/zed378/zed-auth/backend/internal/api"
	"github.com/zed378/zed-auth/backend/internal/audit"
	"github.com/zed378/zed-auth/backend/internal/authn"
	"github.com/zed378/zed-auth/backend/internal/management"
	"github.com/zed378/zed-auth/backend/internal/social"
	"github.com/zed378/zed-auth/backend/internal/storage/postgres"
)

// ListMyIdentities returns the caller's linked social providers, whether they
// hold a local password, and which configured providers their organization
// allows for linking.
func (h *Handler) ListMyIdentities(
	ctx context.Context, _ api.ListMyIdentitiesRequestObject,
) (api.ListMyIdentitiesResponseObject, error) {
	caller, err := self(ctx)
	if err != nil {
		return nil, err
	}
	if caller.SessionID == "" {
		return nil, management.Fault{
			Class:   management.Forbidden,
			Message: "Listing linked sign-in providers requires a signed-in user session.",
			Reason:  "token has no session",
		}
	}
	if h.Identities == nil {
		return nil, management.Fault{
			Class:   management.Internal,
			Message: "An unexpected error occurred.",
			Reason:  "identity store is not configured on account handler",
		}
	}

	var (
		linked      []social.Identity
		policy      authn.LoginPolicy
		hasPassword bool
	)
	if err := h.DB.WithTenant(ctx, caller.OrgID, func(tx *postgres.Tx) error {
		var err error
		if linked, err = h.Identities.ListForUser(ctx, tx, caller.UserID); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx,
			`SELECT password_hash IS NOT NULL FROM users WHERE id = $1`, caller.UserID).Scan(&hasPassword); err != nil {
			return err
		}
		if h.Policies != nil {
			policy, err = h.Policies.LoginPolicy(ctx, tx, caller.OrgID)
			return err
		}
		policy = authn.DefaultLoginPolicy
		return nil
	}); err != nil {
		return nil, fmt.Errorf("account: reading linked identities: %w", err)
	}

	items := make([]api.LinkedIdentity, 0, len(linked))
	for _, entry := range linked {
		id, err := uuid.Parse(entry.ID)
		if err != nil {
			return nil, fmt.Errorf("account: an identity id is not a uuid: %w", err)
		}
		items = append(items, api.LinkedIdentity{
			Id:       id,
			Provider: api.SocialProvider(entry.Provider),
			LinkedAt: entry.LinkedAt,
		})
	}

	available := make([]api.SocialProvider, 0, len(h.EnabledProviders))
	if h.linkingConfigured() {
		for _, provider := range h.EnabledProviders {
			if provider.Valid() && policy.Allows(string(provider)) {
				available = append(available, api.SocialProvider(provider))
			}
		}
	}

	return api.ListMyIdentities200JSONResponse{
		Identities:         items,
		AvailableProviders: available,
		HasPassword:        hasPassword,
	}, nil
}

// StartMyIdentityLink validates session/policy state and issues a single-use
// same-origin link-start URL bound to the caller's live session.
func (h *Handler) StartMyIdentityLink(
	ctx context.Context, request api.StartMyIdentityLinkRequestObject,
) (api.StartMyIdentityLinkResponseObject, error) {
	caller, err := self(ctx)
	if err != nil {
		return nil, err
	}
	if caller.SessionID == "" {
		return nil, management.Fault{
			Class:   management.Forbidden,
			Message: "Linking a sign-in provider requires a signed-in user session.",
			Reason:  "token has no session",
		}
	}

	provider := social.Provider(request.Provider)
	if !provider.Valid() {
		return nil, management.Fault{
			Class:   management.Invalid,
			Message: "That sign-in provider is not supported.",
			Details: []api.ErrorDetail{{Field: "provider", Issue: "must be google, microsoft, or github"}},
			Reason:  "unsupported social provider",
		}
	}

	// Fail closed when the return destination, issuer, or provider adapter is unset.
	if !h.linkingConfigured() || !h.providerEnabled(provider) {
		return nil, management.Fault{
			Class:   management.Unavailable,
			Message: "Account linking is not available for this provider.",
			Reason:  "linking return URL or provider adapter is unconfigured",
		}
	}

	now := h.now()
	if h.LinkQuota != nil {
		verdict := h.LinkQuota.Consume(ctx, caller.UserID, now)
		if !verdict.Allowed {
			return nil, management.Fault{
				Class:      management.RateLimited,
				Message:    "Too many link attempts. Wait a minute and try again.",
				RetryAfter: verdict.RetryAfter,
				Reason:     "per-account identity link quota exhausted",
			}
		}
	}

	if err := h.DB.WithTenant(ctx, caller.OrgID, func(tx *postgres.Tx) error {
		if err := requireLiveUserSession(ctx, tx, caller, now); err != nil {
			return err
		}
		if h.Policies == nil {
			return management.Fault{
				Class:   management.Unavailable,
				Message: "Account linking policy could not be verified.",
				Reason:  "policy store is not configured",
			}
		}
		policy, err := h.Policies.LoginPolicy(ctx, tx, caller.OrgID)
		if err != nil {
			return err
		}
		if !policy.Allows(string(provider)) {
			return management.Fault{
				Class:   management.Forbidden,
				Message: "Your organization does not allow this sign-in provider.",
				Reason:  "organization login policy disallows provider",
			}
		}
		return nil
	}); err != nil {
		var fault management.Fault
		if errors.As(err, &fault) {
			return nil, err
		}
		return nil, fmt.Errorf("account: verifying identity link preconditions: %w", err)
	}

	handle, err := h.LinkStarts.Issue(ctx, social.LinkStart{
		UserID:    caller.UserID,
		OrgID:     caller.OrgID,
		SessionID: caller.SessionID,
		Provider:  provider,
	})
	if err != nil {
		if errors.Is(err, social.ErrStateUnavailable) {
			return nil, management.Fault{
				Class:   management.Unavailable,
				Message: "Account linking is temporarily unavailable. Try again.",
				Reason:  "link-start state storage unavailable",
			}
		}
		return nil, fmt.Errorf("account: issuing link-start handle: %w", err)
	}

	// No persistent account state changed at link-start; user.identity.linked
	// is written in the callback transaction when linking completes.
	management.Unchanged(ctx)
	target := strings.TrimRight(h.Issuer, "/") + "/login/social/" + string(provider) + "/link?request=" + url.QueryEscape(handle)
	return api.StartMyIdentityLink200JSONResponse{RedirectUrl: target}, nil
}

// UnlinkMyIdentity removes one social provider identity from the caller's account
// as long as another primary sign-in method (local password or another linked
// provider) remains, and records the mutation in the audit log atomically.
func (h *Handler) UnlinkMyIdentity(
	ctx context.Context, request api.UnlinkMyIdentityRequestObject,
) (api.UnlinkMyIdentityResponseObject, error) {
	caller, err := self(ctx)
	if err != nil {
		return nil, err
	}
	if caller.SessionID == "" {
		return nil, management.Fault{
			Class:   management.Forbidden,
			Message: "Removing a sign-in provider requires a signed-in user session.",
			Reason:  "token has no session",
		}
	}

	provider := social.Provider(request.Provider)
	if !provider.Valid() {
		return nil, management.Fault{
			Class:   management.Invalid,
			Message: "That sign-in provider is not supported.",
			Details: []api.ErrorDetail{{Field: "provider", Issue: "must be google, microsoft, or github"}},
			Reason:  "unsupported social provider",
		}
	}
	if h.Identities == nil {
		return nil, management.Fault{
			Class:   management.Internal,
			Message: "An unexpected error occurred.",
			Reason:  "identity store is not configured on account handler",
		}
	}

	now := h.now()
	if err := h.DB.WithTenant(ctx, caller.OrgID, func(tx *postgres.Tx) error {
		if err := requireLiveUserSession(ctx, tx, caller, now); err != nil {
			return err
		}
		unlinked, err := h.Identities.UnlinkByProvider(ctx, tx, caller.UserID, provider)
		switch {
		case errors.Is(err, social.ErrNotFound):
			return management.Fault{
				Class:   management.NotFound,
				Message: "That provider is not linked to your account.",
				Reason:  "provider not linked to caller",
			}
		case errors.Is(err, social.ErrLastIdentity):
			return management.Fault{
				Class:   management.Conflict,
				Message: "You cannot remove your only remaining sign-in method. Set a password or link another provider first.",
				Reason:  "attempting to remove the last primary sign-in method",
			}
		case err != nil:
			return err
		}

		return management.Audit(ctx, h.Audit, tx, audit.Event{
			OrgID:       caller.OrgID,
			ActorUserID: caller.UserID,
			Type:        audit.EventIdentityUnlinked,
			Payload: map[string]any{
				"user_id":     caller.UserID,
				"provider":    string(provider),
				"identity_id": unlinked.ID,
			},
		})
	}); err != nil {
		var fault management.Fault
		if errors.As(err, &fault) {
			return nil, err
		}
		return nil, fmt.Errorf("account: unlinking identity: %w", err)
	}

	return api.UnlinkMyIdentity204Response{}, nil
}

func (h *Handler) linkingConfigured() bool {
	return h.AccountSettingsURL != "" && h.Issuer != "" && h.LinkStarts != nil
}

func (h *Handler) providerEnabled(provider social.Provider) bool {
	return slices.Contains(h.EnabledProviders, provider)
}

func requireLiveUserSession(ctx context.Context, tx *postgres.Tx, caller management.Caller, now any) error {
	var sessionExists int
	err := tx.QueryRow(ctx, `
		SELECT 1 FROM sessions
		 WHERE id = $1 AND user_id = $2 AND revoked_at IS NULL AND expires_at > $3`,
		caller.SessionID, caller.UserID, now).Scan(&sessionExists)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return management.Fault{
			Class:   management.Unauthenticated,
			Message: "Your session has ended. Sign in again.",
			Reason:  "session is missing, revoked, or expired",
		}
	case err != nil:
		return err
	}

	var status string
	if err := tx.QueryRow(ctx, `SELECT status FROM users WHERE id = $1`, caller.UserID).Scan(&status); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return management.Fault{
				Class:   management.Unauthenticated,
				Message: "Your account is unavailable.",
				Reason:  "caller user row missing",
			}
		}
		return err
	}
	if status != "active" {
		return management.Fault{
			Class:   management.Forbidden,
			Message: "Your account cannot perform this action right now.",
			Reason:  "caller account status is " + status,
		}
	}
	return nil
}
