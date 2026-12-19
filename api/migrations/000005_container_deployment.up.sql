CREATE TABLE container_templates (
  id                 text PRIMARY KEY,
  display_name       text NOT NULL,
  description        text NOT NULL DEFAULT '',
  image              text NOT NULL,
  container_port     integer CHECK (container_port IS NULL OR container_port > 0),
  command            jsonb NOT NULL DEFAULT '[]'::jsonb,
  default_cpu_millis integer NOT NULL CHECK (default_cpu_millis >= 250),
  default_memory_mb  integer NOT NULL CHECK (default_memory_mb >= 128),
  is_active          boolean NOT NULL DEFAULT true,
  created_at         timestamptz NOT NULL DEFAULT now(),
  updated_at         timestamptz NOT NULL DEFAULT now()
);

INSERT INTO container_templates (
  id, display_name, description, image, container_port, command,
  default_cpu_millis, default_memory_mb, is_active
) VALUES
  ('nginx', 'Nginx Web Server', 'Web server Nginx ringan untuk situs statis dan reverse proxy.',
   'nginx:1.27-alpine', 80, '[]'::jsonb, 250, 128, true),
  ('redis', 'Redis Cache', 'Cache in-memory Redis untuk aplikasi.',
   'redis:7-alpine', 6379, '[]'::jsonb, 250, 128, true),
  ('worker', 'Alpine Worker', 'Container worker Alpine yang berjalan di background tanpa port.',
   'alpine:3.20', NULL, '["sh","-c","while true; do sleep 3600; done"]'::jsonb, 250, 128, true)
ON CONFLICT (id) DO NOTHING;

CREATE TABLE containers (
  id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id        uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  template_id    text NOT NULL REFERENCES container_templates(id),
  name           text NOT NULL,
  container_id   text UNIQUE,
  status         text NOT NULL CHECK (status IN ('creating', 'running', 'stopped', 'failed')),
  failure_code   text,
  cpu_millis     integer NOT NULL CHECK (cpu_millis BETWEEN 250 AND 2000),
  memory_mb      integer NOT NULL CHECK (memory_mb BETWEEN 128 AND 2048),
  container_port integer CHECK (container_port IS NULL OR container_port > 0),
  host_port      integer CHECK (host_port IS NULL OR host_port > 0),
  started_at     timestamptz,
  stopped_at     timestamptz,
  created_at     timestamptz NOT NULL DEFAULT now(),
  updated_at     timestamptz NOT NULL DEFAULT now(),
  UNIQUE (user_id, name)
);

CREATE INDEX containers_user_id_created_at_idx ON containers(user_id, created_at DESC);
