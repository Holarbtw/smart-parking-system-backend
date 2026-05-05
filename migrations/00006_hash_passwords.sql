-- +goose Up

UPDATE users 
SET login = 'ivan123',
password_hash = '$2a$10$l31IKtoKPAh.1X9tV2OfV.FGm7NBc.bFD7346LfiOcm6nHqylagpu'
WHERE id = 1;

UPDATE users 
SET login = 'pavel123',
password_hash = '$2a$10$61NZ5QL7fMGYZszwo6n9XOQ3p3zDCFClaYTM4T.azss0ST1Ko5uqW'
WHERE id = 2;

UPDATE users 
SET login = 'anna123',
password_hash = '$2a$10$uS3b.bDaWSF3lmMFWhPJ6e/oUg/r5I2DmwarPfdFfWNqfx4L.ZZXK'
WHERE id = 3;

UPDATE users 
SET login = 'sergey123',
password_hash = '$2a$10$2SQsVUlRVTViIHMIfuS3.ebUDzJozb1A4cPk8IkjclWP7XNAF4UmW'
WHERE id = 4;

-- +goose Down