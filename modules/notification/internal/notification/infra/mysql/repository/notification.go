package repository

import (
	"context"
	"notification/internal/notification/app/model"
	"time"
	"uuid"

	"github.com/distributed-programming-2026/go-sdk/pkg/mysql"
	"github.com/distributed-programming-2026/lib/common/sqlutil"
)

func NewNotificationRepository(ctx context.Context, client mysql.ClientContext) model.Repository {
	return &notificationRepository{
		ctx:    ctx,
		client: client,
	}
}

type notificationRepository struct {
	ctx    context.Context
	client mysql.ClientContext
}

func (r *notificationRepository) NextID() (uuid.UUID, error) {
	return uuid.NewV7(), nil
}

func (r *notificationRepository) Store(n model.Notification) error {
	_, err := r.client.ExecContext(r.ctx, "notification.store", `
		INSERT INTO notification (id, recipient, subject, body, status, created_at, sent_at, failure) 
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE status = VALUES(status), sent_at = VALUES(sent_at), failure = VALUES(failure)
		`,
		n.ID.String(),
		n.Recipient,
		n.Subject,
		n.Body,
		string(n.Status),
		n.CreatedAt,
		n.SentAt,
		n.Failure,
	)
	return err
}

func (r *notificationRepository) Find(id uuid.UUID) (model.Notification, error) {
	var row struct {
		ID        string     `db:"id"`
		Recipient string     `db:"recipient"`
		Subject   string     `db:"subject"`
		Body      string     `db:"body"`
		Status    string     `db:"status"`
		CreatedAt time.Time  `db:"created_at"`
		SentAt    *time.Time `db:"sent_at"`
		Failure   string     `db:"failure"`
	}
	err := r.client.GetContext(r.ctx, "notification.get", &row, `
		SELECT 
		    id,
		    recipient, 
		    subject, 
		    body, 
		    status, 
		    created_at,
		    sent_at, 
		    failure 
		FROM 
		    notification 
		WHERE 
		    id = ?
		`, id.String())
	if err != nil {
		return model.Notification{}, sqlutil.NotFound(err, model.ErrNotificationNotFound)
	}
	parsedID, err := uuid.Parse(row.ID)
	if err != nil {
		return model.Notification{}, err
	}
	return model.Notification{
		ID:        parsedID,
		Recipient: row.Recipient,
		Subject:   row.Subject,
		Body:      row.Body,
		Status:    model.Status(row.Status),
		CreatedAt: row.CreatedAt,
		SentAt:    row.SentAt,
		Failure:   row.Failure,
	}, nil
}
