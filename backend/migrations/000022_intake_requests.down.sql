-- Down migration 022: Guided Intake Requests

DROP TABLE IF EXISTS intake_requests;
DROP TABLE IF EXISTS intake_routing_rules;
DROP SEQUENCE IF EXISTS intake_request_number_seq;
