-- name: GetShippingCharges :many
SELECT id, min_weight, max_weight, charge, created_at
FROM shipping_charges
ORDER BY min_weight ASC;

-- name: CreateShippingCharge :one
INSERT INTO shipping_charges (id, min_weight, max_weight, charge, created_at)
VALUES (gen_random_uuid(), $1, $2, $3, NOW())
RETURNING id, min_weight, max_weight, charge, created_at;

-- name: DeleteShippingCharge :exec
DELETE FROM shipping_charges WHERE id = $1;

-- name: GetShippingChargeByWeight :one
SELECT charge FROM shipping_charges 
WHERE $1 >= min_weight AND $1 < max_weight 
ORDER BY min_weight ASC 
LIMIT 1;