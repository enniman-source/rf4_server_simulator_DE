-- 1. Fix default v5 water layers for bottom-dwelling freshwater fish and extend
--    perch slightly toward the bottom without overwriting custom admin edits.
UPDATE fish_ecology
SET layer_min = 0.65, layer_pref = 0.90, layer_max = 1.0
WHERE fish_key = 'ruffe' AND profile_version = 5
  AND layer_min = 0.3 AND layer_pref = 0.405 AND layer_max = 0.72;

UPDATE fish_ecology
SET layer_min = 0.65, layer_pref = 0.90, layer_max = 1.0
WHERE fish_key = 'ruffe_n' AND profile_version = 5
  AND layer_min = 0.3 AND layer_pref = 0.615 AND layer_max = 0.72;

UPDATE fish_ecology
SET layer_min = 0.55, layer_pref = 0.85, layer_max = 1.0
WHERE fish_key = 'syb_gudgeon' AND profile_version = 5
  AND layer_min = 0.3 AND layer_pref = 0.38 AND layer_max = 0.62;

UPDATE fish_ecology
SET layer_min = 0.55, layer_pref = 0.85, layer_max = 1.0
WHERE fish_key = 'a.sleeper' AND profile_version = 5
  AND layer_min = 0.3 AND layer_pref = 0.405 AND layer_max = 0.72;

UPDATE fish_ecology
SET layer_min = 0.50, layer_pref = 0.85, layer_max = 1.0
WHERE fish_key = 'e.pikeperch' AND profile_version = 5
  AND layer_min = 0.3 AND layer_pref = 0.56 AND layer_max = 0.72;

UPDATE fish_ecology
SET layer_min = 0.25, layer_pref = 0.55, layer_max = 0.85
WHERE fish_key = 'perch' AND profile_version = 5
  AND layer_min = 0.245 AND layer_pref = 0.45 AND layer_max = 0.695;

-- 2. Rebalance global auto-seeded weight outliers across all waterbodies:
--    bivalves -> realistic bycatch; pike & frog -> capped below bread-and-butter
--    panfish; roach & perch -> solid baseline frequency.
UPDATE fish_weight_override
SET weight = 8
WHERE updated_by = 'fish_config_all_geo_20261217'
  AND fish_key IN ('freshwater_mussel', 'dreissena') AND weight > 8;

UPDATE fish_paint
SET weight = 8
WHERE updated_by = 'fish_config_all_geo_20261217'
  AND fish_key IN ('freshwater_mussel', 'dreissena') AND weight > 8;

UPDATE fish_weight_override
SET weight = 10
WHERE updated_by = 'fish_config_all_geo_20261217'
  AND fish_key IN ('mytilus_ed', 'ostrea_ed', 'chlamys_isl') AND weight > 10;

UPDATE fish_paint
SET weight = 10
WHERE updated_by = 'fish_config_all_geo_20261217'
  AND fish_key IN ('mytilus_ed', 'ostrea_ed', 'chlamys_isl') AND weight > 10;

UPDATE fish_weight_override
SET weight = 16
WHERE updated_by = 'fish_config_all_geo_20261217'
  AND fish_key = 'n.pike' AND weight > 16;

UPDATE fish_paint
SET weight = 16
WHERE updated_by = 'fish_config_all_geo_20261217'
  AND fish_key = 'n.pike' AND weight > 16;

UPDATE fish_weight_override
SET weight = 14
WHERE updated_by = 'fish_config_all_geo_20261217'
  AND fish_key = 'frog' AND weight > 14;

UPDATE fish_paint
SET weight = 14
WHERE updated_by = 'fish_config_all_geo_20261217'
  AND fish_key = 'frog' AND weight > 14;

UPDATE fish_weight_override
SET weight = 32
WHERE updated_by = 'fish_config_all_geo_20261217'
  AND fish_key = 'c.roach' AND enabled = 1 AND weight > 0 AND weight < 32;

UPDATE fish_paint
SET weight = 32
WHERE updated_by = 'fish_config_all_geo_20261217'
  AND fish_key = 'c.roach' AND enabled = 1 AND weight > 0 AND weight < 32;

UPDATE fish_weight_override
SET weight = 34
WHERE updated_by = 'fish_config_all_geo_20261217'
  AND fish_key = 'perch' AND enabled = 1 AND weight > 0 AND weight < 34;

UPDATE fish_paint
SET weight = 34
WHERE updated_by = 'fish_config_all_geo_20261217'
  AND fish_key = 'perch' AND enabled = 1 AND weight > 0 AND weight < 34;

-- 3. Rebalance Mosquito Lake baseline species weights (guarded on default admin values).
UPDATE fish_weight_override SET weight = 32 WHERE loc = '克马羚诺也湖' AND fish_key = 'c.roach' AND weight = 15 AND updated_by = 'admin';
UPDATE fish_paint           SET weight = 32 WHERE loc = '克马羚诺也湖' AND fish_key = 'c.roach' AND weight = 15 AND updated_by = 'admin';

UPDATE fish_weight_override SET weight = 28 WHERE loc = '克马羚诺也湖' AND fish_key = 'perch' AND weight = 20 AND updated_by = 'admin';
UPDATE fish_paint           SET weight = 28 WHERE loc = '克马羚诺也湖' AND fish_key = 'perch' AND weight = 20 AND updated_by = 'admin';

UPDATE fish_weight_override SET weight = 24 WHERE loc = '克马羚诺也湖' AND fish_key = 'c_bleak' AND weight = 20 AND updated_by = 'admin';
UPDATE fish_paint           SET weight = 24 WHERE loc = '克马羚诺也湖' AND fish_key = 'c_bleak' AND weight = 20 AND updated_by = 'admin';

UPDATE fish_weight_override SET weight = 18 WHERE loc = '克马羚诺也湖' AND fish_key = 'e.chub' AND weight = 30 AND updated_by = 'admin';
UPDATE fish_paint           SET weight = 18 WHERE loc = '克马羚诺也湖' AND fish_key = 'e.chub' AND weight = 30 AND updated_by = 'admin';

UPDATE fish_weight_override SET weight = 16 WHERE loc = '克马羚诺也湖' AND fish_key = 'vjun' AND weight = 25 AND updated_by = 'admin';
UPDATE fish_paint           SET weight = 16 WHERE loc = '克马羚诺也湖' AND fish_key = 'vjun' AND weight = 25 AND updated_by = 'admin';

UPDATE fish_weight_override SET weight = 12 WHERE loc = '克马羚诺也湖' AND fish_key = 'frog' AND weight = 28 AND updated_by = 'admin';
UPDATE fish_paint           SET weight = 12 WHERE loc = '克马羚诺也湖' AND fish_key = 'frog' AND weight = 28 AND updated_by = 'admin';

-- Keep brush_weight_preset in sync for rows updated above.
UPDATE brush_weight_preset
SET weight = (SELECT p.weight FROM fish_paint p
              WHERE p.loc = brush_weight_preset.loc AND p.fish_key = brush_weight_preset.fish_key)
WHERE EXISTS (SELECT 1 FROM fish_paint p
              WHERE p.loc = brush_weight_preset.loc AND p.fish_key = brush_weight_preset.fish_key
                AND p.updated_by IN ('fish_config_all_geo_20261217', 'admin')
                AND p.weight > 0 AND p.weight <> brush_weight_preset.weight);

-- 4. Relax Mosquito Lake's legacy bite delay override so it matches the calmer realistic pace.
UPDATE fish_bite_setting
SET bite_delay_scale = 1.30, bite_delay_max = 30.0
WHERE loc = '克马羚诺也湖' AND bite_delay_scale = 1.0 AND bite_delay_max = 20.0;

-- 5. Keep auto fish_active_boost rarity_class & boost synced with any updated weights.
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
        UNION ALL
        SELECT b.loc, b.fish_key, CAST(b.weight AS REAL) AS weight
          FROM brush_weight_preset b
         WHERE b.weight > 0
           AND NOT EXISTS (SELECT 1 FROM fish_paint p
                            WHERE p.loc = b.loc AND p.fish_key = b.fish_key AND p.weight > 0)
       ) w
 WHERE fish_active_boost.loc = w.loc
   AND fish_active_boost.fish_key = w.fish_key
   AND fish_active_boost.source LIKE 'fish_config_all%'
   AND COALESCE(fish_active_boost.boost_base_manual, 0) = 0
   AND COALESCE(fish_active_boost.rarity_override, 0) = 0
   AND EXISTS (SELECT 1 FROM fish_paint p2
                WHERE p2.loc = fish_active_boost.loc AND p2.fish_key = fish_active_boost.fish_key
                  AND p2.updated_by IN ('fish_config_all_geo_20261217', 'admin'));
