-- Migration 00156: Launcher Angelpunkte-System, 5h-Spot-Freischaltungen & Fangbuch-Koordinaten.

ALTER TABLE catch_log ADD COLUMN stand_x REAL NOT NULL DEFAULT 0;
ALTER TABLE catch_log ADD COLUMN stand_z REAL NOT NULL DEFAULT 0;

CREATE TABLE IF NOT EXISTS launcher_points (
    uid                   INTEGER PRIMARY KEY,
    balance               INTEGER NOT NULL DEFAULT 0,
    last_counted_catch_id INTEGER NOT NULL DEFAULT 0,
    updated_ts            REAL    NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS launcher_point_ledger (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    uid        INTEGER NOT NULL,
    delta      INTEGER NOT NULL,
    reason     TEXT    NOT NULL,
    created_ts REAL    NOT NULL DEFAULT 0
);

CREATE INDEX IF NOT EXISTS idx_launcher_point_ledger_uid_id
    ON launcher_point_ledger(uid, id DESC);

CREATE TABLE IF NOT EXISTS launcher_spot_unlocks (
    uid         INTEGER NOT NULL,
    loc         TEXT    NOT NULL,
    fish_key    TEXT    NOT NULL,
    period      INTEGER NOT NULL,
    unlocked_ts REAL    NOT NULL DEFAULT 0,
    PRIMARY KEY(uid, loc, fish_key, period)
);
