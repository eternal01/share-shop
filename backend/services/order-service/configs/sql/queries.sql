-- name: order.create
INSERT INTO orders (user_id, status, total_amount, pay_amount, share_token, payment_method, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?);

-- name: order.get_by_id
SELECT id, user_id, status, total_amount, pay_amount, share_token, payment_method, created_at, updated_at, deleted_at FROM orders WHERE id = ? LIMIT 1;

-- name: order.update_status
UPDATE orders SET status = ?, updated_at = ? WHERE id = ?;

-- name: order_item.create
INSERT INTO order_items (order_id, product_id, quantity, unit_price, stock_reservation_id, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?);

-- 阶段 3 批次 4：order / order_item 命名 SQL
-- name: order.create
INSERT INTO orders (user_id, status, total_amount, pay_amount, share_token, payment_method, event_published, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: order.get_by_id
SELECT id, user_id, status, total_amount, pay_amount, share_token, payment_method, event_published, created_at, updated_at, deleted_at FROM orders WHERE id = ? AND deleted_at = 0 LIMIT 1;

-- name: order.update_status
UPDATE orders SET status = ?, updated_at = ? WHERE id = ?;

-- name: order.list_by_user_id
SELECT id, user_id, status, total_amount, pay_amount, share_token, payment_method, event_published, created_at, updated_at, deleted_at FROM orders WHERE user_id = ? AND deleted_at = 0 ORDER BY id DESC LIMIT ? OFFSET ?;

-- name: order_item.create
INSERT INTO order_items (order_id, product_id, quantity, unit_price, stock_reservation_id, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?);

-- name: order_item.list_by_order_id
SELECT id, order_id, product_id, quantity, unit_price, stock_reservation_id, created_at, updated_at, deleted_at FROM order_items WHERE order_id = ? AND deleted_at = 0 ORDER BY id ASC;
