-- Migration 00162: Registriert die Tagesquest-Tabelle launcher_daily_quests im regulären Schema.

CREATE TABLE IF NOT EXISTS launcher_daily_quests (
    uid        INTEGER NOT NULL,
    day_key    TEXT    NOT NULL,
    state_json TEXT    NOT NULL,
    updated_ts REAL    NOT NULL DEFAULT 0,
    PRIMARY KEY(uid, day_key)
);
