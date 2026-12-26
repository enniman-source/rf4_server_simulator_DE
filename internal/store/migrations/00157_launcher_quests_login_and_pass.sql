-- Migration 00157: Launcher 5h-Spot-Finder-Pass, Casual-Wochen-Questreihe & 30-Tage-Login-Bonus.

CREATE TABLE IF NOT EXISTS launcher_spot_pass (
    uid         INTEGER NOT NULL,
    period      INTEGER NOT NULL,
    unlocked_ts REAL    NOT NULL DEFAULT 0,
    PRIMARY KEY(uid, period)
);

CREATE TABLE IF NOT EXISTS launcher_weekly_quests (
    uid        INTEGER NOT NULL,
    week_key   TEXT    NOT NULL,
    state_json TEXT    NOT NULL,
    updated_ts REAL    NOT NULL DEFAULT 0,
    PRIMARY KEY(uid, week_key)
);

CREATE TABLE IF NOT EXISTS launcher_login_bonus (
    uid            INTEGER PRIMARY KEY,
    day_count      INTEGER NOT NULL DEFAULT 0,
    last_claim_day TEXT    NOT NULL DEFAULT '',
    cycle          INTEGER NOT NULL DEFAULT 1,
    updated_ts     REAL    NOT NULL DEFAULT 0
);
