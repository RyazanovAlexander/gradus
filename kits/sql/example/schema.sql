-- The lesson's database: a shop's customers and their orders. Running this file brings the database
-- to the lesson's start, whatever was done in it before.
DROP TABLE IF EXISTS orders, customers;

CREATE TABLE customers (
    id   integer PRIMARY KEY,
    name text NOT NULL,
    city text NOT NULL
);

CREATE TABLE orders (
    id          integer PRIMARY KEY,
    customer_id integer NOT NULL REFERENCES customers (id),
    placed_on   date    NOT NULL,
    total       numeric(10, 2) NOT NULL CHECK (total > 0)
);

INSERT INTO customers (id, name, city) VALUES
    (1, 'Anna',   'Kazan'),
    (2, 'Boris',  'Perm'),
    (3, 'Vera',   'Kazan'),
    (4, 'Gleb',   'Omsk');

INSERT INTO orders (id, customer_id, placed_on, total) VALUES
    (1, 1, '2026-11-02', 1200.00),
    (2, 1, '2026-11-15',  340.50),
    (3, 2, '2026-11-20',  990.00),
    (4, 3, '2026-12-01',   75.00),
    (5, 1, '2026-12-03',  410.00),
    (6, 3, '2026-12-09', 2300.00);
