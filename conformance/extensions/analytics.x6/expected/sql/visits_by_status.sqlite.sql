-- id: visits_by_status  (generated — do not edit)
SELECT
       COALESCE(CAST(visits.status AS TEXT), '') AS status,
       COUNT(*) AS visit_count
FROM visits
WHERE visits.created_at >= :from AND visits.created_at < :to AND :scc_auth_0
GROUP BY COALESCE(CAST(visits.status AS TEXT), '')
ORDER BY status ASC;
