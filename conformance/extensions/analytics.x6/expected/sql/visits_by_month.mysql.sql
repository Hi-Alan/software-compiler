-- id: visits_by_month  (generated — do not edit)
SELECT
       COALESCE(CAST(DATE_FORMAT(visits.visited_on, '%Y-%m') AS CHAR), '') AS visited_on,
       COUNT(*) AS visit_count
FROM visits
WHERE visits.visited_on >= :from AND visits.visited_on < :to AND :scc_auth_0
GROUP BY COALESCE(CAST(DATE_FORMAT(visits.visited_on, '%Y-%m') AS CHAR), '')
ORDER BY visited_on ASC;
