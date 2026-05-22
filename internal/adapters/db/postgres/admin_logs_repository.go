package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"smart-parking-system/internal/domain"
	"time"

	"github.com/jmoiron/sqlx"
)

type AdminLogsRepository struct {
	db *sqlx.DB
}

func NewAdminLogsRepository(db *sqlx.DB) *AdminLogsRepository {
	return &AdminLogsRepository{
		db: db,
	}
}

type auditLogDB struct {
	ID         int64             `db:"id"`
	AdminID    int               `db:"admin_id"`
	ActionType domain.ActionType `db:"action_type"`
	EntityID   int               `db:"entity_id"`
	EntityType domain.EntityType `db:"entity_type"`
	OldValues  json.RawMessage   `db:"old_values"`
	NewValues  json.RawMessage   `db:"new_values"`
	Reason     *string           `db:"reason"`
	CreatedAt  time.Time         `db:"created_at"`
}

func (r *AdminLogsRepository) Create(ctx context.Context, log domain.AdminAuditLog) error {
	query := `insert into admin_audit_logs (admin_id, action_type, entity_id, entity_type, old_values, new_values, reason) 
					values ($1, $2, $3, $4, $5, $6, $7)`

	_, err := r.db.ExecContext(ctx, query,
		log.AdminID, log.ActionType, log.EntityID, log.EntityType, log.OldValues, log.NewValues, log.Reason,
	)
	if err != nil {
		return fmt.Errorf("repository.admin_logs.Create: %w", err)
	}

	return nil
}
