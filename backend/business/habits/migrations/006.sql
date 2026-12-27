CREATE TABLE IF NOT EXISTS challenge_entries (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    habit_id bigint NOT NULL REFERENCES habits(id) ON DELETE CASCADE,
    starts_on date NOT NULL,
    ends_on date NOT NULL CHECK (ends_on >= starts_on),
    withdrawn_score integer CHECK (withdrawn_score BETWEEN 0 AND ends_on - starts_on + 1)
);
CREATE INDEX IF NOT EXISTS challenge_habit ON challenge_entries(habit_id);
