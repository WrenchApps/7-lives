CREATE TABLE IF NOT EXISTS assessments (
    account_id bigint PRIMARY KEY REFERENCES accounts(id) ON DELETE CASCADE,
    completed_at timestamptz,
    answers jsonb,
    CHECK ((completed_at IS NULL) = (answers IS NULL)),
    CHECK (answers IS NULL OR jsonb_array_length(answers) BETWEEN 1 AND 8)
);
