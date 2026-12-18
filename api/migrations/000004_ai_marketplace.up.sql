CREATE TABLE ai_models (
  id                  text PRIMARY KEY,
  display_name        text NOT NULL,
  description         text NOT NULL DEFAULT '',
  upstream_model      text NOT NULL,
  context_window      integer NOT NULL CHECK (context_window > 0),
  max_output_tokens   integer NOT NULL CHECK (max_output_tokens > 0),
  input_price_per_1m  bigint NOT NULL CHECK (input_price_per_1m >= 0),
  output_price_per_1m bigint NOT NULL CHECK (output_price_per_1m >= 0),
  is_active           boolean NOT NULL DEFAULT true,
  created_at          timestamptz NOT NULL DEFAULT now(),
  updated_at          timestamptz NOT NULL DEFAULT now()
);

INSERT INTO ai_models (
  id, display_name, description, upstream_model, context_window, max_output_tokens,
  input_price_per_1m, output_price_per_1m, is_active
) VALUES
  ('gpt-4o-mini', 'GPT-4o mini', 'Model cepat dan hemat untuk chat umum.',
   'gpt-4o-mini', 128000, 16384, 2000, 8000, true),
  ('deepseek-v4-flash', 'DeepSeek V4 Flash', 'Model hemat untuk tugas harian.',
   'deepseek-v4-flash', 128000, 8192, 1000, 4000, true),
  ('qwen3.7-flash', 'Qwen 3.7 Flash', 'Model ringan untuk percakapan umum.',
   'qwen3.7-flash', 64000, 8192, 800, 3200, true)
ON CONFLICT (id) DO NOTHING;

CREATE TABLE ai_api_keys (
  id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id      uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  name         text NOT NULL,
  key_hash     bytea NOT NULL UNIQUE,
  key_hint     text NOT NULL,
  last_used_at timestamptz,
  revoked_at   timestamptz,
  created_at   timestamptz NOT NULL DEFAULT now(),
  updated_at   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX ai_api_keys_user_id_created_at_idx ON ai_api_keys(user_id, created_at DESC);

CREATE TABLE ai_usage (
  id               uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id          uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  api_key_id       uuid REFERENCES ai_api_keys(id) ON DELETE SET NULL,
  model_id         text NOT NULL REFERENCES ai_models(id),
  channel          text NOT NULL CHECK (channel IN ('playground', 'api')),
  status           text NOT NULL CHECK (status IN ('pending', 'succeeded', 'failed')),
  reserved_cost    bigint NOT NULL CHECK (reserved_cost >= 0),
  cost             bigint NOT NULL DEFAULT 0 CHECK (cost >= 0),
  prompt_tokens    integer NOT NULL DEFAULT 0 CHECK (prompt_tokens >= 0),
  completion_tokens integer NOT NULL DEFAULT 0 CHECK (completion_tokens >= 0),
  failure_code     text,
  idempotency_key  text,
  created_at       timestamptz NOT NULL DEFAULT now(),
  completed_at     timestamptz
);
CREATE INDEX ai_usage_user_id_created_at_idx ON ai_usage(user_id, created_at DESC);
CREATE INDEX ai_usage_pending_idx ON ai_usage(user_id, created_at) WHERE status = 'pending';
CREATE UNIQUE INDEX ai_usage_idempotency_idx ON ai_usage(user_id, idempotency_key)
  WHERE idempotency_key IS NOT NULL;
