-- Additive upgrade for databases created before persistent order idempotency and
-- stock reservation support. Safe to rerun: every DDL statement is guarded by
-- information_schema checks. Run only after reviewing a production backup/plan.

SET @schema_name = DATABASE();

SET @ddl = IF(
  (SELECT COUNT(*) FROM information_schema.columns
   WHERE table_schema = @schema_name AND table_name = 'orders' AND column_name = 'idempotency_key') = 0,
  'ALTER TABLE orders ADD COLUMN idempotency_key VARCHAR(128) NULL',
  'SELECT 1'
);
PREPARE migration_stmt FROM @ddl;
EXECUTE migration_stmt;
DEALLOCATE PREPARE migration_stmt;

SET @ddl = IF(
  (SELECT COUNT(*) FROM information_schema.columns
   WHERE table_schema = @schema_name AND table_name = 'orders' AND column_name = 'request_hash') = 0,
  'ALTER TABLE orders ADD COLUMN request_hash VARCHAR(64) NOT NULL DEFAULT ''''',
  'SELECT 1'
);
PREPARE migration_stmt FROM @ddl;
EXECUTE migration_stmt;
DEALLOCATE PREPARE migration_stmt;

SET @ddl = IF(
  (SELECT COUNT(*) FROM information_schema.columns
   WHERE table_schema = @schema_name AND table_name = 'orders' AND column_name = 'reservation_id') = 0,
  'ALTER TABLE orders ADD COLUMN reservation_id VARCHAR(128) NOT NULL DEFAULT ''''',
  'SELECT 1'
);
PREPARE migration_stmt FROM @ddl;
EXECUTE migration_stmt;
DEALLOCATE PREPARE migration_stmt;

SET @ddl = IF(
  (SELECT COUNT(*) FROM information_schema.statistics
   WHERE table_schema = @schema_name AND table_name = 'orders' AND index_name = 'uk_order_idempotency') = 0,
  'ALTER TABLE orders ADD UNIQUE KEY uk_order_idempotency (user_id, idempotency_key)',
  'SELECT 1'
);
PREPARE migration_stmt FROM @ddl;
EXECUTE migration_stmt;
DEALLOCATE PREPARE migration_stmt;

SET @ddl = IF(
  (SELECT COUNT(*) FROM information_schema.columns
   WHERE table_schema = @schema_name AND table_name = 'order_items' AND column_name = 'stock_reservation_id') = 0,
  'ALTER TABLE order_items ADD COLUMN stock_reservation_id VARCHAR(128) NOT NULL DEFAULT ''''',
  'SELECT 1'
);
PREPARE migration_stmt FROM @ddl;
EXECUTE migration_stmt;
DEALLOCATE PREPARE migration_stmt;

SET @ddl = IF(
  (SELECT COUNT(*) FROM information_schema.statistics
   WHERE table_schema = @schema_name AND table_name = 'event_outbox' AND index_name = 'idx_outbox_lease') = 0,
  'ALTER TABLE event_outbox ADD KEY idx_outbox_lease (status, updated_at, id)',
  'SELECT 1'
);
PREPARE migration_stmt FROM @ddl;
EXECUTE migration_stmt;
DEALLOCATE PREPARE migration_stmt;

CREATE TABLE IF NOT EXISTS stock_reservations (
  reservation_id VARCHAR(128) NOT NULL,
  product_id BIGINT NOT NULL,
  quantity INT NOT NULL,
  status VARCHAR(16) NOT NULL DEFAULT 'reserved',
  created_at BIGINT NOT NULL,
  updated_at BIGINT NOT NULL,
  PRIMARY KEY (reservation_id),
  KEY idx_stock_reservations_product (product_id, status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
