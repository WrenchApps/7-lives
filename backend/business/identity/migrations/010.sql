CREATE TABLE IF NOT EXISTS social_profiles (
    account_id bigint PRIMARY KEY REFERENCES accounts(id) ON DELETE CASCADE,
    card jsonb NOT NULL,
    handle text GENERATED ALWAYS AS (card->>'handle') STORED NOT NULL UNIQUE,
    CHECK ((card->>'handle') ~ '^[a-z0-9_]{3,24}$')
);
