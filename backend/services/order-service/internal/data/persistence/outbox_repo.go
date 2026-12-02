package persistence

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"gorm.io/gorm"

	"share-shop/pkg/db"
	"share-shop/services/order-service/internal/biz/entity"
)

// OutboxRepo 提供待发布事件轮询和状态更新。
type OutboxRepo struct {
	db *gorm.DB
}

func NewOutboxRepo(p *db.ServicePersistence) *OutboxRepo {
	return &OutboxRepo{db: p.DB}
}

type outboxPO struct {
	ID          int64  `gorm:"column:id"`
	AggregateID int64  `gorm:"column:aggregate_id"`
	EventID     string `gorm:"column:event_id"`
	Topic       string `gorm:"column:topic"`
	MessageKey  []byte `gorm:"column:message_key"`
	Payload     []byte `gorm:"column:payload"`
	Headers     []byte `gorm:"column:headers"`
	Attempts    int    `gorm:"column:attempts"`
	CreatedAt   int64  `gorm:"column:created_at"`
}

func (r *OutboxRepo) ClaimPending(ctx context.Context, limit int, claimToken string, lease time.Duration) ([]*entity.OutboxEvent, error) {
	if limit <= 0 {
		limit = 100
	}
	if claimToken == "" {
		return nil, errors.New("outbox claim token is required")
	}
	leaseSeconds := int64(lease.Seconds())
	if leaseSeconds < 1 {
		leaseSeconds = 120
	}
	var out []*entity.OutboxEvent
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		const query = `SELECT id, aggregate_id, event_id, topic, message_key, payload, headers, attempts, created_at
			FROM event_outbox
			WHERE (status = 'pending' AND next_attempt_at <= UNIX_TIMESTAMP())
			   OR (status = 'processing' AND updated_at <= UNIX_TIMESTAMP() - ?)
			ORDER BY id ASC LIMIT ? FOR UPDATE SKIP LOCKED`
		var rows []outboxPO
		if err := tx.Raw(query, leaseSeconds, limit).Scan(&rows).Error; err != nil {
			return err
		}
		out = make([]*entity.OutboxEvent, 0, len(rows))
		for _, row := range rows {
			result := tx.Exec(
				"UPDATE event_outbox SET status = 'processing', last_error = ?, updated_at = UNIX_TIMESTAMP() WHERE id = ?",
				claimToken, row.ID,
			)
			if result.Error != nil {
				return result.Error
			}
			headers := make(map[string]string)
			_ = json.Unmarshal(row.Headers, &headers)
			out = append(out, &entity.OutboxEvent{
				ID: row.ID, AggregateID: row.AggregateID, EventID: row.EventID,
				Topic: row.Topic, Key: row.MessageKey, Payload: row.Payload,
				Headers: headers, Attempts: row.Attempts, ClaimToken: claimToken, CreatedAt: row.CreatedAt,
			})
		}
		return nil
	})
	return out, err
}

func (r *OutboxRepo) MarkPublished(ctx context.Context, id, orderID int64, claimToken string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Exec(
			"UPDATE event_outbox SET status = 'published', last_error = '', published_at = UNIX_TIMESTAMP(), updated_at = UNIX_TIMESTAMP() WHERE id = ? AND status = 'processing' AND last_error = ?",
			id, claimToken,
		)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return errors.New("outbox claim lost before marking event published")
		}
		return tx.Exec(
			"UPDATE orders SET event_published = 1, updated_at = UNIX_TIMESTAMP() WHERE id = ?",
			orderID,
		).Error
	})
}

func (r *OutboxRepo) MarkFailed(ctx context.Context, id int64, claimToken, cause string, maxAttempts int) error {
	if maxAttempts <= 0 {
		maxAttempts = 8
	}
	result := r.db.WithContext(ctx).Exec(
		`UPDATE event_outbox
		 SET status = IF(attempts + 1 >= ?, 'dead', 'pending'),
		     next_attempt_at = IF(attempts + 1 >= ?, next_attempt_at, UNIX_TIMESTAMP() + LEAST(300, POW(2, LEAST(attempts, 8)))),
		     attempts = attempts + 1,
		     last_error = ?,
		     updated_at = UNIX_TIMESTAMP()
		 WHERE id = ? AND status = 'processing' AND last_error = ?`,
		maxAttempts, maxAttempts, cause, id, claimToken,
	)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected != 1 {
		return errors.New("outbox claim lost before recording publish failure")
	}
	return nil
}

func (r *OutboxRepo) DeletePublishedBefore(ctx context.Context, before time.Time) error {
	return r.db.WithContext(ctx).Exec(
		"DELETE FROM event_outbox WHERE status = 'published' AND published_at < ?",
		before.Unix(),
	).Error
}
