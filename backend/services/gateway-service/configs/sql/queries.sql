-- name: health.check
SELECT 1;

-- name: route.list
-- 阶段 4-4：keyword 模糊 path/target_service + 按 created_at DESC；保留只查 active。
SELECT id, path, target_service, method, status, created_at, updated_at, deleted_at FROM gateway_routes
WHERE status = 'active'
  AND (? = '' OR path LIKE CONCAT('%', ?, '%') OR target_service LIKE CONCAT('%', ?, '%'))
ORDER BY created_at DESC, id DESC;

-- name: route.count
-- 阶段 4-4：与 route.list 同口径的 COUNT。
SELECT COUNT(*) FROM gateway_routes
WHERE status = 'active'
  AND (? = '' OR path LIKE CONCAT('%', ?, '%') OR target_service LIKE CONCAT('%', ?, '%'));
