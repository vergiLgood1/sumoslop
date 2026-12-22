ALTER TABLE ai_models
  ADD COLUMN supports_vision boolean NOT NULL DEFAULT false;

UPDATE ai_models SET supports_vision = true WHERE id = 'gpt-4o-mini';

CREATE TABLE ai_attachments (
  id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id      uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  filename     text NOT NULL,
  mime_type    text NOT NULL,
  kind         text NOT NULL CHECK (kind IN ('text', 'pdf', 'image')),
  size_bytes   integer NOT NULL CHECK (size_bytes > 0),
  content      bytea,
  text_content text,
  created_at   timestamptz NOT NULL DEFAULT now(),
  expires_at   timestamptz NOT NULL
);

CREATE INDEX ai_attachments_user_expires_idx ON ai_attachments(user_id, expires_at);
