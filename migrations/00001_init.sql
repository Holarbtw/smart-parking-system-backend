-- +goose Up
SELECT 'up SQL query';

create table business_centers(
    id SERIAL primary KEY,
    name varchar(30) not null,
    address text not null
);

create table users(
user_id SERIAL primary KEY,
first_name varchar(200),
last_name varchar(200),
login varchar(50) unique not null check(length(login) >= 6),
password_hash text not null,
phone_number VARCHAR(20) NOT NULL CHECK (phone_number ~ '^\+[1-9]\d{1,14}$'),
email text unique not null check (email ~* '^[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}$'),
car_number VARCHAR(10) NOT NULL CHECK (car_number ~ '^[АВЕКМНОРСТУХ]{1}\d{3}[АВЕКМНОРСТУХ]{2}\d{2,3}$'),
center_id int not null references business_centers(id),
role varchar(20) not null check (role in ('admin', 'user')),
created_at TIMESTAMPTZ default current_timestamp
);

create table parking_spots(
spot_id SERIAL primary key,
spot_number varchar(10) unique not null,
status varchar(15) default 'free' check (status in ('free', 'occupied', 'booked')),
floor int not null,
center_id int not null references business_centers(id),
employee_id int references users(user_id),
current_history_id int,
expires_at TIMESTAMPTZ
);

create table history(
history_id SERIAL primary key,
spot_id int references parking_spots(spot_id),
status varchar(15) not null check(status in ('occupied', 'booked')),
employee_id int references users(user_id),
started_at TIMESTAMPTZ not null default current_timestamp,
ended_at TIMESTAMPTZ
);

-- +goose Down
SELECT 'down SQL query';
drop table if exists history;
drop table if exists parking_spots;
drop table if exists users;