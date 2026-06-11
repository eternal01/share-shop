-- name: product.create
INSERT INTO products (merchant_id, name, category, sku, price, stock, status, image, description, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: product.update
UPDATE products SET merchant_id = ?, name = ?, category = ?, sku = ?, price = ?, stock = ?, status = ?, image = ?, description = ?, updated_at = ? WHERE id = ?;

-- name: product.get_by_id
SELECT id, merchant_id, name, category, sku, price, stock, status, image, description, created_at, updated_at, deleted_at FROM products WHERE id = ? LIMIT 1;

-- name: product.list
-- 阶段 4-4：keyword 模糊 name/sku/category + status 必传（active / all）；按 created_at DESC。
-- status='all' 时退化为不过滤 status；keyword='' 时退化为无 WHERE。
SELECT id, merchant_id, name, category, sku, price, stock, status, image, description, created_at, updated_at, deleted_at
FROM products
WHERE (? = 'all' OR status = ?)
  AND (? = '' OR name LIKE CONCAT('%', ?, '%') OR sku LIKE CONCAT('%', ?, '%') OR category LIKE CONCAT('%', ?, '%'))
ORDER BY created_at DESC, id DESC
LIMIT ? OFFSET ?;

-- name: product.count
-- 阶段 4-4：与 product.list 同口径的 COUNT，用于分页 total。
SELECT COUNT(*) FROM products
WHERE (? = 'all' OR status = ?)
  AND (? = '' OR name LIKE CONCAT('%', ?, '%') OR sku LIKE CONCAT('%', ?, '%') OR category LIKE CONCAT('%', ?, '%'));

-- name: merchant.get_by_id
SELECT id, name, type, status, created_at, updated_at, deleted_at FROM merchants WHERE id = ? LIMIT 1;

-- 阶段 3 批次 4：库存预占 / 释放
-- name: product.reserve_stock
UPDATE products SET stock = stock - ?, updated_at = UNIX_TIMESTAMP() WHERE id = ? AND stock >= ?;

-- name: product.release_stock
UPDATE products SET stock = stock + ?, updated_at = UNIX_TIMESTAMP() WHERE id = ?;

-- name: product.get_stock_for_update
SELECT stock FROM products WHERE id = ? AND deleted_at = 0 FOR UPDATE;
