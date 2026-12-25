-- Migration 00153: Authentic live-baitfish predator balance.
-- 1. Lower Windenbach (惟有诺克河) Volga Zander / Steinschill (barsch) weight slightly
--    from 11 -> 8 so live-baitfish sessions mix cleanly with Zander, Perch, Chub, Asp,
--    Pike, Burbot, and Catfish instead of 60%+ Steinschill.
-- 2. Give Chub (e.chub) realistic moderate fish-prey diet weight (0.20 -> 0.55) so big chub
--    show up naturally as secondary live-baitfish catches on bleak/gudgeon.
-- 3. Record live-baitfish preferences (c_bleak_lf / gudgeon_lf) for Asp, Chub, Orfe, and Belorybitsa.

UPDATE fish_weight_override
   SET weight = 8
 WHERE loc = '惟有诺克河' AND fish_key = 'barsch'
   AND (updated_by IN ('', 'seed', 'admin', 'sharedfix', 'rebuild_final', 'fish_config_all_geo_20261217')
        OR updated_by LIKE 'fish_config%' OR updated_by LIKE 'vd_%' OR updated_by LIKE 'pref_%' OR updated_by LIKE 'missing_fishpaint%')
   AND weight <> 8;

UPDATE fish_paint
   SET weight = 8
 WHERE loc = '惟有诺克河' AND fish_key = 'barsch'
   AND (updated_by IN ('', 'seed', 'admin', 'sharedfix', 'rebuild_final', 'fish_config_all_geo_20261217')
        OR updated_by LIKE 'fish_config%' OR updated_by LIKE 'vd_%' OR updated_by LIKE 'pref_%' OR updated_by LIKE 'missing_fishpaint%')
   AND weight <> 8;

UPDATE brush_weight_preset
   SET weight = 8
 WHERE loc = '惟有诺克河' AND fish_key = 'barsch'
   AND weight <> 8
   AND EXISTS (
       SELECT 1 FROM fish_paint p
        WHERE p.loc = brush_weight_preset.loc AND p.fish_key = brush_weight_preset.fish_key
          AND (p.updated_by IN ('', 'seed', 'admin', 'sharedfix', 'rebuild_final', 'fish_config_all_geo_20261217')
               OR p.updated_by LIKE 'fish_config%' OR p.updated_by LIKE 'vd_%' OR p.updated_by LIKE 'pref_%' OR p.updated_by LIKE 'missing_fishpaint%')
   );

UPDATE fish_ecology
   SET diet_json = json_set(diet_json, '$.fish', 0.55)
 WHERE fish_key = 'e.chub' AND json_valid(diet_json);

INSERT INTO rf4stat_bait_fish_pref(bait_id, fish_key, tier, evidence) VALUES
  ('c_bleak_lf', 'asp', 3, 450),
  ('gudgeon_lf', 'asp', 2, 180),
  ('c_bleak_lf', 'e.chub', 2, 160),
  ('gudgeon_lf', 'e.chub', 2, 180),
  ('c_bleak_lf', 's.orfe', 2, 120),
  ('gudgeon_lf', 's.orfe', 2, 120),
  ('c_bleak_lf', 'wfish', 3, 500),
  ('gudgeon_lf', 'wfish', 2, 220)
ON CONFLICT(bait_id, fish_key) DO UPDATE SET
  tier = MAX(rf4stat_bait_fish_pref.tier, excluded.tier),
  evidence = MAX(rf4stat_bait_fish_pref.evidence, excluded.evidence);
