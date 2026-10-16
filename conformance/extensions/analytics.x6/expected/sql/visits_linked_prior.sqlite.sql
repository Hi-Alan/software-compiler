-- id: visits_linked_prior  (generated — do not edit)
SELECT
       COUNT(*) AS visit_count
FROM visits
WHERE visits.visited_on >= :from AND visits.visited_on < :to AND EXISTS (SELECT 1 FROM visits AS reqvisit WHERE date(reqvisit.visited_on) <= date(visits.visited_on) AND date(visits.visited_on) < date(reqvisit.visited_on, '+30 days') AND reqvisit.customer_id = visits.customer_id AND :scc_auth_0) AND :scc_auth_1;
