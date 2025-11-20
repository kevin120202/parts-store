-- name: GetInventory :one
SELECT quantity_on_hand FROM inventory WHERE part_number = $1;

-- name: UpdateInventory :exec
UPDATE inventory SET quantity_on_hand = $1 WHERE part_number = $2;

-- name: CreateInventory :exec
INSERT INTO inventory (part_number, quantity_on_hand)
VALUES ($1, $2)
ON CONFLICT (part_number) DO UPDATE SET quantity_on_hand = $2;

-- name: DecreaseInventory :exec
UPDATE inventory 
SET quantity_on_hand = quantity_on_hand - $1 
WHERE part_number = $2;