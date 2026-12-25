-- Rebalance remaining freshwater roster outliers across Old Burg, Bear Lake,
-- Kuori Lake, Volkhov River, and Akhtuba River.
-- Guarded by updated_by IN ('fish_config_all_geo_20261217', 'admin') so custom
-- admin changes and pre-geo seeded test DBs remain protected.

-- 1. Old Burg Lake (旧奥斯特罗格湖): classic crucian/gibel/tench/bream/carp/eel/pike lake
UPDATE fish_weight_override SET weight = 18 WHERE loc = '旧奥斯特罗格湖' AND fish_key = 'e.chub' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight > 18;
UPDATE fish_paint SET weight = 18 WHERE loc = '旧奥斯特罗格湖' AND fish_key = 'e.chub' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight > 18;
UPDATE brush_weight_preset SET weight = 18 WHERE loc = '旧奥斯特罗格湖' AND fish_key = 'e.chub' AND weight > 18 AND EXISTS (SELECT 1 FROM fish_paint p WHERE p.loc = brush_weight_preset.loc AND p.fish_key = brush_weight_preset.fish_key AND p.updated_by IN ('fish_config_all_geo_20261217', 'admin'));

UPDATE fish_weight_override SET weight = 24 WHERE loc = '旧奥斯特罗格湖' AND fish_key = 'c_bleak' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight > 24;
UPDATE fish_paint SET weight = 24 WHERE loc = '旧奥斯特罗格湖' AND fish_key = 'c_bleak' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight > 24;
UPDATE brush_weight_preset SET weight = 24 WHERE loc = '旧奥斯特罗格湖' AND fish_key = 'c_bleak' AND weight > 24 AND EXISTS (SELECT 1 FROM fish_paint p WHERE p.loc = brush_weight_preset.loc AND p.fish_key = brush_weight_preset.fish_key AND p.updated_by IN ('fish_config_all_geo_20261217', 'admin'));

UPDATE fish_weight_override SET weight = 22 WHERE loc = '旧奥斯特罗格湖' AND fish_key = 'ruffe' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight > 22;
UPDATE fish_paint SET weight = 22 WHERE loc = '旧奥斯特罗格湖' AND fish_key = 'ruffe' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight > 22;
UPDATE brush_weight_preset SET weight = 22 WHERE loc = '旧奥斯特罗格湖' AND fish_key = 'ruffe' AND weight > 22 AND EXISTS (SELECT 1 FROM fish_paint p WHERE p.loc = brush_weight_preset.loc AND p.fish_key = brush_weight_preset.fish_key AND p.updated_by IN ('fish_config_all_geo_20261217', 'admin'));

UPDATE fish_weight_override SET weight = 14 WHERE loc = '旧奥斯特罗格湖' AND fish_key = 'a.sleeper' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight > 14;
UPDATE fish_paint SET weight = 14 WHERE loc = '旧奥斯特罗格湖' AND fish_key = 'a.sleeper' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight > 14;
UPDATE brush_weight_preset SET weight = 14 WHERE loc = '旧奥斯特罗格湖' AND fish_key = 'a.sleeper' AND weight > 14 AND EXISTS (SELECT 1 FROM fish_paint p WHERE p.loc = brush_weight_preset.loc AND p.fish_key = brush_weight_preset.fish_key AND p.updated_by IN ('fish_config_all_geo_20261217', 'admin'));

UPDATE fish_weight_override SET weight = 36 WHERE loc = '旧奥斯特罗格湖' AND fish_key IN ('c.carp', 'crucian') AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 36;
UPDATE fish_paint SET weight = 36 WHERE loc = '旧奥斯特罗格湖' AND fish_key IN ('c.carp', 'crucian') AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 36;
UPDATE brush_weight_preset SET weight = 36 WHERE loc = '旧奥斯特罗格湖' AND fish_key IN ('c.carp', 'crucian') AND weight < 36 AND EXISTS (SELECT 1 FROM fish_paint p WHERE p.loc = brush_weight_preset.loc AND p.fish_key = brush_weight_preset.fish_key AND p.updated_by IN ('fish_config_all_geo_20261217', 'admin'));

UPDATE fish_weight_override SET weight = 35 WHERE loc = '旧奥斯特罗格湖' AND fish_key = 'tench' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 35;
UPDATE fish_paint SET weight = 35 WHERE loc = '旧奥斯特罗格湖' AND fish_key = 'tench' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 35;
UPDATE brush_weight_preset SET weight = 35 WHERE loc = '旧奥斯特罗格湖' AND fish_key = 'tench' AND weight < 35 AND EXISTS (SELECT 1 FROM fish_paint p WHERE p.loc = brush_weight_preset.loc AND p.fish_key = brush_weight_preset.fish_key AND p.updated_by IN ('fish_config_all_geo_20261217', 'admin'));

UPDATE fish_weight_override SET weight = 8 WHERE loc = '旧奥斯特罗格湖' AND fish_key = 'eel' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 8;
UPDATE fish_paint SET weight = 8 WHERE loc = '旧奥斯特罗格湖' AND fish_key = 'eel' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 8;
UPDATE brush_weight_preset SET weight = 8 WHERE loc = '旧奥斯特罗格湖' AND fish_key = 'eel' AND weight < 8 AND EXISTS (SELECT 1 FROM fish_paint p WHERE p.loc = brush_weight_preset.loc AND p.fish_key = brush_weight_preset.fish_key AND p.updated_by IN ('fish_config_all_geo_20261217', 'admin'));

-- 2. Bear Lake (梅德韦杰湖): iconic carp/grass carp/barbel/tench lake
UPDATE fish_weight_override SET weight = 18 WHERE loc = '梅德韦杰湖' AND fish_key IN ('e.chub', 'ruffe', 's.bream') AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight > 18;
UPDATE fish_paint SET weight = 18 WHERE loc = '梅德韦杰湖' AND fish_key IN ('e.chub', 'ruffe', 's.bream') AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight > 18;
UPDATE brush_weight_preset SET weight = 18 WHERE loc = '梅德韦杰湖' AND fish_key IN ('e.chub', 'ruffe', 's.bream') AND weight > 18 AND EXISTS (SELECT 1 FROM fish_paint p WHERE p.loc = brush_weight_preset.loc AND p.fish_key = brush_weight_preset.fish_key AND p.updated_by IN ('fish_config_all_geo_20261217', 'admin'));

UPDATE fish_weight_override SET weight = 20 WHERE loc = '梅德韦杰湖' AND fish_key = 'c_bleak' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight > 20;
UPDATE fish_paint SET weight = 20 WHERE loc = '梅德韦杰湖' AND fish_key = 'c_bleak' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight > 20;
UPDATE brush_weight_preset SET weight = 20 WHERE loc = '梅德韦杰湖' AND fish_key = 'c_bleak' AND weight > 20 AND EXISTS (SELECT 1 FROM fish_paint p WHERE p.loc = brush_weight_preset.loc AND p.fish_key = brush_weight_preset.fish_key AND p.updated_by IN ('fish_config_all_geo_20261217', 'admin'));

UPDATE fish_weight_override SET weight = 10 WHERE loc = '梅德韦杰湖' AND fish_key = 'a.sleeper' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight > 10;
UPDATE fish_paint SET weight = 10 WHERE loc = '梅德韦杰湖' AND fish_key = 'a.sleeper' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight > 10;
UPDATE brush_weight_preset SET weight = 10 WHERE loc = '梅德韦杰湖' AND fish_key = 'a.sleeper' AND weight > 10 AND EXISTS (SELECT 1 FROM fish_paint p WHERE p.loc = brush_weight_preset.loc AND p.fish_key = brush_weight_preset.fish_key AND p.updated_by IN ('fish_config_all_geo_20261217', 'admin'));

UPDATE fish_weight_override SET weight = 26 WHERE loc = '梅德韦杰湖' AND fish_key = 'bream' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight > 26;
UPDATE fish_paint SET weight = 26 WHERE loc = '梅德韦杰湖' AND fish_key = 'bream' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight > 26;
UPDATE brush_weight_preset SET weight = 26 WHERE loc = '梅德韦杰湖' AND fish_key = 'bream' AND weight > 26 AND EXISTS (SELECT 1 FROM fish_paint p WHERE p.loc = brush_weight_preset.loc AND p.fish_key = brush_weight_preset.fish_key AND p.updated_by IN ('fish_config_all_geo_20261217', 'admin'));

UPDATE fish_weight_override SET weight = 22 WHERE loc = '梅德韦杰湖' AND fish_key IN ('c.carp', 'crucian') AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight > 22;
UPDATE fish_paint SET weight = 22 WHERE loc = '梅德韦杰湖' AND fish_key IN ('c.carp', 'crucian') AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight > 22;
UPDATE brush_weight_preset SET weight = 22 WHERE loc = '梅德韦杰湖' AND fish_key IN ('c.carp', 'crucian') AND weight > 22 AND EXISTS (SELECT 1 FROM fish_paint p WHERE p.loc = brush_weight_preset.loc AND p.fish_key = brush_weight_preset.fish_key AND p.updated_by IN ('fish_config_all_geo_20261217', 'admin'));

UPDATE fish_weight_override SET weight = 42 WHERE loc = '梅德韦杰湖' AND fish_key = 'm_carp' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 42;
UPDATE fish_paint SET weight = 42 WHERE loc = '梅德韦杰湖' AND fish_key = 'm_carp' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 42;
UPDATE brush_weight_preset SET weight = 42 WHERE loc = '梅德韦杰湖' AND fish_key = 'm_carp' AND weight < 42 AND EXISTS (SELECT 1 FROM fish_paint p WHERE p.loc = brush_weight_preset.loc AND p.fish_key = brush_weight_preset.fish_key AND p.updated_by IN ('fish_config_all_geo_20261217', 'admin'));

UPDATE fish_weight_override SET weight = 40 WHERE loc = '梅德韦杰湖' AND fish_key = 'carp' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 40;
UPDATE fish_paint SET weight = 40 WHERE loc = '梅德韦杰湖' AND fish_key = 'carp' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 40;
UPDATE brush_weight_preset SET weight = 40 WHERE loc = '梅德韦杰湖' AND fish_key = 'carp' AND weight < 40 AND EXISTS (SELECT 1 FROM fish_paint p WHERE p.loc = brush_weight_preset.loc AND p.fish_key = brush_weight_preset.fish_key AND p.updated_by IN ('fish_config_all_geo_20261217', 'admin'));

UPDATE fish_weight_override SET weight = 34 WHERE loc = '梅德韦杰湖' AND fish_key = 'g_carp' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 34;
UPDATE fish_paint SET weight = 34 WHERE loc = '梅德韦杰湖' AND fish_key = 'g_carp' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 34;
UPDATE brush_weight_preset SET weight = 34 WHERE loc = '梅德韦杰湖' AND fish_key = 'g_carp' AND weight < 34 AND EXISTS (SELECT 1 FROM fish_paint p WHERE p.loc = brush_weight_preset.loc AND p.fish_key = brush_weight_preset.fish_key AND p.updated_by IN ('fish_config_all_geo_20261217', 'admin'));

UPDATE fish_weight_override SET weight = 32 WHERE loc = '梅德韦杰湖' AND fish_key = 'c_barbel' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 32;
UPDATE fish_paint SET weight = 32 WHERE loc = '梅德韦杰湖' AND fish_key = 'c_barbel' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 32;
UPDATE brush_weight_preset SET weight = 32 WHERE loc = '梅德韦杰湖' AND fish_key = 'c_barbel' AND weight < 32 AND EXISTS (SELECT 1 FROM fish_paint p WHERE p.loc = brush_weight_preset.loc AND p.fish_key = brush_weight_preset.fish_key AND p.updated_by IN ('fish_config_all_geo_20261217', 'admin'));

UPDATE fish_weight_override SET weight = 24 WHERE loc = '梅德韦杰湖' AND fish_key = 'n_carp' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 24;
UPDATE fish_paint SET weight = 24 WHERE loc = '梅德韦杰湖' AND fish_key = 'n_carp' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 24;
UPDATE brush_weight_preset SET weight = 24 WHERE loc = '梅德韦杰湖' AND fish_key = 'n_carp' AND weight < 24 AND EXISTS (SELECT 1 FROM fish_paint p WHERE p.loc = brush_weight_preset.loc AND p.fish_key = brush_weight_preset.fish_key AND p.updated_by IN ('fish_config_all_geo_20261217', 'admin'));

UPDATE fish_weight_override SET weight = 16 WHERE loc = '梅德韦杰湖' AND fish_key = 'g_tench' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 16;
UPDATE fish_paint SET weight = 16 WHERE loc = '梅德韦杰湖' AND fish_key = 'g_tench' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 16;
UPDATE brush_weight_preset SET weight = 16 WHERE loc = '梅德韦杰湖' AND fish_key = 'g_tench' AND weight < 16 AND EXISTS (SELECT 1 FROM fish_paint p WHERE p.loc = brush_weight_preset.loc AND p.fish_key = brush_weight_preset.fish_key AND p.updated_by IN ('fish_config_all_geo_20261217', 'admin'));

UPDATE fish_weight_override SET weight = 14 WHERE loc = '梅德韦杰湖' AND fish_key = 'b_carp' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 14;
UPDATE fish_paint SET weight = 14 WHERE loc = '梅德韦杰湖' AND fish_key = 'b_carp' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 14;
UPDATE brush_weight_preset SET weight = 14 WHERE loc = '梅德韦杰湖' AND fish_key = 'b_carp' AND weight < 14 AND EXISTS (SELECT 1 FROM fish_paint p WHERE p.loc = brush_weight_preset.loc AND p.fish_key = brush_weight_preset.fish_key AND p.updated_by IN ('fish_config_all_geo_20261217', 'admin'));

UPDATE fish_weight_override SET weight = 8 WHERE loc = '梅德韦杰湖' AND fish_key = 'g_carp_albino' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 8;
UPDATE fish_paint SET weight = 8 WHERE loc = '梅德韦杰湖' AND fish_key = 'g_carp_albino' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 8;
UPDATE brush_weight_preset SET weight = 8 WHERE loc = '梅德韦杰湖' AND fish_key = 'g_carp_albino' AND weight < 8 AND EXISTS (SELECT 1 FROM fish_paint p WHERE p.loc = brush_weight_preset.loc AND p.fish_key = brush_weight_preset.fish_key AND p.updated_by IN ('fish_config_all_geo_20261217', 'admin'));

UPDATE fish_weight_override SET weight = 6 WHERE loc = '梅德韦杰湖' AND fish_key = 'alb_barbel' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 6;
UPDATE fish_paint SET weight = 6 WHERE loc = '梅德韦杰湖' AND fish_key = 'alb_barbel' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 6;
UPDATE brush_weight_preset SET weight = 6 WHERE loc = '梅德韦杰湖' AND fish_key = 'alb_barbel' AND weight < 6 AND EXISTS (SELECT 1 FROM fish_paint p WHERE p.loc = brush_weight_preset.loc AND p.fish_key = brush_weight_preset.fish_key AND p.updated_by IN ('fish_config_all_geo_20261217', 'admin'));

-- 3. Kuori Lake (廓里湖): iconic coldwater trout, char, grayling, and whitefish lake
UPDATE fish_weight_override SET weight = 20 WHERE loc = '廓里湖' AND fish_key = 'ruffe' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight > 20;
UPDATE fish_paint SET weight = 20 WHERE loc = '廓里湖' AND fish_key = 'ruffe' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight > 20;
UPDATE brush_weight_preset SET weight = 20 WHERE loc = '廓里湖' AND fish_key = 'ruffe' AND weight > 20 AND EXISTS (SELECT 1 FROM fish_paint p WHERE p.loc = brush_weight_preset.loc AND p.fish_key = brush_weight_preset.fish_key AND p.updated_by IN ('fish_config_all_geo_20261217', 'admin'));

UPDATE fish_weight_override SET weight = 16 WHERE loc = '廓里湖' AND fish_key = 'golyan' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight > 16;
UPDATE fish_paint SET weight = 16 WHERE loc = '廓里湖' AND fish_key = 'golyan' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight > 16;
UPDATE brush_weight_preset SET weight = 16 WHERE loc = '廓里湖' AND fish_key = 'golyan' AND weight > 16 AND EXISTS (SELECT 1 FROM fish_paint p WHERE p.loc = brush_weight_preset.loc AND p.fish_key = brush_weight_preset.fish_key AND p.updated_by IN ('fish_config_all_geo_20261217', 'admin'));

UPDATE fish_weight_override SET weight = 14 WHERE loc = '廓里湖' AND fish_key IN ('carp', 'c.carp', 'crucian') AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight > 14;
UPDATE fish_paint SET weight = 14 WHERE loc = '廓里湖' AND fish_key IN ('carp', 'c.carp', 'crucian') AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight > 14;
UPDATE brush_weight_preset SET weight = 14 WHERE loc = '廓里湖' AND fish_key IN ('carp', 'c.carp', 'crucian') AND weight > 14 AND EXISTS (SELECT 1 FROM fish_paint p WHERE p.loc = brush_weight_preset.loc AND p.fish_key = brush_weight_preset.fish_key AND p.updated_by IN ('fish_config_all_geo_20261217', 'admin'));

UPDATE fish_weight_override SET weight = 34 WHERE loc = '廓里湖' AND fish_key = 'gc_smelt' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 34;
UPDATE fish_paint SET weight = 34 WHERE loc = '廓里湖' AND fish_key = 'gc_smelt' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 34;
UPDATE brush_weight_preset SET weight = 34 WHERE loc = '廓里湖' AND fish_key = 'gc_smelt' AND weight < 34 AND EXISTS (SELECT 1 FROM fish_paint p WHERE p.loc = brush_weight_preset.loc AND p.fish_key = brush_weight_preset.fish_key AND p.updated_by IN ('fish_config_all_geo_20261217', 'admin'));

UPDATE fish_weight_override SET weight = 28 WHERE loc = '廓里湖' AND fish_key IN ('salvel_l', 'sig_kuor') AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 28;
UPDATE fish_paint SET weight = 28 WHERE loc = '廓里湖' AND fish_key IN ('salvel_l', 'sig_kuor') AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 28;
UPDATE brush_weight_preset SET weight = 28 WHERE loc = '廓里湖' AND fish_key IN ('salvel_l', 'sig_kuor') AND weight < 28 AND EXISTS (SELECT 1 FROM fish_paint p WHERE p.loc = brush_weight_preset.loc AND p.fish_key = brush_weight_preset.fish_key AND p.updated_by IN ('fish_config_all_geo_20261217', 'admin'));

UPDATE fish_weight_override SET weight = 26 WHERE loc = '廓里湖' AND fish_key = 'riv_brown_trout' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 26;
UPDATE fish_paint SET weight = 26 WHERE loc = '廓里湖' AND fish_key = 'riv_brown_trout' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 26;
UPDATE brush_weight_preset SET weight = 26 WHERE loc = '廓里湖' AND fish_key = 'riv_brown_trout' AND weight < 26 AND EXISTS (SELECT 1 FROM fish_paint p WHERE p.loc = brush_weight_preset.loc AND p.fish_key = brush_weight_preset.fish_key AND p.updated_by IN ('fish_config_all_geo_20261217', 'admin'));

UPDATE fish_weight_override SET weight = 24 WHERE loc = '廓里湖' AND fish_key IN ('a_char', 'riv_rb_trout', 'a_grayling') AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 24;
UPDATE fish_paint SET weight = 24 WHERE loc = '廓里湖' AND fish_key IN ('a_char', 'riv_rb_trout', 'a_grayling') AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 24;
UPDATE brush_weight_preset SET weight = 24 WHERE loc = '廓里湖' AND fish_key IN ('a_char', 'riv_rb_trout', 'a_grayling') AND weight < 24 AND EXISTS (SELECT 1 FROM fish_paint p WHERE p.loc = brush_weight_preset.loc AND p.fish_key = brush_weight_preset.fish_key AND p.updated_by IN ('fish_config_all_geo_20261217', 'admin'));

UPDATE fish_weight_override SET weight = 22 WHERE loc = '廓里湖' AND fish_key = 'sevan_trout' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 22;
UPDATE fish_paint SET weight = 22 WHERE loc = '廓里湖' AND fish_key = 'sevan_trout' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 22;
UPDATE brush_weight_preset SET weight = 22 WHERE loc = '廓里湖' AND fish_key = 'sevan_trout' AND weight < 22 AND EXISTS (SELECT 1 FROM fish_paint p WHERE p.loc = brush_weight_preset.loc AND p.fish_key = brush_weight_preset.fish_key AND p.updated_by IN ('fish_config_all_geo_20261217', 'admin'));

UPDATE fish_weight_override SET weight = 16 WHERE loc = '廓里湖' AND fish_key = 'chartus_kuoriius' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 16;
UPDATE fish_paint SET weight = 16 WHERE loc = '廓里湖' AND fish_key = 'chartus_kuoriius' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 16;
UPDATE brush_weight_preset SET weight = 16 WHERE loc = '廓里湖' AND fish_key = 'chartus_kuoriius' AND weight < 16 AND EXISTS (SELECT 1 FROM fish_paint p WHERE p.loc = brush_weight_preset.loc AND p.fish_key = brush_weight_preset.fish_key AND p.updated_by IN ('fish_config_all_geo_20261217', 'admin'));

-- 4. Volkhov River (沃尔霍夫河): trim excessive sleeper/ruffe, boost bream/vimba/salmon
UPDATE fish_weight_override SET weight = 12 WHERE loc = '沃尔霍夫河' AND fish_key = 'a.sleeper' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight > 12;
UPDATE fish_paint SET weight = 12 WHERE loc = '沃尔霍夫河' AND fish_key = 'a.sleeper' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight > 12;
UPDATE brush_weight_preset SET weight = 12 WHERE loc = '沃尔霍夫河' AND fish_key = 'a.sleeper' AND weight > 12 AND EXISTS (SELECT 1 FROM fish_paint p WHERE p.loc = brush_weight_preset.loc AND p.fish_key = brush_weight_preset.fish_key AND p.updated_by IN ('fish_config_all_geo_20261217', 'admin'));

UPDATE fish_weight_override SET weight = 24 WHERE loc = '沃尔霍夫河' AND fish_key = 'ruffe' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight > 24;
UPDATE fish_paint SET weight = 24 WHERE loc = '沃尔霍夫河' AND fish_key = 'ruffe' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight > 24;
UPDATE brush_weight_preset SET weight = 24 WHERE loc = '沃尔霍夫河' AND fish_key = 'ruffe' AND weight > 24 AND EXISTS (SELECT 1 FROM fish_paint p WHERE p.loc = brush_weight_preset.loc AND p.fish_key = brush_weight_preset.fish_key AND p.updated_by IN ('fish_config_all_geo_20261217', 'admin'));

UPDATE fish_weight_override SET weight = 32 WHERE loc = '沃尔霍夫河' AND fish_key = 'bream' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 32;
UPDATE fish_paint SET weight = 32 WHERE loc = '沃尔霍夫河' AND fish_key = 'bream' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 32;
UPDATE brush_weight_preset SET weight = 32 WHERE loc = '沃尔霍夫河' AND fish_key = 'bream' AND weight < 32 AND EXISTS (SELECT 1 FROM fish_paint p WHERE p.loc = brush_weight_preset.loc AND p.fish_key = brush_weight_preset.fish_key AND p.updated_by IN ('fish_config_all_geo_20261217', 'admin'));

UPDATE fish_weight_override SET weight = 26 WHERE loc = '沃尔霍夫河' AND fish_key = 'v_bream' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 26;
UPDATE fish_paint SET weight = 26 WHERE loc = '沃尔霍夫河' AND fish_key = 'v_bream' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 26;
UPDATE brush_weight_preset SET weight = 26 WHERE loc = '沃尔霍夫河' AND fish_key = 'v_bream' AND weight < 26 AND EXISTS (SELECT 1 FROM fish_paint p WHERE p.loc = brush_weight_preset.loc AND p.fish_key = brush_weight_preset.fish_key AND p.updated_by IN ('fish_config_all_geo_20261217', 'admin'));

UPDATE fish_weight_override SET weight = 22 WHERE loc = '沃尔霍夫河' AND fish_key = 'a_salmon' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 22;
UPDATE fish_paint SET weight = 22 WHERE loc = '沃尔霍夫河' AND fish_key = 'a_salmon' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 22;
UPDATE brush_weight_preset SET weight = 22 WHERE loc = '沃尔霍夫河' AND fish_key = 'a_salmon' AND weight < 22 AND EXISTS (SELECT 1 FROM fish_paint p WHERE p.loc = brush_weight_preset.loc AND p.fish_key = brush_weight_preset.fish_key AND p.updated_by IN ('fish_config_all_geo_20261217', 'admin'));

UPDATE fish_weight_override SET weight = 20 WHERE loc = '沃尔霍夫河' AND fish_key = 'l_salmon' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 20;
UPDATE fish_paint SET weight = 20 WHERE loc = '沃尔霍夫河' AND fish_key = 'l_salmon' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 20;
UPDATE brush_weight_preset SET weight = 20 WHERE loc = '沃尔霍夫河' AND fish_key = 'l_salmon' AND weight < 20 AND EXISTS (SELECT 1 FROM fish_paint p WHERE p.loc = brush_weight_preset.loc AND p.fish_key = brush_weight_preset.fish_key AND p.updated_by IN ('fish_config_all_geo_20261217', 'admin'));

-- 5. Akhtuba River (阿赫图巴河): trim excessive tench/loach/stickleback/crucian, strengthen wild carp & sturgeons
UPDATE fish_weight_override SET weight = 24 WHERE loc = '阿赫图巴河' AND fish_key = 'tench' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight > 24;
UPDATE fish_paint SET weight = 24 WHERE loc = '阿赫图巴河' AND fish_key = 'tench' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight > 24;
UPDATE brush_weight_preset SET weight = 24 WHERE loc = '阿赫图巴河' AND fish_key = 'tench' AND weight > 24 AND EXISTS (SELECT 1 FROM fish_paint p WHERE p.loc = brush_weight_preset.loc AND p.fish_key = brush_weight_preset.fish_key AND p.updated_by IN ('fish_config_all_geo_20261217', 'admin'));

UPDATE fish_weight_override SET weight = 18 WHERE loc = '阿赫图巴河' AND fish_key IN ('stickleback_ss', 'vjun') AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight > 18;
UPDATE fish_paint SET weight = 18 WHERE loc = '阿赫图巴河' AND fish_key IN ('stickleback_ss', 'vjun') AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight > 18;
UPDATE brush_weight_preset SET weight = 18 WHERE loc = '阿赫图巴河' AND fish_key IN ('stickleback_ss', 'vjun') AND weight > 18 AND EXISTS (SELECT 1 FROM fish_paint p WHERE p.loc = brush_weight_preset.loc AND p.fish_key = brush_weight_preset.fish_key AND p.updated_by IN ('fish_config_all_geo_20261217', 'admin'));

UPDATE fish_weight_override SET weight = 22 WHERE loc = '阿赫图巴河' AND fish_key IN ('c.carp', 'crucian') AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight > 22;
UPDATE fish_paint SET weight = 22 WHERE loc = '阿赫图巴河' AND fish_key IN ('c.carp', 'crucian') AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight > 22;
UPDATE brush_weight_preset SET weight = 22 WHERE loc = '阿赫图巴河' AND fish_key IN ('c.carp', 'crucian') AND weight > 22 AND EXISTS (SELECT 1 FROM fish_paint p WHERE p.loc = brush_weight_preset.loc AND p.fish_key = brush_weight_preset.fish_key AND p.updated_by IN ('fish_config_all_geo_20261217', 'admin'));

UPDATE fish_weight_override SET weight = 40 WHERE loc = '阿赫图巴河' AND fish_key = 'common_carp' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 40;
UPDATE fish_paint SET weight = 40 WHERE loc = '阿赫图巴河' AND fish_key = 'common_carp' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 40;
UPDATE brush_weight_preset SET weight = 40 WHERE loc = '阿赫图巴河' AND fish_key = 'common_carp' AND weight < 40 AND EXISTS (SELECT 1 FROM fish_paint p WHERE p.loc = brush_weight_preset.loc AND p.fish_key = brush_weight_preset.fish_key AND p.updated_by IN ('fish_config_all_geo_20261217', 'admin'));

UPDATE fish_weight_override SET weight = 14 WHERE loc = '阿赫图巴河' AND fish_key = 'r_sturgeon' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 14;
UPDATE fish_paint SET weight = 14 WHERE loc = '阿赫图巴河' AND fish_key = 'r_sturgeon' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 14;
UPDATE brush_weight_preset SET weight = 14 WHERE loc = '阿赫图巴河' AND fish_key = 'r_sturgeon' AND weight < 14 AND EXISTS (SELECT 1 FROM fish_paint p WHERE p.loc = brush_weight_preset.loc AND p.fish_key = brush_weight_preset.fish_key AND p.updated_by IN ('fish_config_all_geo_20261217', 'admin'));

UPDATE fish_weight_override SET weight = 12 WHERE loc = '阿赫图巴河' AND fish_key = 'st_sturgeon' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 12;
UPDATE fish_paint SET weight = 12 WHERE loc = '阿赫图巴河' AND fish_key = 'st_sturgeon' AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 12;
UPDATE brush_weight_preset SET weight = 12 WHERE loc = '阿赫图巴河' AND fish_key = 'st_sturgeon' AND weight < 12 AND EXISTS (SELECT 1 FROM fish_paint p WHERE p.loc = brush_weight_preset.loc AND p.fish_key = brush_weight_preset.fish_key AND p.updated_by IN ('fish_config_all_geo_20261217', 'admin'));

-- Sync auto-seeded fish_active_boost rarity_class & boost ONLY for rows whose
-- rarity tier changed (keeps migrations 00141, 00142, and 00143 consistent
-- without touching boost_base=0 or manually tuned rows).
UPDATE fish_active_boost
   SET boost = ROUND(
           CAST(CASE
               WHEN w.weight <= 5 THEN 6
               WHEN w.weight <= 12 THEN 8
               ELSE COALESCE((
                   SELECT CASE WHEN CAST(t.value AS REAL) > 0
                               THEN CAST(t.value AS REAL) END
                     FROM tunables t
                    WHERE t.key = 'fish_hotspot_boost_base'
               ), 15)
           END AS REAL) /
           COALESCE((
               SELECT CASE WHEN COUNT(*) = 4
                            AND SUM(CASE WHEN x.type IN ('integer','real')
                                          AND ABS(CAST(x.value AS REAL)) < 1e300
                                         THEN 1 ELSE 0 END) = 4
                            AND SUM(CAST(x.value AS REAL)) > 0
                           THEN SUM(CAST(x.value AS REAL)) END
                 FROM json_each(
                        CASE WHEN json_valid((
                                   SELECT e.diel_curve FROM fish_ecology e
                                    WHERE e.fish_key = w.fish_key
                               ))
                             THEN (SELECT e.diel_curve FROM fish_ecology e
                                    WHERE e.fish_key = w.fish_key)
                             ELSE '[]' END) x
           ), 4.0), 2),
       rarity_class = CASE
           WHEN w.weight <= 5 THEN 1
           WHEN w.weight <= 12 THEN 2
           ELSE 4
       END
  FROM (
        SELECT loc, fish_key, CAST(weight AS REAL) AS weight
          FROM brush_weight_preset
         WHERE weight > 0
       ) w
 WHERE fish_active_boost.loc = w.loc
   AND fish_active_boost.fish_key = w.fish_key
   AND fish_active_boost.source LIKE 'fish_config_all%'
   AND COALESCE(fish_active_boost.boost_base_manual, 0) = 0
   AND COALESCE(fish_active_boost.rarity_override, 0) = 0
   AND fish_active_boost.rarity_class <> CASE
           WHEN w.weight <= 5 THEN 1
           WHEN w.weight <= 12 THEN 2
           ELSE 4
       END;
