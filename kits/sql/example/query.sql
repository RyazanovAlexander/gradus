-- For each city, how many customers placed an order and how much they spent in all, the city that
-- spent most first; a city whose customers ordered nothing is there with zeros.
SELECT c.city,
       count(DISTINCT o.customer_id)  AS buyers,
       coalesce(sum(o.total), 0)      AS spent
FROM customers AS c
LEFT JOIN orders AS o ON o.customer_id = c.id
GROUP BY c.city
ORDER BY spent DESC, c.city;
