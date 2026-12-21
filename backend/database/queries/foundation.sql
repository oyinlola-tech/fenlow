-- name: CreateUser :one
INSERT INTO users(email, password_hash, display_name) VALUES ($1,$2,$3)
RETURNING *;

-- name: GetUserByEmail :one
SELECT * FROM users WHERE email = $1;

-- name: GetUserByID :one
SELECT * FROM users WHERE id = $1;

-- name: CreateVerificationToken :exec
INSERT INTO verification_tokens(token_hash,user_id,expires_at) VALUES ($1,$2,$3);

-- name: ConsumeVerificationToken :one
DELETE FROM verification_tokens WHERE token_hash = $1 AND expires_at > now() RETURNING user_id;

-- name: VerifyUser :exec
UPDATE users SET verified_at = COALESCE(verified_at, now()) WHERE id = $1;

-- name: CreateSession :exec
INSERT INTO sessions(token_hash,user_id,expires_at) VALUES ($1,$2,$3);

-- name: GetSessionUser :one
SELECT users.* FROM sessions JOIN users ON users.id = sessions.user_id
WHERE sessions.token_hash = $1 AND sessions.expires_at > now() AND users.verified_at IS NOT NULL;

-- name: DeleteSession :exec
DELETE FROM sessions WHERE token_hash = $1;

-- name: CreateWorkspace :one
INSERT INTO workspaces(name,owner_id,trial_ends_at) VALUES ($1,$2,$3) RETURNING *;

-- name: AddMember :exec
INSERT INTO workspace_members(workspace_id,user_id,role) VALUES ($1,$2,$3);

-- name: GetMembership :one
SELECT * FROM workspace_members WHERE workspace_id = $1 AND user_id = $2;

-- name: ListUserWorkspaces :many
SELECT w.*, m.role FROM workspaces w JOIN workspace_members m ON m.workspace_id = w.id
WHERE m.user_id = $1 ORDER BY w.created_at DESC;

-- name: LockWorkspace :one
SELECT * FROM workspaces WHERE id = $1 FOR UPDATE;

-- name: CountMembers :one
SELECT count(*) FROM workspace_members WHERE workspace_id = $1;

-- name: CreateInvitation :one
INSERT INTO workspace_invitations(workspace_id,email,role,token_hash,expires_at)
VALUES ($1,$2,$3,$4,$5) RETURNING id;

-- name: GetInvitationForUpdate :one
SELECT * FROM workspace_invitations WHERE token_hash = $1 AND accepted_at IS NULL AND expires_at > now() FOR UPDATE;

-- name: AcceptInvitation :exec
UPDATE workspace_invitations SET accepted_at = now() WHERE id = $1;

-- name: AddAuditLog :exec
INSERT INTO audit_logs(workspace_id,actor_id,action) VALUES ($1,$2,$3);

-- name: ListMembers :many
SELECT m.user_id, u.display_name, u.email, m.role, m.created_at
FROM workspace_members m JOIN users u ON u.id = m.user_id
WHERE m.workspace_id = $1 ORDER BY m.created_at;

-- name: UpdateMemberRole :exec
UPDATE workspace_members SET role = $3
WHERE workspace_id = $1 AND user_id = $2 AND role <> 'owner';

-- name: RemoveMember :exec
DELETE FROM workspace_members WHERE workspace_id = $1 AND user_id = $2 AND role <> 'owner';
