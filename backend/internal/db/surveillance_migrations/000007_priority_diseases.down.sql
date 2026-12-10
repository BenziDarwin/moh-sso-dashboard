-- Remove the names this migration added, unless facts or alerts refer to them.
-- Their computed statuses go with them (ON DELETE CASCADE).
DELETE FROM indicators i
WHERE i.name = 'Perinatal Deaths'
  AND NOT EXISTS (SELECT 1 FROM facility_weekly_metrics m WHERE m.indicator_id = i.id);
DELETE FROM diseases d
WHERE d.name IN ('Meningococcal Meningitis', 'Mpox', 'Polio', 'Shigella', 'Viral Haemorrhagic Fever')
  AND NOT EXISTS (SELECT 1 FROM facility_weekly_metrics m WHERE m.disease_id = d.id)
  AND NOT EXISTS (SELECT 1 FROM alerts a WHERE a.disease_id = d.id);
