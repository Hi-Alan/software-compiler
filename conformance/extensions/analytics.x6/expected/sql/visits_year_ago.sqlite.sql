-- id: visits_year_ago  (generated — do not edit)
SELECT
       COUNT(*) AS visit_count
FROM visits
WHERE visits.visited_on >= :from AND visits.visited_on < :to AND :scc_auth_0;
