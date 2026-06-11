-- name: user.find_by_openid
SELECT id, openid, mobile, nickname, parent_id, level, referral_code, status, created_at, updated_at, deleted_at
FROM auth_users
WHERE openid = ?
LIMIT 1;

-- name: user.find_by_id
SELECT id, openid, mobile, nickname, parent_id, level, referral_code, status, created_at, updated_at, deleted_at
FROM auth_users
WHERE id = ?
LIMIT 1;

-- name: user.insert
INSERT INTO auth_users (openid, mobile, nickname, parent_id, level, referral_code, status, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: auth_token.insert
INSERT INTO auth_tokens (token, user_id, expires_at, created_at, updated_at)
VALUES (?, ?, ?, NOW(), NOW());

-- name: auth_token.validate
SELECT COUNT(1) FROM auth_tokens WHERE token = ? AND expires_at > NOW();
