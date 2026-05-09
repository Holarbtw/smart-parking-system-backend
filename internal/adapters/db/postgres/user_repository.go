package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"smart-parking-system/internal/domain"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
)

type userRow struct {
	ID           int             `db:"id"`
	FirstName    string          `db:"first_name"`
	LastName     string          `db:"last_name"`
	Login        string          `db:"login"`
	PasswordHash string          `db:"password_hash"`
	PhoneNumber  string          `db:"phone_number"`
	Email        string          `db:"email"`
	CenterID     int             `db:"center_id"`
	Role         domain.UserRole `db:"role"`
	DefaultCarID *int            `db:"default_car_id"`
	Category     string          `db:"category"`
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
						u.id,
						u.first_name,
						u.last_name,
						u.login,
						u.password_hash,
						u.phone_number,
						u.email,
						u.center_id,
						u.role,
						u.default_car_id,
						u.category
					from users u
					where u.id = $1`
	var user userRow

	err := ur.db.GetContext(ctx, &user, query, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrUserNotFound
		}
		return nil, fmt.Errorf("repository.user.GetByID: %w", err)
	}

	userData := &domain.User{
		ID:           user.ID,
		FirstName:    user.FirstName,
		LastName:     user.LastName,
		Login:        user.Login,
		PasswordHash: user.PasswordHash,
		PhoneNumber:  user.PhoneNumber,
		Email:        user.Email,
		CenterID:     user.CenterID,
		Role:         user.Role,
		DefaultCarID: user.DefaultCarID,
		Category:     domain.Category(user.Category),
	}

	return userData, nil
}

func (ur *UserRepository) GetByLogin(ctx context.Context, login string) (*domain.User, error) {
	query := `select 
							u.id,
							u.first_name,
							u.last_name,
							u.login,
							u.password_hash,
							u.phone_number,
							u.email,
							u.center_id,
							u.role,
							u.category
						from users u
						where u.login = $1`
	var user userRow

	err := ur.db.GetContext(ctx, &user, query, login)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrUserNotFound
		}
		return nil, fmt.Errorf("repository.user.GetByLogin: %w", err)
	}

	userData := &domain.User{
		ID:           user.ID,
		FirstName:    user.FirstName,
		LastName:     user.LastName,
		Login:        user.Login,
		PasswordHash: user.PasswordHash,
		PhoneNumber:  user.PhoneNumber,
		Email:        user.Email,
		CenterID:     user.CenterID,
		Role:         user.Role,
		Category:     domain.Category(user.Category),
	}

	return userData, nil
}
