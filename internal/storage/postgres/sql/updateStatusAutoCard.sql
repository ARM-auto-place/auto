UPDATE cars.car
SET card_status=$2::cars.card_status,
updated_at = now()
WHERE id=$1::uuid;