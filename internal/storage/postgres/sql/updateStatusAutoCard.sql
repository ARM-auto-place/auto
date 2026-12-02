UPDATE cars.car
SET card_status=$2::text,
updated_at = now()
WHERE id=$1::uuid;