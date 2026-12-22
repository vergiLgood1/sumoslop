UPDATE ai_models
SET is_active = true, updated_at = now()
WHERE id IN ('gpt-4o-mini', 'deepseek-v4-flash', 'qwen3.7-flash');

UPDATE ai_models
SET is_active = false, updated_at = now()
WHERE id IN ('mimo-v2.6-flash:free', 'deepseek-v4.1-flash:free');

DELETE FROM ai_models m
WHERE m.id IN ('mimo-v2.6-flash:free', 'deepseek-v4.1-flash:free')
  AND NOT EXISTS (SELECT 1 FROM ai_usage u WHERE u.model_id = m.id);