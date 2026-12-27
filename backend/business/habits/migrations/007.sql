CREATE TABLE IF NOT EXISTS campaign_hosts (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    account_id bigint NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    church text NOT NULL,
    zone text NOT NULL,
    UNIQUE(account_id, church)
);
CREATE TABLE IF NOT EXISTS campaigns (
    invite text PRIMARY KEY,
    host_id bigint REFERENCES campaign_hosts(id) ON DELETE SET NULL,
    church text NOT NULL,
    zone text NOT NULL,
    pillar text NOT NULL,
    visibility text NOT NULL CHECK (visibility IN ('PUBLIC','PRIVATE')),
    starts_on date NOT NULL,
    ends_on date NOT NULL CHECK(ends_on >= starts_on)
);
CREATE TABLE IF NOT EXISTS campaign_members (
    invite text NOT NULL REFERENCES campaigns(invite) ON DELETE CASCADE,
    account_id bigint NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    habit_id bigint NOT NULL REFERENCES habits(id) ON DELETE CASCADE,
    withdrawn_score integer,
    withdrew_before_start boolean NOT NULL DEFAULT false,
    PRIMARY KEY(invite,account_id)
);
CREATE INDEX IF NOT EXISTS campaign_members_owner ON campaign_members(account_id);
