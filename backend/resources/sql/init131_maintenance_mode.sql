-- Maintenance mode (openspec/specs/maintenance-mode): an admin keeps the players out for a while to
-- clean up data and give its space back to the disk.
--
-- maintenance_windows: one row per maintenance. It is active while ended_at is NULL and either
-- ends_at is still to come or a task is running (common.GetMaintenanceState), so it ends on time
-- with no process alive. ended_at and end_reason are stamped afterwards, for the history. The
-- partial unique index allows one open window at a time.
--
-- maintenance_tasks: the cleanups and compactions queued in a window, run one at a time by the
-- engine (engine.RunMaintenanceTasks).
--
-- maintenance_skipped_jobs: the daily and weekly engine jobs that fired during a maintenance and run
-- once it is over.
--
-- storage_samples: the database's size once a day, for its growth in the admin panel.
--
-- Re-runnable, and takes no blocking lock once applied: CREATE TABLE IF NOT EXISTS, and each index
-- only while to_regclass does not find it (see init120).

CREATE TABLE IF NOT EXISTS maintenance_windows (
    window_id  bigserial   PRIMARY KEY,
    started_at timestamptz NOT NULL DEFAULT now(),
    ends_at    timestamptz NOT NULL,
    ended_at   timestamptz,
    end_reason text        CHECK (end_reason IN ('expired', 'admin')),
    started_by bigint      REFERENCES users(user_id) ON DELETE SET NULL
);

CREATE TABLE IF NOT EXISTS maintenance_tasks (
    task_id          bigserial   PRIMARY KEY,
    window_id        bigint      NOT NULL REFERENCES maintenance_windows(window_id) ON DELETE CASCADE,
    kind             text        NOT NULL CHECK (kind IN ('cleanup', 'compact')),
    params           jsonb       NOT NULL,
    status           text        NOT NULL DEFAULT 'queued'
        CHECK (status IN ('queued', 'running', 'done', 'failed', 'cancelled')),
    progress         jsonb       NOT NULL DEFAULT '{}',
    error            text,
    attempts         int         NOT NULL DEFAULT 0,
    cancel_requested boolean     NOT NULL DEFAULT false,
    created_at       timestamptz NOT NULL DEFAULT now(),
    started_at       timestamptz,
    finished_at      timestamptz
);

CREATE TABLE IF NOT EXISTS maintenance_skipped_jobs (
    job_name   text        PRIMARY KEY,
    skipped_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS storage_samples (
    day            date   PRIMARY KEY,
    database_bytes bigint NOT NULL,
    instants_bytes bigint NOT NULL
);

DO $$
BEGIN
    IF to_regclass('maintenance_windows_one_open') IS NULL THEN
        CREATE UNIQUE INDEX maintenance_windows_one_open ON maintenance_windows ((true)) WHERE ended_at IS NULL;
    END IF;
    IF to_regclass('maintenance_tasks_window') IS NULL THEN
        CREATE INDEX maintenance_tasks_window ON maintenance_tasks (window_id, task_id);
    END IF;
END
$$;
