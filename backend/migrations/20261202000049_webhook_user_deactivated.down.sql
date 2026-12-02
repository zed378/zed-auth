BEGIN;

UPDATE webhook_endpoints
   SET event_types = array_replace(event_types, 'user.deactivated', 'user.deleted')
 WHERE 'user.deactivated' = ANY(event_types);

ALTER TABLE webhook_endpoints DROP CONSTRAINT webhook_endpoints_event_types_valid;
ALTER TABLE webhook_endpoints ADD CONSTRAINT webhook_endpoints_event_types_valid CHECK (
    cardinality(event_types) > 0
    AND array_position(event_types, NULL) IS NULL
    AND event_types <@ ARRAY[
        'user.created', 'user.deleted', 'role.assigned', 'role.revoked',
        'login.success', 'login.failed'
    ]::text[]
);

COMMIT;
