-- id: visits_linked_prior  (generated — do not edit)
SELECT
       COUNT(*) AS visit_count
FROM visits
WHERE visits.visited_on >= :from AND visits.visited_on < :to AND EXISTS (SELECT 1 FROM visits AS reqvisit WHERE DATE(reqvisit.visited_on) <= DATE(visits.visited_on) AND DATE(visits.visited_on) < DATE_ADD(DATE(reqvisit.visited_on), INTERVAL 30 DAY) AND reqvisit.customer_id = visits.customer_id AND :scc_auth_0) AND :scc_auth_1;
