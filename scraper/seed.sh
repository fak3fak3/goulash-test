#!/bin/sh
set -eu

schema=$(psql "$SCRAPER_DATABASE_URL" -At -v ON_ERROR_STOP=1 -c "SELECT to_regclass('ingestion.sources')")
if [ -n "$schema" ]; then
    seeded=$(psql "$SCRAPER_DATABASE_URL" -At -v ON_ERROR_STOP=1 -c "
        SELECT EXISTS (
            SELECT 1 FROM ingestion.collection_runs r
            JOIN ingestion.sources s ON s.id = r.source_id
            WHERE s.code = 'catalog-csv' AND r.status = 'succeeded'
        )
    ")
    if [ "$seeded" = t ]; then
        exit 0
    fi
fi

exec catalog-import -file /data/flour-catalog.csv
