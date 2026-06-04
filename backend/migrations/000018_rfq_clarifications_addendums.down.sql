-- Down migration 018: Drop RFQ support tables
DROP TABLE IF EXISTS rfq_fewer_vendors_overrides;
DROP TABLE IF EXISTS rfq_route_overrides;
DROP TABLE IF EXISTS rfq_addendums;
DROP TABLE IF EXISTS rfq_clarifications;
