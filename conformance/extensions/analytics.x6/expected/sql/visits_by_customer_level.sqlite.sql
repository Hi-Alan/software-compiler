-- id: visits_by_customer_level  (generated — do not edit)
SELECT
       COALESCE(CAST(customers.level AS TEXT), '') AS level,
       COUNT(*) AS visit_count
FROM visits
LEFT JOIN customers ON visits.customer_id = customers.id
WHERE visits.created_at >= :from AND visits.created_at < :to
GROUP BY customers.level;
