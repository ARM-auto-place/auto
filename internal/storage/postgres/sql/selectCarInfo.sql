SELECT
    c.id,
    c.mark,
    c.model,
    c.build_year,
    c.power,
    c.type_power,
    c.owners,
    c.condition,
    c.steering_wheel,
    c.color,
    c.descriptions,
    c.created_at,
    c.updated_at,
    c.release,
    c.images,
    c.vin,
    c.kilometre,
    cp.price,
    uc.user_id,
    c.card_status,
    COALESCE(uc.user_id = $2, false),
    EXISTS (SELECT 1 FROM cars.favorite_cars f WHERE f.car_id = c.id AND f.user_id = $2)
FROM cars.car AS c
LEFT JOIN cars.user_cars AS uc ON uc.car_id = c.id
LEFT JOIN cars.car_price AS cp ON cp.car_id = c.id
WHERE c.id = $1;
