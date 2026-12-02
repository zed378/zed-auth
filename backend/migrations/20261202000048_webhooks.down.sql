BEGIN;
DROP TABLE webhook_deliveries;
DROP TABLE webhook_endpoints;
DROP FUNCTION webhook_delivery_event_same_org();
COMMIT;
