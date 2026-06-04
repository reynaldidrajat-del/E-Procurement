-- Rollback Migration 015: Audit Logs, Notifications, Notification Preferences

DROP TABLE IF EXISTS notification_preferences;
DROP TABLE IF EXISTS notifications;
DROP TABLE IF EXISTS audit_logs;
