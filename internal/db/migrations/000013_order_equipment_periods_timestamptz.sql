-- +migrate Up
-- The old driver reads these timezone-less values as UTC.
ALTER TABLE orders
    ALTER COLUMN rent_start TYPE timestamptz USING rent_start AT TIME ZONE 'UTC',
    ALTER COLUMN rent_end TYPE timestamptz USING rent_end AT TIME ZONE 'UTC';
ALTER TABLE equipment_status
    ALTER COLUMN start_date TYPE timestamptz USING start_date AT TIME ZONE 'UTC',
    ALTER COLUMN end_date TYPE timestamptz USING end_date AT TIME ZONE 'UTC';

-- +migrate Down
ALTER TABLE orders
    ALTER COLUMN rent_start TYPE timestamp USING rent_start AT TIME ZONE 'UTC',
    ALTER COLUMN rent_end TYPE timestamp USING rent_end AT TIME ZONE 'UTC';
ALTER TABLE equipment_status
    ALTER COLUMN start_date TYPE timestamp USING start_date AT TIME ZONE 'UTC',
    ALTER COLUMN end_date TYPE timestamp USING end_date AT TIME ZONE 'UTC';
