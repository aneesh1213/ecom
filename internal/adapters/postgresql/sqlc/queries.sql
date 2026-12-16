-- name: ListProducts :many
select *
from 
products;

-- name: FindProductByID :one
select *
from products
where id = $1;


-- name: CreateOrder :one
INSERT INTO orders (
    customer_id
) values ($1) RETURNING *;


-- name: CreateOrderITem :one
INSERT INTO order_items (order_id, product_id, quantity, price_cents)
VALUES ($1, $2, $3, $4) RETURNING *;