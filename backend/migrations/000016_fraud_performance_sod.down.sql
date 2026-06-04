-- Rollback Migration 016: Fraud Flags, Performance Reviews, SOD Actions

DROP TABLE IF EXISTS sod_actions;
DROP TABLE IF EXISTS performance_reviews;
DROP TABLE IF EXISTS fraud_flags;
