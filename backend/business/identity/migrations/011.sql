ALTER TABLE accounts DROP CONSTRAINT IF EXISTS accounts_email_key;
ALTER TABLE accounts ALTER COLUMN salt DROP NOT NULL, ALTER COLUMN digest DROP NOT NULL;
CREATE TABLE IF NOT EXISTS external_identities (
    issuer text NOT NULL,
    subject text NOT NULL,
    account_id bigint NOT NULL UNIQUE REFERENCES accounts(id) ON DELETE CASCADE,
    PRIMARY KEY (issuer,subject)
);
CREATE TABLE IF NOT EXISTS oidc_flows (
    browser bytea PRIMARY KEY,
    state text NOT NULL,
    verifier text NOT NULL,
    nonce text NOT NULL,
    expires_at timestamptz NOT NULL
);

-- Revoke sessions issued before federated login without changing account data.
DELETE FROM sessions AS s
WHERE NOT EXISTS (SELECT FROM external_identities AS e WHERE e.account_id = s.account_id);
