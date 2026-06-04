-- Rollback Migration 001: Users, Roles, Permissions, User_Roles, Role_Permissions, Login_History

DROP TABLE IF EXISTS login_history;
DROP TABLE IF EXISTS role_permissions;
DROP TABLE IF EXISTS user_roles;
DROP TABLE IF EXISTS users;
DROP TABLE IF EXISTS permissions;
DROP TABLE IF EXISTS roles;
