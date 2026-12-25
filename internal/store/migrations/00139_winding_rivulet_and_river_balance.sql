-- 1. Fix default v5 bottom layers for classic river bottom species (Nase, Volga Zander, Gudgeon)
--    without overwriting custom admin edits.
UPDATE fish_ecology
SET layer_min = 0.55, layer_pref = 0.85, layer_max = 1.0
WHERE fish_key = 'c_nase' AND profile_version = 5
  AND layer_min = 0.3 AND layer_pref = 0.615 AND layer_max = 0.72;

UPDATE fish_ecology
SET layer_min = 0.50, layer_pref = 0.85, layer_max = 1.0
WHERE fish_key = 'barsch' AND profile_version = 5
  AND layer_min = 0.3 AND layer_pref = 0.56 AND layer_max = 0.72;

UPDATE fish_ecology
SET layer_min = 0.55, layer_pref = 0.88, layer_max = 1.0
WHERE fish_key = 'gudgeon' AND profile_version = 5
  AND layer_min = 0.405 AND layer_pref = 0.62 AND layer_max = 0.855;

-- 2. Global river balance across auto-seeded rows (fish_config_all_geo_20261217):
--    - Zobel (wa_bream) and Zope (b_bream) are uncommon/rare river breams, not common staples.
--    - Crayfish (crawfish) is low-frequency bottom bycatch, not top-tier weight.
--    - Donets Ruffe (ruffe_n) is a signature common fish on Winding Rivulet & Seversky Donets.
UPDATE fish_weight_override SET weight = 10 WHERE updated_by = 'fish_config_all_geo_20261217' AND fish_key = 'wa_bream' AND weight > 10;
UPDATE fish_paint           SET weight = 10 WHERE updated_by = 'fish_config_all_geo_20261217' AND fish_key = 'wa_bream' AND weight > 10;

UPDATE fish_weight_override SET weight = 14 WHERE updated_by = 'fish_config_all_geo_20261217' AND fish_key = 'b_bream' AND weight > 14;
UPDATE fish_paint           SET weight = 14 WHERE updated_by = 'fish_config_all_geo_20261217' AND fish_key = 'b_bream' AND weight > 14;

UPDATE fish_weight_override SET weight = 10 WHERE updated_by = 'fish_config_all_geo_20261217' AND fish_key = 'crawfish' AND weight > 10;
UPDATE fish_paint           SET weight = 10 WHERE updated_by = 'fish_config_all_geo_20261217' AND fish_key = 'crawfish' AND weight > 10;

UPDATE fish_weight_override SET weight = 26 WHERE updated_by = 'fish_config_all_geo_20261217' AND loc = '北顿涅茨河' AND fish_key = 'ruffe_n' AND weight < 26;
UPDATE fish_paint           SET weight = 26 WHERE updated_by = 'fish_config_all_geo_20261217' AND loc = '北顿涅茨河' AND fish_key = 'ruffe_n' AND weight < 26;

-- 3. Winding Rivulet (惟有诺克河) realistic river roster balance:
--    Boost signature river fish (Donets Ruffe, Nase, Silver Bream) and push
--    stillwater/pond species (Sleeper, Crucian, Gibel, Tench, Carp) & rare Zobel down.
UPDATE fish_weight_override SET weight = 32 WHERE updated_by = 'fish_config_all_geo_20261217' AND loc = '惟有诺克河' AND fish_key = 'ruffe_n';
UPDATE fish_paint           SET weight = 32 WHERE updated_by = 'fish_config_all_geo_20261217' AND loc = '惟有诺克河' AND fish_key = 'ruffe_n';

UPDATE fish_weight_override SET weight = 30 WHERE updated_by = 'fish_config_all_geo_20261217' AND loc = '惟有诺克河' AND fish_key IN ('c_nase', 's.bream');
UPDATE fish_paint           SET weight = 30 WHERE updated_by = 'fish_config_all_geo_20261217' AND loc = '惟有诺克河' AND fish_key IN ('c_nase', 's.bream');

UPDATE fish_weight_override SET weight = 28 WHERE updated_by = 'fish_config_all_geo_20261217' AND loc = '惟有诺克河' AND fish_key = 'e.chub' AND weight > 28;
UPDATE fish_paint           SET weight = 28 WHERE updated_by = 'fish_config_all_geo_20261217' AND loc = '惟有诺克河' AND fish_key = 'e.chub' AND weight > 28;

UPDATE fish_weight_override SET weight = 20 WHERE updated_by = 'fish_config_all_geo_20261217' AND loc = '惟有诺克河' AND fish_key = 's.orfe' AND weight > 20;
UPDATE fish_paint           SET weight = 20 WHERE updated_by = 'fish_config_all_geo_20261217' AND loc = '惟有诺克河' AND fish_key = 's.orfe' AND weight > 20;

UPDATE fish_weight_override SET weight = 18 WHERE updated_by = 'fish_config_all_geo_20261217' AND loc = '惟有诺克河' AND fish_key IN ('asp', 'barsch') AND weight > 18;
UPDATE fish_paint           SET weight = 18 WHERE updated_by = 'fish_config_all_geo_20261217' AND loc = '惟有诺克河' AND fish_key IN ('asp', 'barsch') AND weight > 18;

UPDATE fish_weight_override SET weight = 16 WHERE updated_by = 'fish_config_all_geo_20261217' AND loc = '惟有诺克河' AND fish_key = 'burbot' AND weight > 16;
UPDATE fish_paint           SET weight = 16 WHERE updated_by = 'fish_config_all_geo_20261217' AND loc = '惟有诺克河' AND fish_key = 'burbot' AND weight > 16;

UPDATE fish_weight_override SET weight = 10 WHERE updated_by = 'fish_config_all_geo_20261217' AND loc = '惟有诺克河' AND fish_key IN ('e.pikeperch', 'b_bream', 'w_catfish') AND weight > 10;
UPDATE fish_paint           SET weight = 10 WHERE updated_by = 'fish_config_all_geo_20261217' AND loc = '惟有诺克河' AND fish_key IN ('e.pikeperch', 'b_bream', 'w_catfish') AND weight > 10;

UPDATE fish_weight_override SET weight = 8 WHERE updated_by = 'fish_config_all_geo_20261217' AND loc = '惟有诺克河' AND fish_key IN ('c.carp', 'crucian', 'tench', 'wa_bream') AND weight > 8;
UPDATE fish_paint           SET weight = 8 WHERE updated_by = 'fish_config_all_geo_20261217' AND loc = '惟有诺克河' AND fish_key IN ('c.carp', 'crucian', 'tench', 'wa_bream') AND weight > 8;

UPDATE fish_weight_override SET weight = 6 WHERE updated_by = 'fish_config_all_geo_20261217' AND loc = '惟有诺克河' AND fish_key IN ('a.sleeper', 'carp') AND weight > 6;
UPDATE fish_paint           SET weight = 6 WHERE updated_by = 'fish_config_all_geo_20261217' AND loc = '惟有诺克河' AND fish_key IN ('a.sleeper', 'carp') AND weight > 6;

-- Slightly livelier bite pace sweet spot for Mosquito Lake's legacy override (1.30 -> 1.12).
UPDATE fish_bite_setting
SET bite_delay_scale = 1.12, bite_delay_max = 26.0
WHERE loc = '克马羚诺也湖' AND bite_delay_scale = 1.30;

-- Keep brush_weight_preset & auto fish_active_boost synced for updated rows.
UPDATE brush_weight_preset
SET weight = (SELECT p.weight FROM fish_paint p
              WHERE p.loc = brush_weight_preset.loc AND p.fish_key = brush_weight_preset.fish_key)
WHERE EXISTS (SELECT 1 FROM fish_paint p
              WHERE p.loc = brush_weight_preset.loc AND p.fish_key = brush_weight_preset.fish_key
                AND p.updated_by = 'fish_config_all_geo_20261217'
                AND p.weight > 0 AND p.weight <> brush_weight_preset.weight);

UPDATE fish_active_boost
   SET boost = ROUND(
           CAST(COALESCE(NULLIF(fish_active_boost.boost_base, 0),
                    CASE WHEN w.weight <= 5 THEN 6
                         WHEN w.weight <= 12 THEN 8
                         ELSE COALESCE((
                             SELECT CASE WHEN CAST(t.value AS REAL) > 0
                                         THEN CAST(t.value AS REAL) END
                               FROM tunables t
                              WHERE t.key = 'fish_hotspot_boost_base'
                         ), 15)
                    END
           ) AS REAL) /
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
       rarity_class = CASE WHEN w.weight <= 5 THEN 1
                           WHEN w.weight <= 12 THEN 2
                           ELSE 4 END
  FROM (
        SELECT loc, fish_key, CAST(weight AS REAL) AS weight FROM fish_paint WHERE weight > 0
       ) w
 WHERE fish_active_boost.loc = w.loc
   AND fish_active_boost.fish_key = w.fish_key
   AND fish_active_boost.source LIKE 'fish_config_all%'
   AND COALESCE(fish_active_boost.boost_base_manual, 0) = 0
   AND COALESCE(fish_active_boost.rarity_override, 0) = 0
   AND EXISTS (SELECT 1 FROM fish_paint p2
                WHERE p2.loc = fish_active_boost.loc AND p2.fish_key = fish_active_boost.fish_key
                  AND p2.updated_by = 'fish_config_all_geo_20261217');
