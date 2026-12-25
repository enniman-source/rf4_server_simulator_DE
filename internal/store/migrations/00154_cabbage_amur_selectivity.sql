-- Migration 00154: Make cabbage leaf (cabbage) a true Grass/Black Carp (Amur) selective bait.
INSERT INTO rf4stat_bait_fish_pref(bait_id, fish_key, tier, evidence) VALUES
  ('cabbage', 'g_carp', 3, 500),
  ('cabbage', 'g_carp_albino', 3, 300),
  ('cabbage', 'b_carp', 2, 250)
ON CONFLICT(bait_id, fish_key) DO UPDATE SET
  tier = MAX(rf4stat_bait_fish_pref.tier, excluded.tier),
  evidence = MAX(rf4stat_bait_fish_pref.evidence, excluded.evidence);
