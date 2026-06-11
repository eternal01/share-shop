-- name: user.create
INSERT INTO users (openid, mobile, nickname, parent_id, level, referral_code, status, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: user.update
UPDATE users SET mobile = ?, nickname = ?, parent_id = ?, level = ?, referral_code = ?, status = ?, updated_at = ? WHERE id = ?;

-- name: user.delete
DELETE FROM users WHERE id = ?;

-- name: user.get_by_id
SELECT id, openid, mobile, nickname, parent_id, level, referral_code, status, created_at, updated_at, deleted_at FROM users WHERE id = ? LIMIT 1;

-- name: user.list
-- 阶段 4-4：keyword 可空（空时退化为无 WHERE）+ ORDER BY created_at DESC。
-- %keyword% 用 ? 注入存在 SQL 注入风险；调用方需先做 escape 或上层用 LIKE 绑定。
-- 这里用 CONCAT('%', ?, '%') 包住，调用方只传原始字符串，由 gorm bind 参数化。
SELECT id, openid, mobile, nickname, parent_id, level, referral_code, status, created_at, updated_at, deleted_at
FROM users
WHERE (? = '' OR nickname LIKE CONCAT('%', ?, '%') OR mobile LIKE CONCAT('%', ?, '%'))
ORDER BY created_at DESC, id DESC
LIMIT ? OFFSET ?;

-- name: user.count
-- 阶段 4-4：与 user.list 同口径的总数查询，用于分页 total。
SELECT COUNT(*) FROM users WHERE (? = '' OR nickname LIKE CONCAT('%', ?, '%') OR mobile LIKE CONCAT('%', ?, '%'));

-- name: distribution.get_by_user_id
SELECT id, user_id, referrer_id, level, path, created_at, updated_at, deleted_at FROM user_distributions WHERE user_id = ? ORDER BY level ASC;

-- name: wallet.get_by_user_id
SELECT id, user_id, points, balance, currency, created_at, updated_at, deleted_at FROM user_wallets WHERE user_id = ? LIMIT 1;

-- 阶段 3 批次 3 补充
-- name: user.find_by_referral_code
SELECT id, openid, mobile, nickname, parent_id, level, referral_code, status, created_at, updated_at, deleted_at FROM users WHERE referral_code = ? LIMIT 1;

-- name: distribution.get_path_by_user_id
SELECT path FROM user_distributions WHERE user_id = ? AND deleted_at = 0 LIMIT 1;

-- name: distribution.create
INSERT INTO user_distributions (user_id, referrer_id, level, path, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?);

-- name: distribution.list_ancestors_by_ids
SELECT id, user_id, referrer_id, level, path, created_at, updated_at, deleted_at FROM user_distributions WHERE user_id IN (?, ?, ?) AND deleted_at = 0;

-- name: wallet.ensure_exists
INSERT INTO user_wallets (user_id, points, balance, currency, created_at, updated_at) VALUES (?, 0, 0, 'CNY', UNIX_TIMESTAMP(), UNIX_TIMESTAMP());

-- name: wallet.inc_balance
UPDATE user_wallets SET balance = balance + ?, updated_at = UNIX_TIMESTAMP() WHERE user_id = ?;

-- name: wallet.inc_balance_safe
UPDATE user_wallets SET balance = balance + ?, updated_at = UNIX_TIMESTAMP() WHERE user_id = ? AND balance + ? >= 0;

-- name: wallet_transaction.create
INSERT INTO wallet_transactions (user_id, amount, type, biz_type, biz_id, currency, remark, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?);
