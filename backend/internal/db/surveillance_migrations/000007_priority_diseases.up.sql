-- The priority diseases the dashboard monitors, registered before their data
-- arrives so filters and lists know them. Facility facts label cases
-- '<name> Cases', so these names are the labels the flag rules match.
INSERT INTO diseases (name)
VALUES
  ('Chikungunya'),
  ('Malaria'),
  ('Meningococcal Meningitis'),
  ('Mpox'),
  ('Polio'),
  ('Shigella'),
  ('Suspected Rabies'),
  ('Viral Haemorrhagic Fever')
ON CONFLICT (name) DO NOTHING;

-- Early neonatal deaths and fresh and macerated stillbirths, flagged together.
INSERT INTO indicators (name)
VALUES ('Perinatal Deaths')
ON CONFLICT (name) DO NOTHING;
