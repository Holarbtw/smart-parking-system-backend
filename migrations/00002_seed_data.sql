-- +goose Up
SELECT 'up SQL query';

INSERT INTO business_centers (name, address)
VALUES ('БЦ какой-то', 'адрес бизнес-центра');

-- Заполнение пользователей
INSERT INTO users (first_name, last_name, login, password_hash, phone_number, email, car_number, center_id, role) VALUES 
('Иван', 'Админов', 'admin_park', 'hash_12345', '+79131235555', 'ivanAdminov@mail.ru', 'А123ВЕ70', 1, 'admin'),
('Павел', 'Дубов', 'pavel_driver', 'hash_qwerty', '+79131245555', 'pavelDubow@gmail.com','А124ВЕ70', 1, 'user'),
('Анна', 'Светлова', 'anna_best', 'hash_ytrewq', '+79131255555', 'annaSvetlova@yandex.ru','А125ВЕ70', 1, 'user'),
('Сергей', 'Петров', 'sergey_88', 'hash_abcde', '+79131265555', 'sergeyPetrow@tpu.ru', 'А126ВЕ70', 1, 'user');


-- Заполнение парковочных мест
INSERT INTO parking_spots (spot_number, floor, status, center_id) 
VALUES ('A101', -1, 'free', 1);

-- Место A102 занято Павлом (ID=2) на -1 этаже
INSERT INTO parking_spots (spot_number, floor, status, center_id, employee_id) 
VALUES ('A102', -1, 'occupied', 1, 2);

-- Место B201 забронировано Анной (ID=3) на -2 этаже
INSERT INTO parking_spots (spot_number, floor, status, center_id, employee_id, expires_at) 
VALUES ('B201', -2, 'booked', 1, 3, NOW() + INTERVAL '30 minutes');

-- Место B202 свободно на -2 этаже
INSERT INTO parking_spots (spot_number, floor, status, center_id) 
VALUES ('B202', -2, 'free', 1);

-- Заполняем историю
-- Завершенная парковка: Сергей (ID=4) стоял вчера на месте A101 (ID=1)
INSERT INTO history (spot_id, employee_id, status, started_at, ended_at) 
VALUES (1, 4, 'occupied', NOW() - INTERVAL '1 day', NOW() - INTERVAL '22 hours');

-- Активная парковка: Павел (ID=2) стоит сейчас на месте A102 (ID=2)
INSERT INTO history (spot_id, employee_id, status, started_at) 
VALUES (2, 2, 'occupied', NOW() - INTERVAL '2 hours');

-- Активная бронь: Анна (ID=3) забронировала B201 (ID=3)
INSERT INTO history (spot_id, employee_id, status, started_at) 
VALUES (3, 3, 'booked', NOW() - INTERVAL '10 minutes');

UPDATE parking_spots SET current_history_id = 2 WHERE spot_id = 2;
UPDATE parking_spots SET current_history_id = 3 WHERE spot_id = 3;

-- +goose Down
SELECT 'down SQL query';
TRUNCATE business_centers, history, parking_spots, users RESTART IDENTITY CASCADE;
