-- id: duration_by_stage  (generated — do not edit)
SELECT
       COALESCE(CAST(deals.stage AS TEXT), '') AS stage,
       COALESCE(AVG(CAST((julianday(deals.closed_on) - julianday(dur0.first_on)) AS INTEGER)), 0) AS decision_days
FROM deals
INNER JOIN (
  SELECT customer_id, MIN(visited_on) AS first_on
  FROM visits
  GROUP BY customer_id
) AS dur0 ON dur0.customer_id = deals.customer_id
WHERE deals.closed_on >= :from AND deals.closed_on < :to AND :scc_auth_0
GROUP BY COALESCE(CAST(deals.stage AS TEXT), '')
ORDER BY stage ASC;
