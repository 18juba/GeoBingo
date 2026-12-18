-- Track non-spoiling cell completion count (0-9) for 1v1 challenge rooms.

ALTER TABLE challenge_participants
    ADD COLUMN filled_count SMALLINT NOT NULL DEFAULT 0 CHECK (filled_count BETWEEN 0 AND 9);
