-- Calibrate freshwater vertical depth layers across all 17 freshwater waterbodies
-- for authentic float & bottom fishing. Each UPDATE matches exact built-in v5
-- baseline values so custom admin edits and synthetic test fixtures are preserved.

-- 1. Surface & shallow-water species (17–55 cm float sweet spot)
UPDATE fish_ecology SET layer_min = 0.00, layer_pref = 0.14, layer_max = 0.38
WHERE fish_key = 'frog' AND profile_version = 5
  AND layer_min = 0.425 AND layer_pref = 0.64 AND layer_max = 0.875;

UPDATE fish_ecology SET layer_min = 0.02, layer_pref = 0.18, layer_max = 0.42
WHERE fish_key = 'c_bleak' AND profile_version = 5
  AND layer_min = 0.405 AND layer_pref = 0.62 AND layer_max = 0.855;

UPDATE fish_ecology SET layer_min = 0.06, layer_pref = 0.24, layer_max = 0.50
WHERE fish_key = 'rudd' AND profile_version = 5
  AND layer_min = 0.315 AND layer_pref = 0.4275 AND layer_max = 0.765;

UPDATE fish_ecology SET layer_min = 0.08, layer_pref = 0.24, layer_max = 0.50
WHERE fish_key = 'shemaya' AND profile_version = 5
  AND layer_min = 0.4514 AND layer_pref = 0.6314 AND layer_max = 0.7714;

UPDATE fish_ecology SET layer_min = 0.08, layer_pref = 0.24, layer_max = 0.50
WHERE fish_key = 'shemaya_cha' AND profile_version = 5
  AND layer_min = 0.3 AND layer_pref = 0.38 AND layer_max = 0.62;

UPDATE fish_ecology SET layer_min = 0.08, layer_pref = 0.26, layer_max = 0.55
WHERE fish_key = 's_carp' AND profile_version = 5
  AND layer_min = 0.52 AND layer_pref = 0.78 AND layer_max = 0.96;

UPDATE fish_ecology SET layer_min = 0.12, layer_pref = 0.34, layer_max = 0.58
WHERE fish_key = 'golyan' AND profile_version = 5
  AND layer_min = 0.405 AND layer_pref = 0.62 AND layer_max = 0.855;

UPDATE fish_ecology SET layer_min = 0.12, layer_pref = 0.35, layer_max = 0.65
WHERE fish_key = 'stickleback_ninesp' AND profile_version = 5
  AND layer_min = 0.35 AND layer_pref = 0.6279 AND layer_max = 0.7779;

UPDATE fish_ecology SET layer_min = 0.12, layer_pref = 0.35, layer_max = 0.65
WHERE fish_key = 'stickleback_threesp' AND profile_version = 5
  AND layer_min = 0.4812 AND layer_pref = 0.6562 AND layer_max = 0.9312;

-- 2. Upper-mid & midwater float species (40–80 cm sweet spot)
UPDATE fish_ecology SET layer_min = 0.30, layer_pref = 0.62, layer_max = 0.95
WHERE fish_key = 'dace' AND profile_version = 5
  AND layer_min = 0.3 AND layer_pref = 0.38 AND layer_max = 0.62;

UPDATE fish_ecology SET layer_min = 0.15, layer_pref = 0.42, layer_max = 0.72
WHERE fish_key = 'syb_elets' AND profile_version = 5
  AND layer_min = 0.125 AND layer_pref = 0.34 AND layer_max = 0.575;

UPDATE fish_ecology SET layer_min = 0.15, layer_pref = 0.42, layer_max = 0.72
WHERE fish_key = 's.orfe' AND profile_version = 5
  AND layer_min = 0.175 AND layer_pref = 0.34 AND layer_max = 0.625;

UPDATE fish_ecology SET layer_min = 0.15, layer_pref = 0.42, layer_max = 0.75
WHERE fish_key = 'e.chub' AND profile_version = 5
  AND layer_min = 0.3 AND layer_pref = 0.405 AND layer_max = 0.72;

UPDATE fish_ecology SET layer_min = 0.30, layer_pref = 0.68, layer_max = 0.98
WHERE fish_key = 'c.roach' AND profile_version = 5
  AND layer_min = 0.535 AND layer_pref = 0.7866 AND layer_max = 0.985;

UPDATE fish_ecology SET layer_min = 0.30, layer_pref = 0.68, layer_max = 0.98
WHERE fish_key = 'taran' AND profile_version = 5
  AND layer_min = 0.535 AND layer_pref = 0.7986 AND layer_max = 0.985;

-- 3. Near-bottom river species (50–100% depth: near-bottom float + bottom rods)
UPDATE fish_ecology SET layer_min = 0.45, layer_pref = 0.80, layer_max = 1.00
WHERE fish_key = 'gudgeon' AND profile_version = 5
  AND layer_min = 0.55 AND layer_pref = 0.88 AND layer_max = 1.0;

UPDATE fish_ecology SET layer_min = 0.45, layer_pref = 0.80, layer_max = 1.00
WHERE fish_key = 'syb_gudgeon' AND profile_version = 5
  AND layer_min = 0.55 AND layer_pref = 0.85 AND layer_max = 1.0;
