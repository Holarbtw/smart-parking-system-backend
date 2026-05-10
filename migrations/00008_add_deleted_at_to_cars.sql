-- +goose Up

ALTER TABLE cars ADD COLUMN deleted_at TIMESTAMPTZ DEFAULT NULL;

ALTER TABLE cars DROP CONSTRAINT uq_cars_plate;

CREATE UNIQUE INDEX unique_active_plate_number
ON cars (plate_number)
WHERE (deleted_at is NULL);

-- +goose Down

DROP INDEX unique_active_plate_number;

DELETE FROM cars WHERE deleted_at IS NOT NULL;

ALTER TABLE cars ADD CONSTRAINT uq_cars_plate UNIQUE(plate_number);

ALTER TABLE cars DROP COLUMN deleted_at;