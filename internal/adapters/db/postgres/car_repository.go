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

type carRow struct {
	ID          int    `db:"id"`
	UserID      int    `db:"user_id"`
	PlateNumber string `db:"plate_number"`
	Brand       string `db:"brand"`
	Model       string `db:"model"`
	Color       string `db:"color"`
}

type CarRepository struct {
	db *sqlx.DB
}

func NewCarRepository(db *sqlx.DB) *CarRepository {
	return &CarRepository{
		db: db,
	}
}

func (repo *CarRepository) GetByUserID(ctx context.Context, userID int) ([]domain.Car, error) {
	query := `select 
						c.id,
						c.plate_number,
						c.brand,
						c.model,
						c.color
					from cars c
					where c.user_id = $1 and c.deleted_at is null`
	var carsRow []carRow

	err := repo.db.SelectContext(ctx, &carsRow, query, userID)
	if err != nil {
		return nil, fmt.Errorf("repository.car.GetByUserID: %w", err)
	}

	cars := make([]domain.Car, len(carsRow))

	for i, row := range carsRow {
		cars[i] = mapRowToCar(row)
	}

	return cars, nil
}

func (repo *CarRepository) Create(ctx context.Context, car domain.Car) (int, error) {
	query := `insert into cars (user_id, plate_number, brand, model, color) values
					($1, $2, $3, $4, $5) returning id`
	var exec sqlx.ExtContext = repo.db
	if tx := getTx(ctx); tx != nil {
		exec = tx
	}
	var id int
	err := exec.QueryRowxContext(ctx, query,
		car.UserID,
		car.PlateNumber,
		car.Brand,
		car.Model,
		car.Color,
	).Scan(&id)

	var pgErr *pgconn.PgError
	if err != nil {
		if errors.As(err, &pgErr) {
			switch pgErr.Code {
			case "23505":
				if pgErr.ConstraintName == "unique_active_plate_number" {
					return 0, domain.ErrLicensePlateExists
				}
			case "23514":
				switch pgErr.ConstraintName {
				case "chk_cars_plate_fmt":
					return 0, domain.ErrInvalidLicensePlateFormat
				}
			}
		}
		return 0, fmt.Errorf("repository.car.Create: %w", err)
	}
	return id, nil
}

// Может работать внутри транзакции
func (repo *CarRepository) GetByID(ctx context.Context, ID int) (*domain.Car, error) {
	query := `select 
						c.id,
						c.user_id,
						c.plate_number,
						c.brand,
						c.model,
						c.color
					from cars c
					where c.id = $1 and c.deleted_at is null`
	var executor sqlx.QueryerContext = repo.db
	if tx := getTx(ctx); tx != nil {
		executor = tx
	}

	var row carRow
	err := sqlx.GetContext(ctx, executor, &row, query, ID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrCarNotFound
		}
		return nil, fmt.Errorf("repository.car.GetByID: %w", err)
	}

	car := mapRowToCar(row)

	return &car, nil
}

// Может работать внутри транзакции
func (repo *CarRepository) GetByIDForUpdate(ctx context.Context, ID int) (*domain.Car, error) {
	query := `select 
						c.id,
						c.user_id,
						c.plate_number,
						c.brand,
						c.model,
						c.color
					from cars c
					where c.id = $1 and c.deleted_at is null for update`
	var executor sqlx.QueryerContext = repo.db
	if tx := getTx(ctx); tx != nil {
		executor = tx
	}

	var row carRow
	err := sqlx.GetContext(ctx, executor, &row, query, ID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrCarNotFound
		}
		return nil, fmt.Errorf("repository.car.GetByID: %w", err)
	}

	car := mapRowToCar(row)

	return &car, nil
}

// Может работать внутри транзакции
func (repo *CarRepository) SoftDelete(ctx context.Context, carID, userID int) error {
	query := `update cars
					set deleted_at = now()
					where id = $1 and user_id = $2 and deleted_at is null`
	var exec sqlx.ExtContext = repo.db
	if tx := getTx(ctx); tx != nil {
		exec = tx
	}

	result, err := exec.ExecContext(ctx, query, carID, userID)
	if err != nil {
		return fmt.Errorf("repository.car.SoftDelete: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("repository.car.SoftDelete: %w", err)
	}

	if rowsAffected == 0 {
		return domain.ErrCarNotFound
	}

	return nil
}

// Может работать внутри транзакции
func (repo *CarRepository) Update(ctx context.Context, car *domain.Car) error {
	query := `update cars
					set plate_number = $1, brand = $2, model = $3, color = $4
					where id = $5 and user_id = $6 and deleted_at is null`

	var exec sqlx.ExtContext = repo.db
	if tx := getTx(ctx); tx != nil {
		exec = tx
	}

	result, err := exec.ExecContext(ctx, query,
		car.PlateNumber,
		car.Brand,
		car.Model,
		car.Color,
		car.ID,
		car.UserID,
	)

	var pgErr *pgconn.PgError
	if err != nil {
		if errors.As(err, &pgErr) {
			switch pgErr.Code {
			case "23505":
				if pgErr.ConstraintName == "unique_active_plate_number" {
					return domain.ErrLicensePlateExists
				}
			case "23514":
				switch pgErr.ConstraintName {
				case "chk_cars_plate_fmt":
					return domain.ErrInvalidLicensePlateFormat
				}
			}
		}
		return fmt.Errorf("repository.car.Update: %w", err)
	}

	rowsAffected, err := result.RowsAffected()

	if err != nil {
		return fmt.Errorf("repository.car.Update: %w", err)
	}

	if rowsAffected == 0 {
		return domain.ErrCarNotFound
	}

	return nil
}

func (repo *CarRepository) GetByUsersIDs(ctx context.Context, userIDs []int) ([]domain.Car, error) {
	query := `select id, user_id, plate_number, brand, model, color 
					from cars 
					where user_id = any($1) and deleted_at is null`

	var rows []carRow

	err := repo.db.SelectContext(ctx, &rows, query, userIDs)

	if err != nil {
		return nil, fmt.Errorf("repository.car.GetByUsersIDs: %w", err)
	}

	if len(rows) == 0 {
		return nil, domain.ErrCarNotFound
	}

	cars := make([]domain.Car, len(rows))

	for i, row := range rows {
		cars[i] = mapRowToCar(row)
	}

	return cars, nil
}
