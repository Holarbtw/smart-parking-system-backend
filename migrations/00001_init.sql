-- +goose Up

CREATE TABLE business_centers (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    address TEXT NOT NULL,
    timezone VARCHAR(50) NOT NULL DEFAULT 'UTC'
);

CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    first_name VARCHAR(200),
    last_name VARCHAR(200),
    login VARCHAR(50) NOT NULL,
    password_hash TEXT NOT NULL,
    phone_number VARCHAR(20) NOT NULL,
    email TEXT NOT NULL,
    center_id INT NOT NULL,
    role VARCHAR(20) NOT NULL,
    category VARCHAR(20) NOT NULL,
    has_remote BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT uq_users_login UNIQUE(login),
    CONSTRAINT uq_users_email UNIQUE(email),
    CONSTRAINT fk_users_center FOREIGN KEY (center_id) REFERENCES business_centers(id),
    CONSTRAINT chk_users_login_len CHECK (length(login) >= 6),
    CONSTRAINT chk_users_role CHECK (role IN ('admin', 'user')),
    CONSTRAINT chk_users_phone CHECK (phone_number ~ '^\+[1-9]\d{1,14}$'),
    CONSTRAINT chk_users_email_fmt CHECK (email ~* '^[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}$')
);

CREATE TABLE cars (
    id SERIAL PRIMARY KEY,
    user_id INT NOT NULL,
    plate_number VARCHAR(15) NOT NULL,
    brand_model TEXT,

    CONSTRAINT fk_cars_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    CONSTRAINT uq_cars_plate UNIQUE(plate_number),
    CONSTRAINT chk_cars_plate_fmt CHECK (plate_number ~ '^[АВЕКМНОРСТУХ]{1}\d{3}[АВЕКМНОРСТУХ]{2}\d{2,3}$')
);

CREATE TABLE parking_spots (
    id SERIAL PRIMARY KEY,
    center_id INT NOT NULL,
    label VARCHAR(10) NOT NULL,
    floor INT NOT NULL,
    restriction_group VARCHAR(20) NOT NULL DEFAULT 'none',

    CONSTRAINT fk_spots_center FOREIGN KEY (center_id) REFERENCES business_centers(id) ON DELETE CASCADE,
    CONSTRAINT uq_spots_center_label UNIQUE(center_id, label)
);

CREATE TABLE reservations (
    id SERIAL PRIMARY KEY,
    user_id INT NOT NULL,
    spot_id INT NOT NULL,
    car_id INT NOT NULL,
    status VARCHAR(15) NOT NULL,
    res_type VARCHAR(20) NOT NULL,
    planned_start TIMESTAMPTZ NOT NULL,
    planned_end TIMESTAMPTZ NOT NULL,
    actual_start TIMESTAMPTZ,
    actual_end TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT chk_res_res_type CHECK (res_type IN ('hold', 'schedule')),
    CONSTRAINT fk_res_user FOREIGN KEY (user_id) REFERENCES users(id),
    CONSTRAINT fk_res_spot FOREIGN KEY (spot_id) REFERENCES parking_spots(id) ON DELETE CASCADE,
    CONSTRAINT fk_res_car FOREIGN KEY (car_id) REFERENCES cars(id),
    CONSTRAINT chk_res_status CHECK (status IN ('planned', 'active', 'completed', 'cancelled', 'no_show')),
    CONSTRAINT chk_res_times CHECK (planned_start < planned_end)
);


-- +goose Down
DROP TABLE IF EXISTS reservations;
DROP TABLE IF EXISTS parking_spots;
DROP TABLE IF EXISTS cars;
DROP TABLE IF EXISTS users;
DROP TABLE IF EXISTS business_centers;