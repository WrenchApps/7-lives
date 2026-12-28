-- Existing installations only. Keep the owner indexes and all local FKs.
BEGIN;
SET LOCAL lock_timeout = '5s';
ALTER TABLE habits DROP CONSTRAINT IF EXISTS habits_account_id_fkey;
ALTER TABLE campaign_hosts DROP CONSTRAINT IF EXISTS campaign_hosts_account_id_fkey;
ALTER TABLE campaign_members DROP CONSTRAINT IF EXISTS campaign_members_account_id_fkey;
COMMIT;
