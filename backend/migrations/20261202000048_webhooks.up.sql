-- P4-12 webhook storage. New tables only; the existing schema is unchanged.
--
-- The event FK intentionally targets the full partitioned primary key. Event
-- retention must remove/expire dependent delivery rows before dropping or
-- detaching an events partition; weakening the FK would permit dangling work.
BEGIN;

CREATE TABLE webhook_endpoints (
    id               uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id           uuid NOT NULL REFERENCES organizations(id),
    url              text NOT NULL CHECK (length(btrim(url)) > 0),
    event_types      text[] NOT NULL,
    secret_encrypted bytea NOT NULL CHECK (octet_length(secret_encrypted) > 0),
    status           text NOT NULL DEFAULT 'active',
    created_at       timestamptz NOT NULL DEFAULT now(),

    CONSTRAINT webhook_endpoints_event_types_valid CHECK (
        cardinality(event_types) > 0
        AND array_position(event_types, NULL) IS NULL
        AND event_types <@ ARRAY[
            'user.created', 'user.deleted', 'role.assigned', 'role.revoked',
            'login.success', 'login.failed'
        ]::text[]
    ),
    CONSTRAINT webhook_endpoints_status_valid
        CHECK (status IN ('active', 'disabled')),
    -- Required as the referenced key for the delivery tenant-pair FK below.
    CONSTRAINT webhook_endpoints_id_org_key UNIQUE (id, org_id)
);

CREATE TABLE webhook_deliveries (
    id                   bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    org_id               uuid NOT NULL REFERENCES organizations(id),
    endpoint_id          uuid NOT NULL,
    event_id             bigint NOT NULL,
    event_created_at     timestamptz NOT NULL,
    attempt_count        integer NOT NULL DEFAULT 0,
    next_attempt_at      timestamptz NOT NULL DEFAULT now(),
    status               text NOT NULL DEFAULT 'pending',
    last_response_status integer,
    created_at           timestamptz NOT NULL DEFAULT now(),

    CONSTRAINT webhook_deliveries_endpoint_org_fk
        FOREIGN KEY (endpoint_id, org_id)
        REFERENCES webhook_endpoints (id, org_id),
    CONSTRAINT webhook_deliveries_event_fk
        FOREIGN KEY (event_id, event_created_at)
        REFERENCES events (id, created_at),
    CONSTRAINT webhook_deliveries_attempt_count_bounded
        CHECK (attempt_count BETWEEN 0 AND 10),
    CONSTRAINT webhook_deliveries_status_valid
        CHECK (status IN ('pending', 'delivered', 'failed')),
    CONSTRAINT webhook_deliveries_response_status_valid
        CHECK (last_response_status IS NULL OR last_response_status BETWEEN 100 AND 599),
    CONSTRAINT webhook_deliveries_endpoint_event_key
        UNIQUE (endpoint_id, event_id, event_created_at)
);

-- The event FK proves only that the event exists, and referential checks ignore
-- row-level security, so on its own it lets one organization queue another's
-- event for delivery to its own endpoint. The events key has no org_id to widen
-- the FK with, hence a trigger. The explicit org_id comparison keeps the rule in
-- force for roles that bypass row-level security. AFTER, so that a row for another
-- organization is still refused by the RLS policy first.
CREATE FUNCTION webhook_delivery_event_same_org()
RETURNS trigger AS $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM events
        WHERE id = NEW.event_id
          AND created_at = NEW.event_created_at
          AND org_id = NEW.org_id
    ) THEN
        RAISE EXCEPTION 'webhook delivery event does not belong to the delivery organization'
            USING ERRCODE = 'foreign_key_violation';
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER webhook_deliveries_event_same_org
    AFTER INSERT OR UPDATE OF org_id, event_id, event_created_at ON webhook_deliveries
    FOR EACH ROW EXECUTE FUNCTION webhook_delivery_event_same_org();

CREATE INDEX webhook_deliveries_due_idx
    ON webhook_deliveries (org_id, next_attempt_at, id)
    WHERE status = 'pending';

-- Retention can find dependent rows before it drops or detaches an events partition.
CREATE INDEX webhook_deliveries_event_idx
    ON webhook_deliveries (event_id, event_created_at);

ALTER TABLE webhook_endpoints ENABLE ROW LEVEL SECURITY;
CREATE POLICY webhook_endpoints_tenant_isolation ON webhook_endpoints
    USING (org_id = current_org_id())
    WITH CHECK (org_id = current_org_id());

ALTER TABLE webhook_deliveries ENABLE ROW LEVEL SECURITY;
CREATE POLICY webhook_deliveries_tenant_isolation ON webhook_deliveries
    USING (org_id = current_org_id())
    WITH CHECK (org_id = current_org_id());

-- Endpoint SELECT reads tenant configuration, INSERT registers it, UPDATE
-- changes subscriptions/secrets/status, and DELETE removes an endpoint when no
-- retained deliveries reference it. Delivery SELECT serves the tenant log,
-- INSERT queues fan-out, UPDATE advances worker retry state, and DELETE expires
-- short-lived delivery records. RLS limits each operation to the current org.
GRANT SELECT, INSERT, UPDATE, DELETE ON webhook_endpoints TO auth_app;
GRANT SELECT, INSERT, UPDATE, DELETE ON webhook_deliveries TO auth_app;
-- Inserts need to advance the generated identity; reading or resetting the
-- sequence is not needed by the application role.
REVOKE ALL ON SEQUENCE webhook_deliveries_id_seq FROM auth_app;
GRANT USAGE ON SEQUENCE webhook_deliveries_id_seq TO auth_app;

COMMENT ON COLUMN webhook_endpoints.secret_encrypted IS
    'AEAD-encrypted signing secret; ciphertext is required because delivery needs the original key material.';
COMMENT ON COLUMN webhook_deliveries.last_response_status IS
    'HTTP status only. Response bodies are never persisted.';
COMMENT ON CONSTRAINT webhook_deliveries_endpoint_org_fk ON webhook_deliveries IS
    'Prevents a delivery from naming an endpoint owned by a different organization.';

COMMIT;
