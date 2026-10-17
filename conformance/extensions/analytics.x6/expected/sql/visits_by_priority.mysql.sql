-- id: visits_by_priority  (generated — do not edit)
SELECT
       COALESCE(CAST(CASE WHEN visits.is_priority THEN :k_true ELSE :k_false END AS CHAR), '') AS is_priority,
       COUNT(*) AS visit_count
FROM visits
WHERE visits.created_at >= :from AND visits.created_at < :to AND :scc_auth_0
GROUP BY COALESCE(CAST(CASE WHEN visits.is_priority THEN :k_true ELSE :k_false END AS CHAR), '');
