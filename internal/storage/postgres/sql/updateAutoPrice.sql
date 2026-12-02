WITH updated_price AS (
    UPDATE cars.car_price
    SET price = $2
    WHERE car_id = $1
    RETURNING car_id
)
INSERT INTO cars.car_price (car_id, price)
SELECT $1, $2
WHERE NOT EXISTS (SELECT 1 FROM updated_price);
