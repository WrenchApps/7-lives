CREATE TABLE IF NOT EXISTS social_follows (
    follower bigint REFERENCES social_profiles(account_id) ON DELETE CASCADE,
    target bigint REFERENCES social_profiles(account_id) ON DELETE CASCADE,
    accepted boolean NOT NULL,
    PRIMARY KEY (follower,target),
    CHECK (follower <> target)
);
CREATE INDEX IF NOT EXISTS social_incoming ON social_follows(target,accepted);
CREATE TABLE IF NOT EXISTS social_blocks (
    owner bigint REFERENCES accounts(id) ON DELETE CASCADE,
    target bigint REFERENCES accounts(id) ON DELETE CASCADE,
    PRIMARY KEY (owner,target),
    CHECK (owner <> target)
);

-- Apply the same revocation to both save and immediate hide.
CREATE OR REPLACE FUNCTION revoke_social_access() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF OLD.card->>'public' IS DISTINCT FROM NEW.card->>'public'
       OR (OLD.card->>'requests'='true' AND NEW.card->>'requests' IS DISTINCT FROM 'true') THEN
        DELETE FROM social_follows WHERE target=OLD.account_id;
    END IF;
    RETURN NEW;
END $$;
CREATE OR REPLACE TRIGGER social_visibility AFTER UPDATE OF card ON social_profiles
    FOR EACH ROW EXECUTE FUNCTION revoke_social_access();
