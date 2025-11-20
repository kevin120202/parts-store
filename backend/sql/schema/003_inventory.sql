-- +goose Up
CREATE TABLE inventory (
    part_number INT PRIMARY KEY,
    quantity_on_hand INT NOT NULL DEFAULT 0
);

-- +goose Down
DROP TABLE IF EXISTS inventory;