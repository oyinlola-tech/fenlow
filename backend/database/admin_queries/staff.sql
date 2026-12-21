-- name: GetStaffForUpdate :one
SELECT a.* FROM staff_accounts a
JOIN users u ON u.id = a.user_id
WHERE u.email = $1 AND a.revoked_at IS NULL AND u.verified_at IS NOT NULL
FOR UPDATE OF a;

-- name: GetStaffByIDForUpdate :one
SELECT * FROM staff_accounts WHERE user_id = $1 AND revoked_at IS NULL FOR UPDATE;

-- name: GetStaffSession :one
SELECT a.* FROM staff_accounts a JOIN staff_sessions s ON s.user_id = a.user_id
WHERE s.token_hash = $1 AND s.revoked_at IS NULL AND s.expires_at > now()
AND a.revoked_at IS NULL;

-- name: SetStaffCounter :exec
UPDATE staff_accounts SET last_counter = $2 WHERE user_id = $1;

-- name: CreateStaffSession :exec
INSERT INTO staff_sessions(token_hash, user_id, expires_at) VALUES ($1, $2, $3);

-- name: RevokeStaffSession :exec
UPDATE staff_sessions SET revoked_at = now() WHERE token_hash = $1 AND revoked_at IS NULL;

-- name: ListAssignedStaffPermissions :many
SELECT permission FROM staff_account_permissions WHERE user_id = $1 ORDER BY permission;

-- name: ListStaffPermissions :many
SELECT name FROM staff_permissions ORDER BY name;

-- name: CreateStaffInvite :exec
INSERT INTO staff_invites(token_hash, email, role, permissions, secret_ciphertext, invited_by, expires_at)
VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: GetStaffInviteForUpdate :one
SELECT * FROM staff_invites WHERE token_hash = $1 AND consumed_at IS NULL AND expires_at > now()
FOR UPDATE;

-- name: ConsumeStaffInvite :exec
UPDATE staff_invites SET consumed_at = now() WHERE token_hash = $1;

-- name: CreateStaffAccount :exec
INSERT INTO staff_accounts(user_id, role, secret_ciphertext, last_counter) VALUES ($1, $2, $3, $4);

-- name: AssignStaffPermission :exec
INSERT INTO staff_account_permissions(user_id, permission) VALUES ($1, $2);

-- name: RevokeStaffAccount :exec
UPDATE staff_accounts SET revoked_at = now() WHERE user_id = $1 AND revoked_at IS NULL;

-- name: RevokeStaffSessions :exec
UPDATE staff_sessions SET revoked_at = now() WHERE user_id = $1 AND revoked_at IS NULL;

-- name: AddStaffAudit :exec
INSERT INTO staff_audit_events(actor_id, action, target, reason) VALUES ($1, $2, $3, $4);

-- name: ListStaffAccounts :many
SELECT a.user_id, u.email, a.role, a.revoked_at FROM staff_accounts a
JOIN users u ON u.id = a.user_id ORDER BY u.email;

-- name: GetPlatformCounts :one
SELECT (SELECT count(*) FROM users)::bigint AS registered_users,
       (SELECT count(*) FROM workspaces)::bigint AS workspaces;

-- name: SearchCustomerUsers :many
SELECT id, email, display_name FROM users
WHERE email ILIKE '%' || $1::text || '%' OR display_name ILIKE '%' || $1::text || '%'
OR id::text = $1::text ORDER BY email LIMIT 50;

-- name: SearchCustomerWorkspaces :many
SELECT id, name FROM workspaces
WHERE name ILIKE '%' || $1::text || '%' OR id::text = $1::text ORDER BY name LIMIT 50;

-- name: CountActiveSuperAdmins :one
SELECT count(*) FROM staff_accounts WHERE role = 'super_admin' AND revoked_at IS NULL;

-- name: GetStaffAudit :many
SELECT id, actor_id, action, target, reason, created_at FROM staff_audit_events
ORDER BY created_at DESC LIMIT 100;

-- name: LockStaffAdministration :exec
SELECT pg_advisory_xact_lock(718251904);

-- name: RevokeAllStaffSessions :exec
UPDATE staff_sessions SET revoked_at = now() WHERE user_id = $1 AND revoked_at IS NULL;

-- name: GetAnyStaffAccount :one
SELECT * FROM staff_accounts WHERE user_id = $1;

-- name: DeleteStaffPermissions :exec
DELETE FROM staff_account_permissions WHERE user_id = $1;

-- name: CreateSupportSession :one
INSERT INTO staff_support_sessions(operator_id, workspace_id, reason, expires_at)
VALUES ($1, $2, $3, $4) RETURNING *;

-- name: GetSupportSessionForUpdate :one
SELECT * FROM staff_support_sessions
WHERE id = $1 AND operator_id = $2 AND revoked_at IS NULL AND expires_at > now()
FOR UPDATE;

-- name: RevokeSupportSession :exec
UPDATE staff_support_sessions SET revoked_at = now() WHERE id = $1 AND operator_id = $2;

-- name: GetSupportWorkspace :one
SELECT w.id, w.name, w.trial_ends_at,
       (SELECT count(*) FROM workspace_members m WHERE m.workspace_id = w.id)::bigint AS members
FROM workspaces w WHERE w.id = $1;

-- name: GetWorkerCounts :one
SELECT count(*) FILTER (WHERE state = 'available')::bigint AS available,
       count(*) FILTER (WHERE state = 'running')::bigint AS running,
       count(*) FILTER (WHERE state = 'retryable')::bigint AS retryable,
       count(*) FILTER (WHERE state = 'discarded')::bigint AS discarded
FROM river_job;

-- name: RevokeOperatorSupportSessions :exec
UPDATE staff_support_sessions SET revoked_at = now() WHERE operator_id = $1 AND revoked_at IS NULL;

-- name: CreateSupportNote :exec
INSERT INTO staff_support_notes(workspace_id, operator_id, body) VALUES ($1, $2, $3);

-- name: ListSupportNotes :many
SELECT id, operator_id, body, created_at FROM staff_support_notes
WHERE workspace_id = $1 ORDER BY created_at DESC LIMIT 100;
