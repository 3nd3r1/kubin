-- Track each snapshot's logs blob size alongside size_bytes (compressed tarball
-- size) so total stored blob bytes can be summed directly from snapshots.
ALTER TABLE snapshots ADD COLUMN logs_size_bytes BIGINT NOT NULL DEFAULT 0;

UPDATE snapshots
SET logs_size_bytes = COALESCE((
    SELECT SUM(byte_size) FROM logs WHERE logs.snapshot_id = snapshots.id
), 0);
