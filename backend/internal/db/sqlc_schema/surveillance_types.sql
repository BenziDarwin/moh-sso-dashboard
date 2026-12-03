-- Read by sqlc only, never run. surveillance_migrations/000001 creates these
-- types inside DO blocks so it tolerates existing ones, and sqlc does not
-- execute DO blocks; without this file it would not know the types.
-- Keep in step with 000001_surveillance.up.sql.
CREATE TYPE risk_level AS ENUM ('MAROON', 'RED', 'YELLOW', 'GREEN');
CREATE TYPE alert_status AS ENUM ('NEW', 'ACKNOWLEDGE', 'INVESTIGATING', 'RESOLVED', 'CLOSED');
