package webhook

import (
	"context"
	"database/sql"
	"encoding/base64"
	"errors"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/zed378/zed-auth/backend/internal/api"
	"github.com/zed378/zed-auth/backend/internal/audit"
	"github.com/zed378/zed-auth/backend/internal/management"
	"github.com/zed378/zed-auth/backend/internal/storage/postgres"
	"slices"
	"strconv"
)

// EndpointStore keeps mutations and their audit records in the same tenant transaction.
type EndpointStore interface {
	CreateEndpoint(context.Context, string, string, []string) (EndpointRecord, []byte, error)
	GetEndpoint(context.Context, string, string) (EndpointRecord, error)
	ListEndpointsPage(context.Context, string, management.Cursor, int) ([]EndpointRecord, error)
	UpdateEndpoint(context.Context, string, string, string, []string, string) error
	DeleteEndpoint(context.Context, string, string) error
	ListDeliveries(context.Context, string, string, int) ([]DeliveryRecord, error)
	WithEndpointTransaction(context.Context, string, func(EndpointStore, *postgres.Tx) error) error
}
type Handler struct {
	Store  EndpointStore
	Policy URLPolicy
	Audit  management.Recorder
}

func (h *Handler) check(ctx context.Context, org string, mutation, urlChange bool) error {
	caller, ok := management.CallerFrom(ctx)
	scope, _ := management.ScopeFrom(ctx)
	if !ok || scope != org || !management.Authorize(caller, management.Requirement{Role: management.OrgAdmin, Scope: management.ScopeOrganization}, management.Target{OrgID: org}).Allowed {
		return management.Fault{Class: management.NotFound, Message: "The requested resource was not found."}
	}
	if h == nil || h.Store == nil {
		return unavailable()
	}
	if store, ok := h.Store.(*Store); ok {
		if store.ready() != nil {
			return unavailable()
		}
	}
	if mutation && h.Audit == nil {
		return unavailable()
	}
	if urlChange && len(h.Policy.AllowedHosts) == 0 {
		return unavailable()
	}
	return nil
}
func unavailable() error {
	return management.Fault{Class: management.Unavailable, Message: "Webhook management is unavailable."}
}
func invalid() error {
	return management.Fault{Class: management.Invalid, Message: "The webhook configuration is invalid."}
}
func endpointError(err error) error {
	if err == nil {
		return nil
	}
	var fault management.Fault
	if errors.As(err, &fault) {
		return fault
	}
	if errors.Is(err, pgx.ErrNoRows) || errors.Is(err, sql.ErrNoRows) {
		return management.Fault{Class: management.NotFound, Message: "The requested resource was not found."}
	}
	if errors.Is(err, ErrEndpointLimit) {
		return management.Fault{Class: management.Conflict, Message: "The organization has reached its webhook endpoint limit. Delete an endpoint before adding another."}
	}
	// Storage errors may contain query arguments, including encrypted material and URLs.
	return management.Fault{Class: management.Internal, Message: "The webhook operation could not be completed."}
}
func validEvents(events []string) bool {
	if len(events) == 0 || len(events) > 6 {
		return false
	}
	seen := map[string]bool{}
	for _, event := range events {
		switch event {
		case "user.created", "user.deactivated", "role.assigned", "role.revoked", "login.success", "login.failed":
		default:
			return false
		}
		if seen[event] {
			return false
		}
		seen[event] = true
	}
	return true
}
func (h *Handler) validURL(ctx context.Context, url string) error {
	if len(url) > 2048 || h.Policy.Validate(ctx, url) != nil {
		return invalid()
	}
	return nil
}
func renderEndpoint(e EndpointRecord) (api.WebhookEndpoint, error) {
	id, err := uuid.Parse(e.ID)
	if err != nil {
		return api.WebhookEndpoint{}, endpointError(err)
	}
	org, err := uuid.Parse(e.OrgID)
	if err != nil {
		return api.WebhookEndpoint{}, endpointError(err)
	}
	return api.WebhookEndpoint{Id: id, OrgId: org, Url: e.URL, EventTypes: append([]string{}, e.EventTypes...), Status: api.WebhookEndpointStatus(e.Status), CreatedAt: e.CreatedAt}, nil
}
func (h *Handler) writeAudit(ctx context.Context, tx *postgres.Tx, org, id string, kind audit.EventType) error {
	return management.Audit(ctx, h.Audit, tx, audit.Event{OrgID: org, Type: kind, Payload: map[string]any{"endpoint_id": id}})
}
func (h *Handler) ListWebhookEndpoints(ctx context.Context, r api.ListWebhookEndpointsRequestObject) (api.ListWebhookEndpointsResponseObject, error) {
	org := r.OrgId.String()
	if err := h.check(ctx, org, false, false); err != nil {
		return nil, err
	}
	size := management.DefaultPageSize
	if r.Params.PageSize != nil {
		size = management.PageSize(strconv.Itoa(*r.Params.PageSize))
	}
	token := ""
	if r.Params.PageToken != nil {
		token = *r.Params.PageToken
	}
	cursor, err := management.DecodeCursor(token)
	if err != nil {
		return nil, err
	}
	if token != "" {
		if _, err := uuid.Parse(cursor.ID); err != nil || cursor.Key != "" {
			return nil, management.Fault{Class: management.Invalid, Message: "The page token is not valid."}
		}
	}
	rows, err := h.Store.ListEndpointsPage(ctx, org, cursor, size)
	if err != nil {
		return nil, endpointError(err)
	}
	page, err := management.Paginate(rows, size, func(e EndpointRecord) management.Cursor {
		return management.Cursor{After: e.CreatedAt, ID: e.ID}
	})
	if err != nil {
		return nil, endpointError(err)
	}
	out := api.WebhookEndpointList{Endpoints: make([]api.WebhookEndpoint, 0, len(page.Items))}
	if page.NextPageToken != "" {
		out.PageInfo = &api.PageInfo{NextPageToken: &page.NextPageToken}
	}
	for _, row := range page.Items {
		e, err := renderEndpoint(row)
		if err != nil {
			return nil, err
		}
		out.Endpoints = append(out.Endpoints, e)
	}
	return api.ListWebhookEndpoints200JSONResponse(out), nil
}
func (h *Handler) CreateWebhookEndpoint(ctx context.Context, r api.CreateWebhookEndpointRequestObject) (api.CreateWebhookEndpointResponseObject, error) {
	org := r.OrgId.String()
	if err := h.check(ctx, org, true, true); err != nil {
		return nil, err
	}
	if r.Body == nil || !validEvents(r.Body.EventTypes) {
		return nil, invalid()
	}
	if err := h.validURL(ctx, r.Body.Url); err != nil {
		return nil, err
	}
	var out api.WebhookEndpointCreated
	err := h.Store.WithEndpointTransaction(ctx, org, func(store EndpointStore, tx *postgres.Tx) error {
		row, secret, err := store.CreateEndpoint(ctx, org, r.Body.Url, r.Body.EventTypes)
		if err != nil {
			return err
		}
		if len(secret) < 32 {
			return unavailable()
		}
		e, err := renderEndpoint(row)
		if err != nil {
			return err
		}
		out = api.WebhookEndpointCreated{Id: e.Id, OrgId: e.OrgId, Url: e.Url, EventTypes: e.EventTypes, Status: api.WebhookEndpointCreatedStatus(e.Status), CreatedAt: e.CreatedAt, Secret: base64.StdEncoding.EncodeToString(secret)}
		return h.writeAudit(ctx, tx, org, row.ID, "webhook.endpoint.created")
	})
	if err != nil {
		return nil, endpointError(err)
	}
	return api.CreateWebhookEndpoint201JSONResponse(out), nil
}
func (h *Handler) GetWebhookEndpoint(ctx context.Context, r api.GetWebhookEndpointRequestObject) (api.GetWebhookEndpointResponseObject, error) {
	org := r.OrgId.String()
	if err := h.check(ctx, org, false, false); err != nil {
		return nil, err
	}
	row, err := h.Store.GetEndpoint(ctx, org, r.EndpointId.String())
	if err != nil {
		return nil, endpointError(err)
	}
	e, err := renderEndpoint(row)
	if err != nil {
		return nil, err
	}
	return api.GetWebhookEndpoint200JSONResponse(e), nil
}
func (h *Handler) UpdateWebhookEndpoint(ctx context.Context, r api.UpdateWebhookEndpointRequestObject) (api.UpdateWebhookEndpointResponseObject, error) {
	org := r.OrgId.String()
	if err := h.check(ctx, org, true, r.Body != nil && r.Body.Url != nil); err != nil {
		return nil, err
	}
	if r.Body == nil {
		return nil, invalid()
	}
	if r.Body.Url != nil {
		if err := h.validURL(ctx, *r.Body.Url); err != nil {
			return nil, err
		}
	}
	if r.Body.EventTypes != nil && !validEvents(*r.Body.EventTypes) {
		return nil, invalid()
	}
	if r.Body.Status != nil && *r.Body.Status != "active" && *r.Body.Status != "disabled" {
		return nil, invalid()
	}
	var out api.WebhookEndpoint
	err := h.Store.WithEndpointTransaction(ctx, org, func(store EndpointStore, tx *postgres.Tx) error {
		row, err := store.GetEndpoint(ctx, org, r.EndpointId.String())
		if err != nil {
			return err
		}
		before := row
		if r.Body.Url != nil {
			row.URL = *r.Body.Url
		}
		if r.Body.EventTypes != nil {
			row.EventTypes = *r.Body.EventTypes
		}
		if r.Body.Status != nil {
			row.Status = string(*r.Body.Status)
		}
		out, err = renderEndpoint(row)
		if err != nil {
			return err
		}
		if row.URL == before.URL && row.Status == before.Status && slices.Equal(row.EventTypes, before.EventTypes) {
			management.Unchanged(ctx)
			return nil
		}
		if err := store.UpdateEndpoint(ctx, org, row.ID, row.URL, row.EventTypes, row.Status); err != nil {
			return err
		}
		return h.writeAudit(ctx, tx, org, row.ID, "webhook.endpoint.updated")
	})
	if err != nil {
		return nil, endpointError(err)
	}
	return api.UpdateWebhookEndpoint200JSONResponse(out), nil
}
func (h *Handler) DeleteWebhookEndpoint(ctx context.Context, r api.DeleteWebhookEndpointRequestObject) (api.DeleteWebhookEndpointResponseObject, error) {
	org := r.OrgId.String()
	if err := h.check(ctx, org, true, false); err != nil {
		return nil, err
	}
	err := h.Store.WithEndpointTransaction(ctx, org, func(store EndpointStore, tx *postgres.Tx) error {
		row, err := store.GetEndpoint(ctx, org, r.EndpointId.String())
		if err != nil {
			return err
		}
		if err := store.DeleteEndpoint(ctx, org, row.ID); err != nil {
			return err
		}
		return h.writeAudit(ctx, tx, org, row.ID, "webhook.endpoint.deleted")
	})
	if err != nil {
		return nil, endpointError(err)
	}
	return api.DeleteWebhookEndpoint204Response{}, nil
}
func (h *Handler) ListWebhookDeliveries(ctx context.Context, r api.ListWebhookDeliveriesRequestObject) (api.ListWebhookDeliveriesResponseObject, error) {
	org := r.OrgId.String()
	if err := h.check(ctx, org, false, false); err != nil {
		return nil, err
	}
	limit := 50
	if r.Params.Limit != nil {
		limit = *r.Params.Limit
	}
	if limit < 1 || limit > 100 {
		return nil, invalid()
	}
	if _, err := h.Store.GetEndpoint(ctx, org, r.EndpointId.String()); err != nil {
		return nil, endpointError(err)
	}
	rows, err := h.Store.ListDeliveries(ctx, org, r.EndpointId.String(), limit)
	if err != nil {
		return nil, endpointError(err)
	}
	out := api.WebhookDeliveryList{Deliveries: make([]api.WebhookDelivery, 0, len(rows))}
	for _, row := range rows {
		id, err := uuid.Parse(row.EndpointID)
		if err != nil {
			return nil, endpointError(err)
		}
		out.Deliveries = append(out.Deliveries, api.WebhookDelivery{Id: row.ID, EndpointId: id, EventId: row.EventID, EventCreatedAt: row.EventCreatedAt, Status: api.WebhookDeliveryStatus(row.Status), AttemptCount: row.AttemptCount, NextAttemptAt: row.NextAttemptAt, LastResponseStatus: row.LastResponseStatus, CreatedAt: row.CreatedAt})
	}
	return api.ListWebhookDeliveries200JSONResponse(out), nil
}
func (s *Store) WithEndpointTransaction(ctx context.Context, org string, fn func(EndpointStore, *postgres.Tx) error) error {
	if err := s.ready(); err != nil {
		return err
	}
	return s.db.WithTenant(ctx, org, func(tx *postgres.Tx) error {
		return fn(&Store{db: s.db, box: s.box, tx: tx, EndpointLimit: s.EndpointLimit}, tx)
	})
}
func (s *Store) withTenant(ctx context.Context, org string, fn func(*postgres.Tx) error) error {
	if s.tx != nil {
		if s.tx.OrgID() != org {
			return errStoreUnavailable
		}
		return fn(s.tx)
	}
	return s.db.WithTenant(ctx, org, fn)
}
