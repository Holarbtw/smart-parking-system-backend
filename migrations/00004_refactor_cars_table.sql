-- +goose Up

TRUNCATE cars RESTART IDENTITY CASCADE;

ALTER TABLE cars RENAME COLUMN brand_model TO brand;

ALTER TABLE cars ADD COLUMN model VARCHAR(100) NOT NULL DEFAULT '';
ALTER TABLE cars ADD COLUMN color VARCHAR(50) NOT NULL;

INSERT INTO cars (user_id, plate_number, brand, model, color) VALUES
(1, 'А123ВЕ70', 'BMW', 'X5', 'Black'),
(2, 'А124ВЕ70', 'Toyota', 'Camry', 'White'),
(3, 'А125ВЕ154', 'Hyundai', 'Solaris', 'Silver'),
(4, 'А126ВЕ70', 'Kia', 'Rio', 'Blue');

TRUNCATE parking_spots RESTART IDENTITY CASCADE;

INSERT INTO parking_spots (floor_id, label, restriction_group, x, y, w, h) VALUES 
(1, '3', 'none', 736, 243, 87, 45),
(1, '4', 'none', 736, 174, 87, 45),
(1, '5', 'none', 462, 512, 87, 45),
(1, '6', 'none', 317, 512, 87, 45),
(1, '7', 'none', 317, 411, 87, 45),
(1, '8', 'none', 317, 342, 87, 45),
(1, '10', 'none', 317, 174, 87, 45),
(1, '11', 'none', 34, 94, 87, 45),
(1, '13', 'none', 34, 264, 87, 45),
(1, '14', 'none', 34, 342, 87, 45),
(1, '15', 'none', 34, 411, 87, 45),
(2, '19', 'none', 733, 172, 87, 45),
(2, '20', 'hr', 733, 103, 87, 45),
(2, '21', 'none', 733, 34, 87, 45),
(2, '23', 'none', 465, 349, 87, 45),
(2, '27', 'none', 315, 418, 87, 45),
(2, '28', 'none', 315, 349, 87, 45),
(2, '29', 'none', 315, 251, 87, 45),
(2, '30', 'none', 315, 182, 87, 45),
(2, '31', 'none', 32, 27, 87, 45),
(2, '32', 'none', 32, 96, 87, 45),
(2, '33', 'none', 32, 182, 87, 45),
(2, '34', 'none', 32, 251, 87, 45),
(2, '35', 'none', 32, 349, 87, 45),
(2, '36', 'none', 32, 418, 87, 45),
(2, '37', 'none', 54, 497, 87, 45);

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
ALTER TABLE cars DROP COLUMN color;
ALTER TABLE cars DROP COLUMN model;
ALTER TABLE cars RENAME COLUMN brand TO brand_model;