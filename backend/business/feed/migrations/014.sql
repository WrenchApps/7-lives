-- A recreated social profile must never inherit old publications.
ALTER TABLE social_profiles ADD COLUMN IF NOT EXISTS feed_ref uuid NOT NULL DEFAULT gen_random_uuid();
CREATE UNIQUE INDEX IF NOT EXISTS social_feed_ref ON social_profiles(feed_ref);

CREATE TABLE IF NOT EXISTS feed_posts (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 author uuid NOT NULL,
 body varchar(2000) NOT NULL,
 event text NOT NULL DEFAULT '',
 audience text NOT NULL CHECK (audience IN ('followers','public')),
 photo_key text UNIQUE,
 created_at timestamptz NOT NULL DEFAULT now(),
 state text NOT NULL CHECK(state IN ('upload','live','removed','hidden')),
 CHECK(body<>'' OR event<>'' OR photo_key IS NOT NULL)
);
CREATE INDEX IF NOT EXISTS feed_author ON feed_posts(author,id DESC);
CREATE TABLE IF NOT EXISTS feed_reports (
 post_id bigint REFERENCES feed_posts(id) ON DELETE CASCADE,
 reporter bigint NOT NULL,
 created_at timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(post_id,reporter)
);
