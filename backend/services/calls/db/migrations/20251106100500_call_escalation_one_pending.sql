-- At most one pending escalation per call.
CREATE UNIQUE INDEX call_escalations_one_pending_idx ON call_escalations (call_id) WHERE state = 'pending';
