-- name: share_record.create
INSERT INTO share_records (share_user_id, product_id, share_token, channel, expires_at, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?);

-- name: share_record.get_by_token
SELECT id, share_user_id, product_id, share_token, channel, expires_at, created_at, updated_at, deleted_at FROM share_records WHERE share_token = ? LIMIT 1;

-- name: commission_config.list_active
SELECT id, level, ratio, currency_type, status, created_at, updated_at, deleted_at FROM commission_configs WHERE status = "active" ORDER BY level ASC;

-- name: commission_log.create
INSERT IGNORE INTO commission_logs (order_id, beneficiary_user_id, level, amount, currency, status, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?);
