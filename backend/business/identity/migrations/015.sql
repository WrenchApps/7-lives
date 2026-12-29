ALTER TABLE social_follows ADD COLUMN IF NOT EXISTS requested_at timestamptz NOT NULL DEFAULT now();
ALTER TABLE social_profiles ADD COLUMN IF NOT EXISTS suspended boolean NOT NULL DEFAULT false;
