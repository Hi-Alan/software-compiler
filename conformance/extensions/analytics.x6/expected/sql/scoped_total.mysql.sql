-- id: scoped_total  (generated — do not edit)
SELECT
       COALESCE(SUM(CASE WHEN (visits.status IN (:p0)) THEN visits.amount END), 0) AS total
FROM visits
WHERE visits.created_at >= :from AND visits.created_at < :to AND :scc_auth_0
ORDER BY total DESC
LIMIT 10;
