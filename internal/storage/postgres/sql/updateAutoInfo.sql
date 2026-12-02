UPDATE cars.car
SET mark = COALESCE($2, mark),
    model = COALESCE($3, model),
    build_year = COALESCE($4, build_year),
    power = COALESCE($5, power),
    type_power = COALESCE($6, type_power),
    owners = COALESCE($7, owners),
    condition = COALESCE($8, condition),
    steering_wheel = COALESCE($9, steering_wheel),
    color = COALESCE($10, color),
    descriptions = COALESCE($11, descriptions),
    release = COALESCE($12, release),
    images = COALESCE($13::jsonb, images),
    vin = COALESCE($14, vin),
    kilometre = COALESCE($15, kilometre),
    updated_at = statement_timestamp()
WHERE id = $1;
