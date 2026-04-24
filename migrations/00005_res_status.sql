-- +goose Up

ALTER TABLE reservations DROP CONSTRAINT chk_res_res_type;
ALTER TABLE reservations ADD CONSTRAINT chk_res_res_type CHECK(res_type in ('hold', 'schedule', 'drive_in'));

-- +goose Down

UPDATE reservations SET res_type = 'schedule' WHERE res_type = 'drive_in';
ALTER TABLE reservations DROP CONSTRAINT chk_res_res_type;
ALTER TABLE reservations ADD CONSTRAINT chk_res_res_type CHECK(res_type in ('hold', 'schedule'));