-- +goose Up

INSERT INTO business_centers (name, address, timezone)
VALUES ('БЦ Елань', 'Томск, ул. Советская, 78', 'Asia/Tomsk');

INSERT INTO users (first_name, last_name, login, password_hash, phone_number, email, center_id, role, category, has_remote) VALUES 
('Иван', 'Админов', 'admin_park', 'hash_12345', '+79131235555', 'ivanAdminov@mail.ru', 1, 'admin', 'management', true),
('Павел', 'Дубов', 'pavel_driver', 'hash_qwerty', '+79131245555', 'pavelDubow@gmail.com', 1, 'user', 'staff', false),
('Анна', 'Светлова', 'anna_best', 'hash_ytrewq', '+79131255555', 'annaSvetlova@yandex.ru', 1, 'user', 'hr', false),
('Сергей', 'Петров', 'sergey_88', 'hash_abcde', '+79131265555', 'sergeyPetrow@tpu.ru', 1, 'user', 'staff', false);

INSERT INTO cars (user_id, plate_number, brand_model) VALUES
(1, 'А123ВЕ70', 'BMW X5'),
(2, 'А124ВЕ70', 'Toyota Camry'),
(3, 'А125ВЕ154', 'Hyundai Solaris'),
(4, 'А126ВЕ70', 'Kia Rio');

INSERT INTO parking_spots (center_id, label, floor, restriction_group) VALUES 
(1, '3', -1, 'none'),
(1, '4', -1, 'none'),
(1, '5', -1, 'none'),
(1, '6', -1, 'none'),
(1, '7', -1, 'none'),
(1, '8', -1, 'none'),
(1, '10', -1, 'none'),
(1, '11', -1, 'none'),
(1, '13', -1, 'none'),
(1, '14', -1, 'none'),
(1, '15', -1, 'none'),
(1, '19', -2, 'none'),
(1, '20', -2, 'hr'),
(1, '21', -2, 'none'),
(1, '23', -2, 'none'),
(1, '27', -2, 'none'),
(1, '28', -2, 'none'),
(1, '29', -2, 'none'),
(1, '30', -2, 'none'),
(1, '31', -2, 'none'),
(1, '32', -2, 'none'),
(1, '33', -2, 'none'),
(1, '34', -2, 'none'),
(1, '35', -2, 'none'),
(1, '36', -2, 'none'),
(1, '37', -2, 'none');



-- завершенная парковка: Сергей (ID=4) стоял вчера на месте A101 (ID=1)
INSERT INTO reservations (user_id, spot_id, car_id, status, res_type, planned_start, planned_end, actual_start, actual_end) 
VALUES (4, 1, 4, 'completed', 'schedule', NOW() - INTERVAL '1 day', NOW() - INTERVAL '22 hours', NOW() - INTERVAL '1 day', NOW() - INTERVAL '22 hours');

-- активная парковка: Павел (ID=2) стоит на месте A102 (ID=2)
-- машина заехала, статус 'active'
INSERT INTO reservations (user_id, spot_id, car_id, status,res_type, planned_start, planned_end, actual_start) 
VALUES (2, 2, 2, 'active', 'schedule', NOW() - INTERVAL '2 hours', NOW() + INTERVAL '2 hours', NOW() - INTERVAL '2 hours');

-- будущая бронь: Анна (ID=3) забронировала HR-место (ID=4) на час вперёд
INSERT INTO reservations (user_id, spot_id, car_id, status, res_type, planned_start, planned_end) 
VALUES (3, 4, 3, 'planned', 'hold', NOW(), NOW() + INTERVAL '1 hour');


-- +goose Down
TRUNCATE business_centers, users, cars, parking_spots, reservations RESTART IDENTITY CASCADE;