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
    c.card_status
FROM cars.car AS c
LEFT JOIN cars.user_cars AS uc ON uc.car_id = c.id
LEFT JOIN cars.car_price AS cp ON cp.car_id = c.id
WHERE c.card_status <> 'archived'
ORDER BY c.created_at DESC, c.id 
LIMIT 50;