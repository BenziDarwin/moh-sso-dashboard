-- Weekly disease status from facility facts: the surveillance team's flag rules
-- (surveillance/facilities.py and get_flags*.py), run inside one transaction.
--
-- The caller supplies target_weeks(id uuid) and the setting surveillance.rules_version.
-- Every status of those weeks is replaced: national, region, district and sub-county.
-- A facility's facts count towards its sub-county when it has one in its own district.
-- Plain SQL only (no psql meta-commands): the backend embeds and executes this file.
--
-- Deliberate differences from the scripts:
--  * Weeks are per epi year. The scripts drop the year, merging e.g. 2025 and
--    2026 week 40 into one result.
--  * Malaria positivity needs tests: positives with zero tests give no rate.
--    In pandas that rate is infinite and counts as "> 50%".
--  * The scripts' perinatal-death rule tests disease == 'perinatal_deaths', which
--    no row has. Perinatal deaths are instead the facility's early neonatal deaths
--    and fresh and macerated stillbirths together, flagged like maternal deaths.
--  * Viral Haemorrhagic Fever, Mpox, Polio, Meningococcal Meningitis and Shigella
--    are not in the scripts. Their thresholds follow IDSR alert practice until
--    the surveillance team confirms them.

-- One row per fact, with the location it reports for and its source label's subject.
-- Source labels map to facts as process.sql does: '<X> Cases' becomes disease X;
-- exact indicator names stay indicators.
CREATE TEMP TABLE status_facts ON COMMIT DROP AS
SELECT m.epi_week_id, m.facility_id, sc.id AS sub_county_id, dist.id AS district_id, dist.region_id,
       d.name AS disease, i.name AS indicator, m.metric_value AS v
FROM facility_weekly_metrics m
JOIN target_weeks t ON t.id = m.epi_week_id
JOIN facilities f ON f.id = m.facility_id
JOIN districts dist ON dist.id = f.district_id
LEFT JOIN sub_counties sc ON sc.id = f.sub_county_id AND sc.district_id = dist.id
LEFT JOIN diseases d ON d.id = m.disease_id
LEFT JOIN indicators i ON i.id = m.indicator_id;
ANALYZE status_facts;

-- Per facility-week malaria test positivity. Like the scripts' inner merge, a rate
-- exists only when both tests and positives are reported.
CREATE TEMP TABLE status_positivity ON COMMIT DROP AS
SELECT epi_week_id, facility_id, sub_county_id, district_id, region_id,
       round(100 * positives / tested, 1) AS rate
FROM (
  SELECT epi_week_id, facility_id, sub_county_id, district_id, region_id,
         sum(v) FILTER (WHERE indicator IN ('Cases Tested with RDT', 'Cases Tested with Microscopy')) AS tested,
         sum(v) FILTER (WHERE indicator IN ('RDT Positive Cases', 'Microscopy Positive Cases')) AS positives
  FROM status_facts
  WHERE indicator IN ('Cases Tested with RDT', 'Cases Tested with Microscopy', 'RDT Positive Cases', 'Microscopy Positive Cases')
  GROUP BY epi_week_id, facility_id, sub_county_id, district_id, region_id
) totals
WHERE tested > 0 AND positives IS NOT NULL;

-- Per facility-week perinatal deaths: early neonatal deaths and stillbirths together.
CREATE TEMP TABLE status_perinatal ON COMMIT DROP AS
SELECT epi_week_id, sub_county_id, district_id, region_id, sum(v) AS deaths
FROM status_facts
WHERE indicator IN ('Early Neonatal Deaths 0-7 days', 'Fresh Still Birth Deaths', 'Macerated Still Births')
GROUP BY epi_week_id, facility_id, sub_county_id, district_id, region_id;

-- Every flag a single fact raises, as (subject, severity). Severity 4..1 is
-- Maroon, Red, Yellow, Green. Thresholds are the scripts', condition for condition,
-- including their order where ranges overlap.
CREATE TEMP TABLE status_flags ON COMMIT DROP AS
SELECT epi_week_id, sub_county_id, district_id, region_id, subject, severity FROM (
  SELECT epi_week_id, sub_county_id, district_id, region_id,
    CASE
      WHEN disease IN ('Plague', 'Chikungunya', 'Acute Flaccid Paralysis', 'Yellow Fever', 'Anthrax',
                       'Viral Haemorrhagic Fever', 'Mpox', 'Polio') THEN disease
      WHEN disease IN ('Dengue Fever', 'Guinea Worm', 'Leprosy', 'Lymphatic Filariasis', 'Onchocerciasis',
                       'Schistosomiasis', 'Trachoma', 'Influenza new subtype', 'Suspected Rabies',
                       'Cholera', 'Measles', 'Meningococcal Meningitis', 'Shigella') THEN disease
      WHEN indicator = 'Maternal Deaths' THEN 'Maternal Deaths'
      WHEN disease = 'Malaria Diagnosed Deaths' THEN 'Malaria'
    END AS subject,
    CASE
      WHEN disease IN ('Plague', 'Chikungunya', 'Acute Flaccid Paralysis', 'Yellow Fever',
                       'Viral Haemorrhagic Fever', 'Mpox', 'Polio') THEN CASE WHEN v > 0 THEN 4 END
      WHEN disease IN ('Dengue Fever', 'Guinea Worm', 'Leprosy', 'Lymphatic Filariasis', 'Onchocerciasis',
                       'Schistosomiasis', 'Trachoma') THEN CASE WHEN v > 1 THEN 3 END
      WHEN disease = 'Influenza new subtype' THEN
        CASE WHEN v > 20 THEN 4 WHEN v >= 10 THEN 3 WHEN v > 1 THEN 2 WHEN v = 1 THEN 1 END
      WHEN disease = 'Suspected Rabies' THEN
        CASE WHEN v >= 5 THEN 3 WHEN v >= 2 AND v <= 4 THEN 2 WHEN v = 1 THEN 1 END
      WHEN disease = 'Meningococcal Meningitis' THEN
        CASE WHEN v >= 5 THEN 4 WHEN v >= 2 THEN 3 WHEN v >= 1 THEN 2 END
      WHEN disease = 'Shigella' THEN
        CASE WHEN v >= 5 THEN 3 WHEN v >= 2 THEN 2 WHEN v >= 1 THEN 1 END
      WHEN disease = 'Anthrax' THEN CASE WHEN v >= 1 THEN 4 END
      WHEN disease = 'Cholera' THEN CASE WHEN v >= 10 THEN 4 ELSE 3 END
      WHEN disease = 'Measles' THEN
        CASE WHEN v > 20 THEN 4 WHEN v >= 10 THEN 3 WHEN v > 5 THEN 2 ELSE 1 END
      WHEN indicator = 'Maternal Deaths' THEN CASE WHEN v >= 5 THEN 4 ELSE 3 END
      WHEN disease = 'Malaria Diagnosed Deaths' THEN CASE WHEN v > 0 THEN 4 END
    END AS severity
  FROM status_facts
  UNION ALL
  SELECT epi_week_id, sub_county_id, district_id, region_id, 'Malaria',
         CASE WHEN rate > 50 THEN 3 WHEN rate > 30 THEN 2 END
  FROM status_positivity
  UNION ALL
  SELECT epi_week_id, sub_county_id, district_id, region_id, 'Perinatal Deaths',
         CASE WHEN deaths >= 5 THEN 4 WHEN deaths > 0 THEN 3 END
  FROM status_perinatal
) raised
WHERE subject IS NOT NULL AND severity IS NOT NULL;
ANALYZE status_flags;

-- A subject that is not an indicator is a disease, created if new (as process.sql does).
INSERT INTO diseases(name)
SELECT DISTINCT subject FROM status_flags r
WHERE NOT EXISTS (SELECT 1 FROM indicators i WHERE i.name = r.subject)
ON CONFLICT (name) DO NOTHING;

-- Replace the weeks' statuses, whatever produced them (including CSV imports).
DELETE FROM weekly_status s USING target_weeks t
WHERE s.epi_week_id = t.id;

-- Each subject takes its most severe flag at each level.
INSERT INTO weekly_status(region_id, district_id, sub_county_id, disease_id, indicator_id, epi_week_id, status, source_name)
SELECT lvl.region_id, lvl.district_id, lvl.sub_county_id, d.id, i.id, lvl.epi_week_id,
       (ARRAY['GREEN', 'YELLOW', 'RED', 'MAROON'])[lvl.severity]::risk_level,
       'computed:flags:v' || current_setting('surveillance.rules_version')
FROM (
  SELECT epi_week_id, NULL::uuid AS region_id, NULL::uuid AS district_id, NULL::uuid AS sub_county_id,
         subject, max(severity) AS severity
  FROM status_flags GROUP BY epi_week_id, subject
  UNION ALL
  SELECT epi_week_id, region_id, NULL::uuid, NULL::uuid, subject, max(severity)
  FROM status_flags GROUP BY epi_week_id, region_id, subject
  UNION ALL
  SELECT epi_week_id, region_id, district_id, NULL::uuid, subject, max(severity)
  FROM status_flags GROUP BY epi_week_id, region_id, district_id, subject
  UNION ALL
  SELECT epi_week_id, region_id, district_id, sub_county_id, subject, max(severity)
  FROM status_flags WHERE sub_county_id IS NOT NULL
  GROUP BY epi_week_id, region_id, district_id, sub_county_id, subject
) lvl
LEFT JOIN indicators i ON i.name = lvl.subject
LEFT JOIN diseases d ON i.id IS NULL AND d.name = lvl.subject;

INSERT INTO surveillance_status_computations(epi_week_id, rules_version, computed_at)
SELECT id, current_setting('surveillance.rules_version')::int, now() FROM target_weeks
ON CONFLICT (epi_week_id) DO UPDATE SET rules_version = EXCLUDED.rules_version, computed_at = EXCLUDED.computed_at;
