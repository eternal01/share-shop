-- name: recommendation.list_hot
SELECT id, product_id, score, reason, type, created_at, updated_at, deleted_at FROM recommendations WHERE deleted_at = 0 ORDER BY score DESC LIMIT ?;

-- name: recommendation.upsert
INSERT INTO recommendations (product_id, score, reason, type, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?) ON DUPLICATE KEY UPDATE score = score + VALUES(score), updated_at = VALUES(updated_at);

-- name: recommendation.get_by_product
SELECT id, product_id, score, reason, type, created_at, updated_at, deleted_at FROM recommendations WHERE product_id = ? AND deleted_at = 0 LIMIT 1;
