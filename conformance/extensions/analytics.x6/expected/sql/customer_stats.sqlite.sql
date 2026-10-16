-- id: customer_stats  (generated — do not edit)
SELECT
       COUNT(DISTINCT visits.customer_id) AS customers,
       COALESCE(AVG(visits.amount), 0) AS average
FROM visits
WHERE visits.created_at >= :from AND visits.created_at < :to AND :scc_auth_0;
