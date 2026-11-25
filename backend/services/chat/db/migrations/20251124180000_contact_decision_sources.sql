-- Expand-only: record how each side's final like was determined (explicit vs default).

ALTER TABLE contacts
    ADD COLUMN source_low TEXT CHECK (source_low IN ('explicit', 'default')),
    ADD COLUMN source_high TEXT CHECK (source_high IN ('explicit', 'default'));