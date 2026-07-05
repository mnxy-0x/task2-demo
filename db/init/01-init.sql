-- Runs automatically by the official postgres image ONLY when the data
-- directory is empty (i.e. first boot on a brand-new volume). If you need
-- to re-run this later, you must remove the volume first (see below on
-- docker compose down -v).

-- Seed data
CREATE TABLE IF NOT EXISTS tasks (
    id          SERIAL PRIMARY KEY,
    title       VARCHAR(200) NOT NULL,
    description TEXT,
    status      VARCHAR(20) NOT NULL DEFAULT 'pending',  -- pending | in_progress | done
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Seed rows so the API has real data to read from day one — themed
-- around this very project, so the demo data doubles as a checklist.
INSERT INTO tasks (title, description, status) VALUES
    ('Set up Docker networks',        'Create isolated networks for each layer',        'done'),
    ('Configure Postgres volume',     'Persist DB data across container restarts',      'in_progress'),
    ('Build Go REST API',             'Implement CRUD endpoints for tasks',             'pending'),
    ('Write Nginx reverse proxy config', 'Route / to frontend and /api to backend',     'pending'),
    ('Add Prometheus + Grafana',      'Monitor container and API metrics',              'pending');