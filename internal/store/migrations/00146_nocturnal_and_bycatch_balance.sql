-- Trim over-abundant nocturnal/bycatch weights globally across all freshwater waterbodies:
--   - Donets Ruffe (ruffe_n): rare nocturnal specialty (<= 14 instead of 32 at Winding Rivulet)
--   - Crayfish (crawfish): occasional bycatch (~1 in 15-20 catches, <= 6)
--   - Freshwater mussels (freshwater_mussel, dreissena): low-frequency bycatch (<= 5)
-- Guarded on auto-seeded updated_by values so custom admin edits remain protected.

UPDATE fish_weight_override
   SET weight = 14
 WHERE fish_key = 'ruffe_n' AND weight > 14
   AND (updated_by IN ('', 'seed', 'admin', 'fish_config_all_geo_20261217') OR updated_by LIKE 'fish_config%');
UPDATE fish_paint
   SET weight = 14
 WHERE fish_key = 'ruffe_n' AND weight > 14
   AND (updated_by IN ('', 'seed', 'admin', 'fish_config_all_geo_20261217') OR updated_by LIKE 'fish_config%');
UPDATE brush_weight_preset
   SET weight = 14
 WHERE fish_key = 'ruffe_n' AND weight > 14
   AND EXISTS (SELECT 1 FROM fish_paint p WHERE p.loc = brush_weight_preset.loc AND p.fish_key = brush_weight_preset.fish_key
                AND (p.updated_by IN ('', 'seed', 'admin', 'fish_config_all_geo_20261217') OR p.updated_by LIKE 'fish_config%'));

UPDATE fish_weight_override
   SET weight = 6
 WHERE fish_key = 'crawfish' AND weight > 6
   AND (updated_by IN ('', 'seed', 'admin', 'fish_config_all_geo_20261217') OR updated_by LIKE 'fish_config%');
UPDATE fish_paint
   SET weight = 6
 WHERE fish_key = 'crawfish' AND weight > 6
   AND (updated_by IN ('', 'seed', 'admin', 'fish_config_all_geo_20261217') OR updated_by LIKE 'fish_config%');
UPDATE brush_weight_preset
   SET weight = 6
 WHERE fish_key = 'crawfish' AND weight > 6
   AND EXISTS (SELECT 1 FROM fish_paint p WHERE p.loc = brush_weight_preset.loc AND p.fish_key = brush_weight_preset.fish_key
                AND (p.updated_by IN ('', 'seed', 'admin', 'fish_config_all_geo_20261217') OR p.updated_by LIKE 'fish_config%'));

UPDATE fish_weight_override
   SET weight = 5
 WHERE fish_key IN ('freshwater_mussel', 'dreissena') AND weight > 5
   AND (updated_by IN ('', 'seed', 'admin', 'fish_config_all_geo_20261217') OR updated_by LIKE 'fish_config%');
UPDATE fish_paint
   SET weight = 5
 WHERE fish_key IN ('freshwater_mussel', 'dreissena') AND weight > 5
   AND (updated_by IN ('', 'seed', 'admin', 'fish_config_all_geo_20261217') OR updated_by LIKE 'fish_config%');
UPDATE brush_weight_preset
   SET weight = 5
 WHERE fish_key IN ('freshwater_mussel', 'dreissena') AND weight > 5
   AND EXISTS (SELECT 1 FROM fish_paint p WHERE p.loc = brush_weight_preset.loc AND p.fish_key = brush_weight_preset.fish_key
                AND (p.updated_by IN ('', 'seed', 'admin', 'fish_config_all_geo_20261217') OR p.updated_by LIKE 'fish_config%'));

-- Keep auto-seeded fish_active_boost rarity_class & boost synced ONLY for rows whose rarity tier changed.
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
