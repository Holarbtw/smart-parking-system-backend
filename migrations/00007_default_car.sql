-- +goose Up

ALTER TABLE users ADD COLUMN default_car_id INT REFERENCES cars(id) ON DELETE SET NULL;

UPDATE users u
SET default_car_id = (
    SELECT id FROM cars c 
    WHERE c.user_id = u.id 
    ORDER BY id ASC 
    LIMIT 1
);

-- +goose Down

ALTER TABLE users DROP COLUMN default_car_id;