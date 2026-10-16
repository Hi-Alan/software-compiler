-- id: per_avg_amount  (generated — do not edit)
SELECT _q._v AS per_avg_amount
FROM (
SELECT COALESCE(AVG(per_avg), 0) AS _v FROM (SELECT AVG(visits.amount) AS per_avg FROM visits WHERE visits.visited_on >= :from AND visits.visited_on < :to AND :scc_auth_0 GROUP BY visits.customer_id) AS _per
) AS _q
LIMIT 1;
