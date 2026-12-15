DROP TABLE IF EXISTS challenge_participants;

ALTER TABLE challenge_boards
    DROP COLUMN IF EXISTS started_at,
    DROP COLUMN IF EXISTS status;
