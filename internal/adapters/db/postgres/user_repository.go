package postgres

import (
	"context"
	"database/sql"
	"errors"

	"smart-parking-system/internal/domain"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
)

type userRow struct {
	FirstName   string `db:"first_name"`
	LastName    string `db:"last_name"`
	PhoneNumber string `db:"phone_number"`
	Email       string `db:"email"`
	CenterID    int    `db:"center_id"`
	Category    string `db:"category"`
}

type UserRepository struct {
	db *sqlx.DB
}

func NewUserRepository(db *sqlx.DB) *UserRepository {
	return &UserRepository{
		db: db,
	}
}

func (ur *UserRepository) GetByID(ctx context.Context, userID int) (*domain.User, error) {
	query := `select 
						u.first_name,
						u.last_name,
						u.phone_number,
						u.email,
						u.center_id,
						u.category
					from users u
					where u.id = $1`
	var user userRow

	err := ur.db.GetContext(ctx, &user, query, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrUserNotFound
		}
		return nil, err
	}

	userData := &domain.User{
		ID:          userID,
		FirstName:   user.FirstName,
		LastName:    user.LastName,
		PhoneNumber: user.PhoneNumber,
		Email:       user.Email,
		CenterID:    user.CenterID,
		Category:    domain.Category(user.Category),
	}

	return userData, nil
}
