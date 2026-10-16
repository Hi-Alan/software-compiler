-- id: deals_year_ago_prev  (generated — do not edit)
SELECT
       COUNT(*) AS deal_count
FROM deals
WHERE deals.closed_on >= :from AND deals.closed_on < :to AND :scc_auth_0;
