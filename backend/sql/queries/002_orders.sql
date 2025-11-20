-- name: CreateOrder :one
INSERT INTO orders (
    id, created_at, updated_at, status, total_price, 
    shipping_handling, customer_name, customer_email, mailing_address,
    credit_card_number, credit_card_expiry, authorization_number
) VALUES (
    gen_random_uuid(), NOW(), NOW(), $1, $2, $3, $4, $5, $6, $7, $8, $9
) RETURNING id, created_at, status, total_price, shipping_handling, authorization_number;

-- name: CreateOrderItem :exec
INSERT INTO order_items (id, order_id, part_number, quantity, price_per_unit)
VALUES (gen_random_uuid(), $1, $2, $3, $4);