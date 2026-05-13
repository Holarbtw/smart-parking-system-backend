-- +goose Up

ALTER TABLE reservations ADD COLUMN extension_count INT DEFAULT 0;

-- +goose Down

ALTER TABLE reservations DROP COLUMN extension_count;