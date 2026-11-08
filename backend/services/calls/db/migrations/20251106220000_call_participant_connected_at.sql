-- Per-user media connection time for escalation policy (both peers must be connected ≥15s).
ALTER TABLE call_participants ADD COLUMN IF NOT EXISTS connected_at TIMESTAMPTZ;
