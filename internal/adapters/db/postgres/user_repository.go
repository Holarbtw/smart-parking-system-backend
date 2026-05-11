package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"smart-parking-system/internal/domain"

	"github.com/jackc/pgx/v5/pgconn"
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
	HasRemote    bool            `db:"has_remote"`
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

func (ur *UserRepository) GetByIDForUpdate(ctx context.Context, userID int) (*domain.User, error) {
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
						u.category,
						u.has_remote
					from users u
					where u.id = $1 for update`
	var user userRow
	var executor sqlx.QueryerContext = ur.db
	if tx := getTx(ctx); tx != nil {
		executor = tx
	}

	err := sqlx.GetContext(ctx, executor, &user, query, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrUserNotFound
		}
		return nil, fmt.Errorf("repository.user.GetByIDForUpdate: %w", err)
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
		HasRemote:    user.HasRemote,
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

func (ur *UserRepository) SetDefaultCar(ctx context.Context, userID int, newCarID *int) error {
	query := `update users
					set default_car_id = $1
					where id = $2`
	var exec sqlx.ExtContext = ur.db
	if tx := getTx(ctx); tx != nil {
		exec = tx
	}
	result, err := exec.ExecContext(ctx, query, newCarID, userID)

	if err != nil {
		return fmt.Errorf("repository.user.SetDefaultCar: %w", err)
	}

	rows, err := result.RowsAffected()

	if err != nil {
		return fmt.Errorf("repository.user.SetDefaultCar (rows affected): %w", err)
	}

	if rows == 0 {
		return domain.ErrUserNotFound
	}

	return nil
}

func (ur *UserRepository) Update(ctx context.Context, user *domain.User) error {
	query := `update users
					set phone_number = $2, email = $3, has_remote = $4
					where id = $1`
	var exec sqlx.ExtContext = ur.db
	if tx := getTx(ctx); tx != nil {
		exec = tx
	}
	result, err := exec.ExecContext(ctx, query,
		user.ID,
		user.PhoneNumber,
		user.Email,
		user.HasRemote,
	)

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			switch pgErr.Code {
			case "23505": // уникальность
				switch pgErr.ConstraintName {
				case "uq_users_email":
					return domain.ErrEmailAlreadyExists
				}
			case "23514": // check
				switch pgErr.ConstraintName {
				case "chk_users_email_fmt":
					return domain.ErrInvalidEmailAddress
				case "chk_users_phone":
					return domain.ErrInvalidPhoneNumber
				}
			}

		}
		return fmt.Errorf("repository.user.Update: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("repository.user.Update (rows affected): %w", err)
	}

	if rowsAffected == 0 {
		return domain.ErrUserNotFound
	}

	return nil
}
