-- 00159: Add bonus_millis column to happy_hour_state so Quest & Login-Bonus
-- Happy Hour grants stack cleanly without ever violating CHECK(used_millis >= 0).
ALTER TABLE happy_hour_state ADD COLUMN bonus_millis INTEGER NOT NULL DEFAULT 0 CHECK(bonus_millis >= 0);
