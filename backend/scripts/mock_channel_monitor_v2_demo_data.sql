-- Channel Monitor V2 demo seed data (local dev database only).
--
-- Idempotent: removes previous mock-usage-* / mock-err-* rows and re-inserts fresh
-- rows relative to now(), spread across the 90m / 24h / 7d / 30d UI windows.
-- Target: group 1 (anthropic), user 1, api_key 1, account 1, models in config allow-list.
--   claude-sonnet-4-5 -> healthy (cache ~0.86, TTFT ~1.5s, low errors)
--   claude-haiku-4-5  -> healthy (cache ~0.93, TTFT ~0.8s)
--   claude-opus-4-5   -> warning (cache ~0.68, TTFT ~6.7s, higher error rate)
--
-- After inserting, the V2 aggregator only auto-recomputes the trailing 10 minutes.
-- For historical rows to appear, run a one-off RecomputeRange(now-31d, now) (e.g. a
-- temporary Go helper calling repository.NewChannelMonitorV2Repository(db).RecomputeRange).
BEGIN;

DELETE FROM ops_error_logs WHERE request_id LIKE 'mock-err-%';
DELETE FROM usage_logs WHERE request_id LIKE 'mock-usage-%';

-- ---------------------------------------------------------------------------
-- Successful usage rows spread across 90m / 24h / 7d / 30d windows
-- ---------------------------------------------------------------------------
WITH slots AS (
  SELECT gs AS ts, 4 AS per_slot
  FROM generate_series(now() - interval '88 minutes', now() - interval '1 minute', interval '2 minutes') gs
  UNION ALL
  SELECT gs, 2
  FROM generate_series(now() - interval '23 hours', now() - interval '2 hours', interval '15 minutes') gs
  UNION ALL
  SELECT gs, 1
  FROM generate_series(now() - interval '6 days 23 hours', now() - interval '25 hours', interval '2 hours') gs
  UNION ALL
  SELECT gs, 1
  FROM generate_series(now() - interval '29 days', now() - interval '8 days', interval '8 hours') gs
),
expanded AS (
  SELECT
    ts + (i * interval '9 seconds') + (random() * interval '4 seconds') AS created_at,
    to_char(ts, 'YYYYMMDDHH24MI') || '-' || i AS slot_key
  FROM slots
  CROSS JOIN LATERAL generate_series(1, per_slot) AS i
),
picked AS (
  SELECT
    created_at,
    slot_key,
    CASE
      WHEN r < 0.75 THEN 'claude-sonnet-4-5'
      WHEN r < 0.85 THEN 'claude-haiku-4-5'
      ELSE 'claude-opus-4-5'
    END AS model
  FROM (SELECT created_at, slot_key, random() AS r FROM expanded) s
),
params AS (
  SELECT * FROM (VALUES
    ('claude-sonnet-4-5', 0.86::float8, 1400::float8, 4200::float8),
    ('claude-haiku-4-5',  0.92::float8,  750::float8, 2400::float8),
    ('claude-opus-4-5',   0.68::float8, 6200::float8, 12000::float8)
  ) AS t(model, cache_rate, ttft_base, dur_base)
),
calc AS (
  SELECT
    p.created_at,
    p.slot_key,
    p.model,
    (2500 + floor(random() * 15000))::int AS input_tokens,
    (180 + floor(random() * 1200))::int AS output_tokens,
    pr.cache_rate,
    pr.ttft_base,
    pr.dur_base,
    random() AS r_tok,
    random() AS r_ttft,
    random() AS r_dur,
    random() AS r_cost
  FROM picked p
  JOIN params pr ON pr.model = p.model
),
metrics AS (
  SELECT
    created_at,
    slot_key,
    model,
    input_tokens,
    output_tokens,
    -- cache_rate = cache_read / (input + cache_creation + cache_read);
    -- solve cache_read from the target rate so the displayed ratio matches intent.
    floor(
      LEAST(0.97, GREATEST(0.25, cache_rate + (r_tok - 0.5) * 0.08))
      * (input_tokens + floor(input_tokens * (0.04 + r_tok * 0.06)))
      / (1 - LEAST(0.97, GREATEST(0.25, cache_rate + (r_tok - 0.5) * 0.08)))
    )::int AS cache_read_tokens,
    GREATEST(0, floor(input_tokens * (0.04 + r_tok * 0.06)))::int AS cache_creation_tokens,
    GREATEST(120, floor(ttft_base * (0.65 + r_ttft * 0.8)))::int AS first_token_ms,
    GREATEST(400, floor(dur_base * (0.7 + r_dur * 0.7)))::int AS duration_ms,
    round((0.004 + r_cost * 0.06)::numeric, 6) AS actual_cost
  FROM calc
)
INSERT INTO usage_logs (
  user_id, api_key_id, account_id, group_id, request_id,
  model, requested_model, upstream_model,
  input_tokens, output_tokens, cache_creation_tokens, cache_read_tokens,
  input_cost, output_cost, cache_creation_cost, cache_read_cost,
  total_cost, actual_cost,
  stream, duration_ms, first_token_ms, created_at,
  request_type, billing_type, rate_multiplier
)
SELECT
  1, 1, 1, 1, 'mock-usage-' || slot_key,
  model, model, model,
  input_tokens, output_tokens, cache_creation_tokens, cache_read_tokens,
  round(actual_cost * 0.35, 10), round(actual_cost * 0.25, 10),
  round(actual_cost * 0.15, 10), round(actual_cost * 0.25, 10),
  actual_cost, actual_cost,
  true, duration_ms, first_token_ms, created_at,
  0, 0, 1
FROM metrics;

-- ---------------------------------------------------------------------------
-- Failed requests (ops_error_logs) so availability / error taxonomy / detail list have data
-- ---------------------------------------------------------------------------
WITH err_slots AS (
  SELECT gs AS ts FROM generate_series(now() - interval '86 minutes', now() - interval '2 minutes', interval '30 minutes') gs
  UNION ALL
  SELECT gs FROM generate_series(now() - interval '23 hours', now() - interval '3 hours', interval '3 hours') gs
  UNION ALL
  SELECT gs FROM generate_series(now() - interval '6 days 22 hours', now() - interval '26 hours', interval '24 hours') gs
  UNION ALL
  SELECT gs FROM generate_series(now() - interval '28 days', now() - interval '9 days', interval '72 hours') gs
),
err_base AS (
  SELECT
    ts + (random() * interval '45 seconds') AS created_at,
    to_char(ts, 'YYYYMMDDHH24MI') AS slot_key,
    random() AS r_model,
    random() AS r_status
  FROM err_slots
),
err_picked AS (
  SELECT
    created_at,
    slot_key,
    CASE
      WHEN r_model < 0.55 THEN 'claude-opus-4-5'
      WHEN r_model < 0.95 THEN 'claude-sonnet-4-5'
      ELSE 'claude-haiku-4-5'
    END AS model,
    r_status
  FROM err_base
),
err_status AS (
  SELECT
    created_at,
    slot_key,
    model,
    CASE
      WHEN model = 'claude-opus-4-5' THEN
        CASE WHEN r_status < 0.35 THEN 500 WHEN r_status < 0.65 THEN 429 WHEN r_status < 0.80 THEN 504
             WHEN r_status < 0.90 THEN 503 ELSE 400 END
      WHEN model = 'claude-sonnet-4-5' THEN
        CASE WHEN r_status < 0.35 THEN 429 WHEN r_status < 0.60 THEN 500 WHEN r_status < 0.80 THEN 401
             WHEN r_status < 0.90 THEN 404 ELSE 504 END
      ELSE
        CASE WHEN r_status < 0.50 THEN 429 ELSE 504 END
    END AS status_code
  FROM err_picked
)
INSERT INTO ops_error_logs (
  request_id, user_id, api_key_id, account_id, group_id,
  platform, model, requested_model, upstream_model,
  request_path, stream, error_phase, error_type, severity,
  status_code, upstream_status_code, error_owner, error_source,
  error_message, duration_ms, time_to_first_token_ms,
  upstream_errors, is_retryable, is_count_tokens, created_at
)
SELECT
  'mock-err-' || slot_key,
  1, 1, 1, 1,
  'anthropic', model, model, model,
  '/v1/messages', true,
  CASE WHEN status_code = 400 THEN 'gateway' ELSE 'upstream' END,
  CASE status_code
    WHEN 429 THEN 'rate_limit'
    WHEN 500 THEN 'api_error'
    WHEN 503 THEN 'api_error'
    WHEN 504 THEN 'timeout'
    WHEN 401 THEN 'authentication'
    WHEN 404 THEN 'not_found'
    ELSE 'invalid_request'
  END,
  CASE WHEN status_code >= 500 THEN 'P1' ELSE 'P2' END,
  status_code,
  CASE WHEN status_code IN (400, 401, 404) THEN NULL ELSE status_code END,
  CASE WHEN status_code IN (400, 401, 404) THEN 'client' ELSE 'provider' END,
  CASE WHEN status_code = 400 THEN 'gateway' ELSE 'upstream' END,
  CASE status_code
    WHEN 429 THEN 'rate limit exceeded for model ' || model
    WHEN 500 THEN 'upstream api_error: internal server error'
    WHEN 503 THEN 'upstream service unavailable'
    WHEN 504 THEN 'upstream timeout while reading response'
    WHEN 401 THEN 'unauthorized: invalid api key'
    WHEN 404 THEN 'model not found: ' || model
    ELSE 'invalid request: missing required parameter'
  END,
  CASE WHEN status_code >= 500 THEN 2500 + floor(random() * 15000)::int ELSE 200 + floor(random() * 800)::int END,
  NULL,
  CASE WHEN status_code IN (500, 503) THEN jsonb_build_array(jsonb_build_object('status', status_code, 'message', 'upstream error')) ELSE NULL END,
  status_code IN (429, 500, 503, 504),
  false,
  created_at
FROM err_status;

COMMIT;

SELECT 'usage_rows' AS metric, count(*)::text AS value FROM usage_logs WHERE request_id LIKE 'mock-usage-%'
UNION ALL
SELECT 'error_rows', count(*)::text FROM ops_error_logs WHERE request_id LIKE 'mock-err-%';
