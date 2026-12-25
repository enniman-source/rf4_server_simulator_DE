-- Etappe 1: Global salmonid diet & depth-layer calibration + Belaya River roster balance.
-- Guarded on exact v5 baseline values / auto-seeded updated_by so custom admin edits stay safe.

-- 1. Fix broken plant:1 / lure:0.61 diets on 5 Yama Pacific salmonids -> authentic lure-predator salmon diet.
UPDATE fish_ecology
   SET diet_json = '{"crustacean":0.9,"fish":1.65,"lure":2.02,"worm":1.55}'
 WHERE fish_key IN ('chavycha', 'keta', 'nerka', 'onkor_m', 'onkor_mg')
   AND profile_version = 5
   AND diet_json LIKE '%"plant":1%';

-- 2. Calibrate salmonid water layers:
-- 2a. Deep-water char (Lake Trout, Ludoga & Kriazh Char): deep edges & near-bottom (0.48 - 0.98)
UPDATE fish_ecology
   SET layer_min = 0.48, layer_pref = 0.78, layer_max = 0.98
 WHERE fish_key IN ('salvel_l', 'palia_lud', 'palia_kr')
   AND profile_version = 5
   AND layer_min = 0.3 AND layer_pref = 0.365 AND layer_max = 0.56;

-- 2b. Whitefish / Coregonus (Ladoga, Kuori, Volkhov, Valaam, Vuoksa, Black, Peled-sig, Ripus):
--     mid-deep to near-bottom (0.40 - 0.96) so bottom rigs & deep jigging/wacky work authentically.
UPDATE fish_ecology
   SET layer_min = 0.40, layer_pref = 0.76, layer_max = 0.96
 WHERE fish_key IN ('sig', 'sig_black', 'sig_ludoga', 'sig_o_l', 'sig_valaam', 'sig_vouksa')
   AND profile_version = 5
   AND layer_min = 0.3 AND layer_pref = 0.38 AND layer_max = 0.62;

UPDATE fish_ecology
   SET layer_min = 0.40, layer_pref = 0.74, layer_max = 0.96
 WHERE fish_key = 'sig_kuor' AND profile_version = 5
   AND layer_min = 0.22 AND layer_pref = 0.34 AND layer_max = 0.62;

UPDATE fish_ecology
   SET layer_min = 0.40, layer_pref = 0.76, layer_max = 0.96
 WHERE fish_key = 'sig_ostr' AND profile_version = 5
   AND layer_min = 0.3 AND layer_pref = 0.405 AND layer_max = 0.72;

UPDATE fish_ecology
   SET layer_min = 0.35, layer_pref = 0.68, layer_max = 0.92
 WHERE fish_key = 'sig_p' AND profile_version = 5
   AND layer_min = 0.22 AND layer_pref = 0.34 AND layer_max = 0.45;

UPDATE fish_ecology
   SET layer_min = 0.40, layer_pref = 0.74, layer_max = 0.96
 WHERE fish_key = 'sv_sig' AND profile_version = 5
   AND layer_min = 0.265 AND layer_pref = 0.32 AND layer_max = 0.485;

UPDATE fish_ecology
   SET layer_min = 0.38, layer_pref = 0.72, layer_max = 0.95
 WHERE fish_key = 'ripus' AND profile_version = 5
   AND layer_min = 0.3 AND layer_pref = 0.54 AND layer_max = 0.62;

-- 2c. Pacific salmon at Yama (Chinook, Chum, Masu): upper-to-mid water (0.10 - 0.58) for spinners/cranks/topwater.
UPDATE fish_ecology
   SET layer_min = 0.10, layer_pref = 0.34, layer_max = 0.58
 WHERE fish_key = 'chavycha' AND profile_version = 5
   AND layer_min = 0.2363 AND layer_pref = 0.6163 AND layer_max = 0.6363;

UPDATE fish_ecology
   SET layer_min = 0.10, layer_pref = 0.34, layer_max = 0.58
 WHERE fish_key = 'keta' AND profile_version = 5
   AND layer_min = 0.35 AND layer_pref = 0.6285 AND layer_max = 0.7685;

UPDATE fish_ecology
   SET layer_min = 0.10, layer_pref = 0.34, layer_max = 0.58
 WHERE fish_key = 'onkor_m' AND profile_version = 5
   AND layer_min = 0.3382 AND layer_pref = 0.5982 AND layer_max = 0.7382;

UPDATE fish_ecology
   SET layer_min = 0.10, layer_pref = 0.34, layer_max = 0.58
 WHERE fish_key = 'onkor_mg' AND profile_version = 5
   AND layer_min = 0.3461 AND layer_pref = 0.6061 AND layer_max = 0.7461;

-- 2d. Atlantic / Ladoga / Caspian / Black Sea salmon: upper-to-mid trolling & river band (0.12 - 0.65).
UPDATE fish_ecology
   SET layer_min = 0.12, layer_pref = 0.38, layer_max = 0.65
 WHERE fish_key IN ('a_salmon', 'l_salmon', 'k_salmon', 'bs_salmon')
   AND profile_version = 5
   AND layer_min = 0.3 AND layer_pref = 0.54 AND layer_max = 0.62;

-- 3. Belaya River (白河) salmonid-river roster balance:
--    Elevate signature brown trout, grayling, and taimen; trim over-dominant panfish/carp.
UPDATE fish_weight_override SET weight = 34 WHERE loc = '白河' AND fish_key = 'riv_brown_trout' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 34;
UPDATE fish_paint           SET weight = 34 WHERE loc = '白河' AND fish_key = 'riv_brown_trout' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 34;
UPDATE brush_weight_preset  SET weight = 34 WHERE loc = '白河' AND fish_key = 'riv_brown_trout' AND weight < 34 AND EXISTS (SELECT 1 FROM fish_paint p WHERE p.loc = brush_weight_preset.loc AND p.fish_key = brush_weight_preset.fish_key AND p.updated_by IN ('fish_config_all_geo_20261217', 'admin'));

UPDATE fish_weight_override SET weight = 32 WHERE loc = '白河' AND fish_key = 'a_grayling' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 32;
UPDATE fish_paint           SET weight = 32 WHERE loc = '白河' AND fish_key = 'a_grayling' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 32;
UPDATE brush_weight_preset  SET weight = 32 WHERE loc = '白河' AND fish_key = 'a_grayling' AND weight < 32 AND EXISTS (SELECT 1 FROM fish_paint p WHERE p.loc = brush_weight_preset.loc AND p.fish_key = brush_weight_preset.fish_key AND p.updated_by IN ('fish_config_all_geo_20261217', 'admin'));

UPDATE fish_weight_override SET weight = 26 WHERE loc = '白河' AND fish_key = 'zs_grayling' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 26;
UPDATE fish_paint           SET weight = 26 WHERE loc = '白河' AND fish_key = 'zs_grayling' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 26;
UPDATE brush_weight_preset  SET weight = 26 WHERE loc = '白河' AND fish_key = 'zs_grayling' AND weight < 26 AND EXISTS (SELECT 1 FROM fish_paint p WHERE p.loc = brush_weight_preset.loc AND p.fish_key = brush_weight_preset.fish_key AND p.updated_by IN ('fish_config_all_geo_20261217', 'admin'));

UPDATE fish_weight_override SET weight = 24 WHERE loc = '白河' AND fish_key = 'sig_p' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 24;
UPDATE fish_paint           SET weight = 24 WHERE loc = '白河' AND fish_key = 'sig_p' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 24;
UPDATE brush_weight_preset  SET weight = 24 WHERE loc = '白河' AND fish_key = 'sig_p' AND weight < 24 AND EXISTS (SELECT 1 FROM fish_paint p WHERE p.loc = brush_weight_preset.loc AND p.fish_key = brush_weight_preset.fish_key AND p.updated_by IN ('fish_config_all_geo_20261217', 'admin'));

UPDATE fish_weight_override SET weight = 22 WHERE loc = '白河' AND fish_key = 'taimen' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 22;
UPDATE fish_paint           SET weight = 22 WHERE loc = '白河' AND fish_key = 'taimen' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 22;
UPDATE brush_weight_preset  SET weight = 22 WHERE loc = '白河' AND fish_key = 'taimen' AND weight < 22 AND EXISTS (SELECT 1 FROM fish_paint p WHERE p.loc = brush_weight_preset.loc AND p.fish_key = brush_weight_preset.fish_key AND p.updated_by IN ('fish_config_all_geo_20261217', 'admin'));

UPDATE fish_weight_override SET weight = 28 WHERE loc = '白河' AND fish_key = 'dace' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight > 28;
UPDATE fish_paint           SET weight = 28 WHERE loc = '白河' AND fish_key = 'dace' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight > 28;
UPDATE brush_weight_preset  SET weight = 28 WHERE loc = '白河' AND fish_key = 'dace' AND weight > 28 AND EXISTS (SELECT 1 FROM fish_paint p WHERE p.loc = brush_weight_preset.loc AND p.fish_key = brush_weight_preset.fish_key AND p.updated_by IN ('fish_config_all_geo_20261217', 'admin'));

UPDATE fish_weight_override SET weight = 26 WHERE loc = '白河' AND fish_key = 'e.chub' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight > 26;
UPDATE fish_paint           SET weight = 26 WHERE loc = '白河' AND fish_key = 'e.chub' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight > 26;
UPDATE brush_weight_preset  SET weight = 26 WHERE loc = '白河' AND fish_key = 'e.chub' AND weight > 26 AND EXISTS (SELECT 1 FROM fish_paint p WHERE p.loc = brush_weight_preset.loc AND p.fish_key = brush_weight_preset.fish_key AND p.updated_by IN ('fish_config_all_geo_20261217', 'admin'));

UPDATE fish_weight_override SET weight = 24 WHERE loc = '白河' AND fish_key = 'c_bleak' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight > 24;
UPDATE fish_paint           SET weight = 24 WHERE loc = '白河' AND fish_key = 'c_bleak' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight > 24;
UPDATE brush_weight_preset  SET weight = 24 WHERE loc = '白河' AND fish_key = 'c_bleak' AND weight > 24 AND EXISTS (SELECT 1 FROM fish_paint p WHERE p.loc = brush_weight_preset.loc AND p.fish_key = brush_weight_preset.fish_key AND p.updated_by IN ('fish_config_all_geo_20261217', 'admin'));

UPDATE fish_weight_override SET weight = 22 WHERE loc = '白河' AND fish_key IN ('asp', 'ruffe', 'e.pikeperch') AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight > 22;
UPDATE fish_paint           SET weight = 22 WHERE loc = '白河' AND fish_key IN ('asp', 'ruffe', 'e.pikeperch') AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight > 22;
UPDATE brush_weight_preset  SET weight = 22 WHERE loc = '白河' AND fish_key IN ('asp', 'ruffe', 'e.pikeperch') AND weight > 22 AND EXISTS (SELECT 1 FROM fish_paint p WHERE p.loc = brush_weight_preset.loc AND p.fish_key = brush_weight_preset.fish_key AND p.updated_by IN ('fish_config_all_geo_20261217', 'admin'));

UPDATE fish_weight_override SET weight = 14 WHERE loc = '白河' AND fish_key IN ('carp', 'c.carp', 'crucian') AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight > 14;
UPDATE fish_paint           SET weight = 14 WHERE loc = '白河' AND fish_key IN ('carp', 'c.carp', 'crucian') AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight > 14;
UPDATE brush_weight_preset  SET weight = 14 WHERE loc = '白河' AND fish_key IN ('carp', 'c.carp', 'crucian') AND weight > 14 AND EXISTS (SELECT 1 FROM fish_paint p WHERE p.loc = brush_weight_preset.loc AND p.fish_key = brush_weight_preset.fish_key AND p.updated_by IN ('fish_config_all_geo_20261217', 'admin'));
