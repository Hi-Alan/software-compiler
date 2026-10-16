-- id: median_decision_days  (generated — do not edit)
SELECT _q._v AS decision_days
FROM (
SELECT COALESCE(AVG(_m._v), 0) AS _v FROM (SELECT DATEDIFF(deals.closed_on, dur0.first_on) AS _v, ROW_NUMBER() OVER (ORDER BY DATEDIFF(deals.closed_on, dur0.first_on)) AS _rn, COUNT(*) OVER () AS _cnt FROM deals
INNER JOIN (
  SELECT customer_id, MIN(visited_on) AS first_on
  FROM visits
  GROUP BY customer_id
) AS dur0 ON dur0.customer_id = deals.customer_id WHERE (deals.closed_on >= :from AND deals.closed_on < :to AND :scc_auth_0) AND DATEDIFF(deals.closed_on, dur0.first_on) IS NOT NULL) _m WHERE _m._rn >= _m._cnt / 2.0 AND _m._rn <= _m._cnt / 2.0 + 1
) AS _q;
