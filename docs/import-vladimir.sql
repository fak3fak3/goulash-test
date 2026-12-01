BEGIN;
CREATE SCHEMA IF NOT EXISTS ingestion;
CREATE TABLE IF NOT EXISTS ingestion.vladimir_companies (
    inn text PRIMARY KEY,
    name text NOT NULL,
    ogrn text NOT NULL,
    region_code text NOT NULL CHECK (region_code = '33'),
    city text NOT NULL CHECK (city = 'Владимир'),
    main_okved text NOT NULL,
    registry_date text NOT NULL
);
CREATE TEMP TABLE vladimir_import (LIKE ingestion.vladimir_companies) ON COMMIT DROP;
\copy vladimir_import FROM '/tmp/goulash-vladimir.csv' WITH (FORMAT csv, FORCE_NOT_NULL (main_okved))
DO $$
BEGIN
    IF NOT EXISTS (SELECT FROM vladimir_import) THEN
        RAISE EXCEPTION 'Vladimir registry import is empty';
    END IF;
END $$;
TRUNCATE ingestion.vladimir_companies;
INSERT INTO ingestion.vladimir_companies SELECT * FROM vladimir_import;
COMMIT;
