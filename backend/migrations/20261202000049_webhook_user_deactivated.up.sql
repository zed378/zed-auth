-- P4-12, ADR-031: the event is a deactivation, not a deletion. Expand only: the
-- old name stays accepted so the previous application version can still run.
BEGIN;

ALTER TABLE webhook_endpoints DROP CONSTRAINT webhook_endpoints_event_types_valid;
ALTER TABLE webhook_endpoints ADD CONSTRAINT webhook_endpoints_event_types_valid CHECK (
    cardinality(event_types) > 0
    AND array_position(event_types, NULL) IS NULL
    AND event_types <@ ARRAY[
        'user.created', 'user.deactivated', 'user.deleted', 'role.assigned',
        'role.revoked', 'login.success', 'login.failed'
    ]::text[]
);

UPDATE webhook_endpoints
   SET event_types = array_replace(event_types, 'user.deleted', 'user.deactivated')
 WHERE 'user.deleted' = ANY(event_types);

COMMIT;
