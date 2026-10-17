-- id: visits_by_month  (generated — do not edit)
SELECT
       COALESCE(CAST(strftime('%Y-%m', visits.visited_on) AS TEXT), '') AS visited_on,
       COUNT(*) AS visit_count
FROM visits
WHERE visits.visited_on >= :from AND visits.visited_on < :to AND :scc_auth_0
GROUP BY COALESCE(CAST(strftime('%Y-%m', visits.visited_on) AS TEXT), '')
ORDER BY visited_on ASC;
