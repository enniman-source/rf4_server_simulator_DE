-- Migration 00152: Remove verified non-native phantom species left over from upstream base DB.
--   - Bear Lake (梅德韦杰湖): disable dace (Hasel does not inhabit Bear Lake in RF4)
--   - Ladoga Lake (拉多加湖): disable gudgeon & stickleback_ss (not native to Ladoga Lake)
--     and zero 3 non-roster orphan fish_paint rows (l_sturgeon, sig_black, sig_o_l)
--   - Ladoga Archipelago (拉多加湖群岛): disable riv_brown_trout (not native to Ladoga Archipelago)
-- Note: Amber Lake (琥珀湖) g_carp_albino IS verified native in RF4 and remains enabled.

-- 1. Bear Lake (Bärensee): disable Hasel (dace)
INSERT INTO fish_weight_override(loc, fish_key, weight, enabled, updated_by)
VALUES ('梅德韦杰湖', 'dace', 0, 0, 'phantom_cleanup_152')
ON CONFLICT(loc, fish_key) DO UPDATE SET weight = 0, enabled = 0, updated_by = 'phantom_cleanup_152'
 WHERE fish_weight_override.updated_by IN ('', 'seed', 'admin', 'sharedfix', 'rebuild_final', 'fish_config_all_geo_20261217')
    OR fish_weight_override.updated_by LIKE 'fish_config%'
    OR fish_weight_override.updated_by LIKE 'vd_%'
    OR fish_weight_override.updated_by LIKE 'pref_%'
    OR fish_weight_override.updated_by LIKE 'missing_fishpaint%';

UPDATE fish_paint
   SET weight = 0, updated_by = 'phantom_cleanup_152'
 WHERE loc = '梅德韦杰湖' AND fish_key = 'dace'
   AND (updated_by IN ('', 'seed', 'admin', 'sharedfix', 'rebuild_final', 'fish_config_all_geo_20261217')
        OR updated_by LIKE 'fish_config%' OR updated_by LIKE 'vd_%' OR updated_by LIKE 'pref_%' OR updated_by LIKE 'missing_fishpaint%');

DELETE FROM brush_weight_preset WHERE loc = '梅德韦杰湖' AND fish_key = 'dace';

-- 2. Ladoga Lake (Ladogasee): disable Gründling (gudgeon) & Süd. Stichling (stickleback_ss) + zero non-roster orphans
INSERT INTO fish_weight_override(loc, fish_key, weight, enabled, updated_by)
VALUES ('拉多加湖', 'gudgeon', 0, 0, 'phantom_cleanup_152'),
       ('拉多加湖', 'stickleback_ss', 0, 0, 'phantom_cleanup_152')
ON CONFLICT(loc, fish_key) DO UPDATE SET weight = 0, enabled = 0, updated_by = 'phantom_cleanup_152'
 WHERE fish_weight_override.updated_by IN ('', 'seed', 'admin', 'sharedfix', 'rebuild_final', 'fish_config_all_geo_20261217')
    OR fish_weight_override.updated_by LIKE 'fish_config%'
    OR fish_weight_override.updated_by LIKE 'vd_%'
    OR fish_weight_override.updated_by LIKE 'pref_%'
    OR fish_weight_override.updated_by LIKE 'missing_fishpaint%';

UPDATE fish_paint
   SET weight = 0, updated_by = 'phantom_cleanup_152'
 WHERE loc = '拉多加湖' AND fish_key IN ('gudgeon', 'stickleback_ss', 'l_sturgeon', 'sig_black', 'sig_o_l')
   AND (updated_by IN ('', 'seed', 'admin', 'sharedfix', 'rebuild_final', 'fish_config_all_geo_20261217')
        OR updated_by LIKE 'fish_config%' OR updated_by LIKE 'vd_%' OR updated_by LIKE 'pref_%' OR updated_by LIKE 'missing_fishpaint%');

DELETE FROM brush_weight_preset WHERE loc = '拉多加湖' AND fish_key IN ('gudgeon', 'stickleback_ss', 'l_sturgeon', 'sig_black', 'sig_o_l');

-- 3. Ladoga Archipelago (Ladoga-Archipel): disable Bachforelle (riv_brown_trout)
INSERT INTO fish_weight_override(loc, fish_key, weight, enabled, updated_by)
VALUES ('拉多加湖群岛', 'riv_brown_trout', 0, 0, 'phantom_cleanup_152')
ON CONFLICT(loc, fish_key) DO UPDATE SET weight = 0, enabled = 0, updated_by = 'phantom_cleanup_152'
 WHERE fish_weight_override.updated_by IN ('', 'seed', 'admin', 'sharedfix', 'rebuild_final', 'fish_config_all_geo_20261217')
    OR fish_weight_override.updated_by LIKE 'fish_config%'
    OR fish_weight_override.updated_by LIKE 'vd_%'
    OR fish_weight_override.updated_by LIKE 'pref_%'
    OR fish_weight_override.updated_by LIKE 'missing_fishpaint%';

UPDATE fish_paint
   SET weight = 0, updated_by = 'phantom_cleanup_152'
 WHERE loc = '拉多加湖群岛' AND fish_key = 'riv_brown_trout'
   AND (updated_by IN ('', 'seed', 'admin', 'sharedfix', 'rebuild_final', 'fish_config_all_geo_20261217')
        OR updated_by LIKE 'fish_config%' OR updated_by LIKE 'vd_%' OR updated_by LIKE 'pref_%' OR updated_by LIKE 'missing_fishpaint%');

DELETE FROM brush_weight_preset WHERE loc = '拉多加湖群岛' AND fish_key = 'riv_brown_trout';
