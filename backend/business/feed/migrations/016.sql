CREATE TABLE IF NOT EXISTS feed_reactions (
 post_id bigint REFERENCES feed_posts ON DELETE CASCADE,
 actor uuid NOT NULL,
 kind text NOT NULL CHECK(kind IN ('like','clap','strength','prayer','inspire')),
 created_at timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(post_id,actor)
);
CREATE TABLE IF NOT EXISTS feed_bookmarks (
 post_id bigint REFERENCES feed_posts ON DELETE CASCADE,
 actor uuid NOT NULL,
 PRIMARY KEY(actor,post_id)
);
CREATE TABLE IF NOT EXISTS feed_comments (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 post_id bigint NOT NULL REFERENCES feed_posts ON DELETE CASCADE,
 actor uuid NOT NULL,
 body varchar(600) NOT NULL,
 parent bigint REFERENCES feed_comments ON DELETE CASCADE,
 hidden boolean NOT NULL DEFAULT false,
 created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS feed_thread ON feed_comments(post_id,id);
CREATE INDEX IF NOT EXISTS feed_parent ON feed_comments(parent);
CREATE TABLE IF NOT EXISTS feed_preferences (
 account_id bigint PRIMARY KEY, requests boolean NOT NULL DEFAULT true,
 interactions boolean NOT NULL DEFAULT true, invites boolean NOT NULL DEFAULT true,
 read_at timestamptz NOT NULL DEFAULT '-infinity'
);
CREATE TABLE IF NOT EXISTS feed_invites (
 invite text NOT NULL, sender uuid NOT NULL, recipient uuid NOT NULL,
 created_at timestamptz NOT NULL DEFAULT now(), PRIMARY KEY(recipient,invite)
);
CREATE TABLE IF NOT EXISTS feed_moderators(account_id bigint PRIMARY KEY);
CREATE TABLE IF NOT EXISTS feed_cases (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 kind text NOT NULL CHECK(kind IN ('post','profile','comment')),
 target text NOT NULL, reporter bigint NOT NULL, reason varchar(300) NOT NULL,
 created_at timestamptz NOT NULL DEFAULT now(),
 decision text CHECK(decision IN ('keep','hide')), reviewer bigint, reviewed_at timestamptz,
 UNIQUE(kind,target,reporter)
);
CREATE INDEX IF NOT EXISTS feed_pending ON feed_cases(id) WHERE decision IS NULL;
INSERT INTO feed_cases(kind,target,reporter,reason,created_at)
 SELECT 'post',post_id::text,reporter,'Conteúdo inadequado',created_at FROM feed_reports
 ON CONFLICT DO NOTHING;
