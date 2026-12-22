-- Seed the TokenHarbor models used by the demo deployment.
-- Public IDs are stable; upstream_model can differ when an OpenAI-compatible
-- provider uses another name.
INSERT INTO ai_models (
  id, display_name, description, upstream_model, context_window, max_output_tokens,
  input_price_per_1m, output_price_per_1m, supports_vision, is_active
) VALUES
  ('mimo-v2.6-flash:free', 'MiMo v2.6 Flash', 'Model cepat dan hemat untuk chat umum.',
   'mimo-v2.6-flash:free', 128000, 8192, 1000, 4000, false, true),
  ('deepseek-v4.1-flash:free', 'DeepSeek V4.1 Flash', 'Model hemat untuk tugas harian.',
   'deepseek-v4.1-flash:free', 128000, 8192, 1000, 4000, false, true)
ON CONFLICT (id) DO UPDATE SET
  display_name = EXCLUDED.display_name,
  description = EXCLUDED.description,
  upstream_model = EXCLUDED.upstream_model,
  context_window = EXCLUDED.context_window,
  max_output_tokens = EXCLUDED.max_output_tokens,
  input_price_per_1m = EXCLUDED.input_price_per_1m,
  output_price_per_1m = EXCLUDED.output_price_per_1m,
  supports_vision = EXCLUDED.supports_vision,
  is_active = true,
  updated_at = now();

-- Keep old rows for usage history, but hide models the current upstream cannot serve.
UPDATE ai_models
SET is_active = false, updated_at = now()
WHERE id IN ('gpt-4o-mini', 'deepseek-v4-flash', 'qwen3.7-flash');