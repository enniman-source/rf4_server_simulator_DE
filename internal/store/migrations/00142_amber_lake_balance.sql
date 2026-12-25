-- Amber Lake (琥珀湖) carp-lake species balance ONLY (leaves all other 17 waterbodies untouched).
-- Keeps panfish realistic (especially on porridge/dough) while putting Amber Lake's
-- carp & special carp variants (ghost, albino, red, linear, frame, leather) in the foreground.

UPDATE fish_weight_override SET weight = 24
WHERE loc = '琥珀湖' AND fish_key = 'bream'
  AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight > 24;
UPDATE fish_paint SET weight = 24
WHERE loc = '琥珀湖' AND fish_key = 'bream'
  AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight > 24;
UPDATE brush_weight_preset SET weight = 24
WHERE loc = '琥珀湖' AND fish_key = 'bream' AND weight > 24;

UPDATE fish_weight_override SET weight = 22
WHERE loc = '琥珀湖' AND fish_key = 'tench'
  AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight > 22;
UPDATE fish_paint SET weight = 22
WHERE loc = '琥珀湖' AND fish_key = 'tench'
  AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight > 22;
UPDATE brush_weight_preset SET weight = 22
WHERE loc = '琥珀湖' AND fish_key = 'tench' AND weight > 22;

UPDATE fish_weight_override SET weight = 20
WHERE loc = '琥珀湖' AND fish_key IN ('c.roach', 'ruffe')
  AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight > 20;
UPDATE fish_paint SET weight = 20
WHERE loc = '琥珀湖' AND fish_key IN ('c.roach', 'ruffe')
  AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight > 20;
UPDATE brush_weight_preset SET weight = 20
WHERE loc = '琥珀湖' AND fish_key IN ('c.roach', 'ruffe') AND weight > 20;

UPDATE fish_weight_override SET weight = 18
WHERE loc = '琥珀湖' AND fish_key IN ('crucian', 'c.carp')
  AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight > 18;
UPDATE fish_paint SET weight = 18
WHERE loc = '琥珀湖' AND fish_key IN ('crucian', 'c.carp')
  AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight > 18;
UPDATE brush_weight_preset SET weight = 18
WHERE loc = '琥珀湖' AND fish_key IN ('crucian', 'c.carp') AND weight > 18;

UPDATE fish_weight_override SET weight = 16
WHERE loc = '琥珀湖' AND fish_key = 's.bream'
  AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight > 16;
UPDATE fish_paint SET weight = 16
WHERE loc = '琥珀湖' AND fish_key = 's.bream'
  AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight > 16;
UPDATE brush_weight_preset SET weight = 16
WHERE loc = '琥珀湖' AND fish_key = 's.bream' AND weight > 16;

UPDATE fish_weight_override SET weight = 12
WHERE loc = '琥珀湖' AND fish_key = 'a.sleeper'
  AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight > 12;
UPDATE fish_paint SET weight = 12
WHERE loc = '琥珀湖' AND fish_key = 'a.sleeper'
  AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight > 12;
UPDATE brush_weight_preset SET weight = 12
WHERE loc = '琥珀湖' AND fish_key = 'a.sleeper' AND weight > 12;

-- Strengthen Amber Lake carp & special carp variants.
UPDATE fish_weight_override SET weight = 42
WHERE loc = '琥珀湖' AND fish_key = 'm_carp'
  AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 42;
UPDATE fish_paint SET weight = 42
WHERE loc = '琥珀湖' AND fish_key = 'm_carp'
  AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 42;
UPDATE brush_weight_preset SET weight = 42
WHERE loc = '琥珀湖' AND fish_key = 'm_carp' AND weight < 42;

UPDATE fish_weight_override SET weight = 40
WHERE loc = '琥珀湖' AND fish_key = 'carp'
  AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 40;
UPDATE fish_paint SET weight = 40
WHERE loc = '琥珀湖' AND fish_key = 'carp'
  AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 40;
UPDATE brush_weight_preset SET weight = 40
WHERE loc = '琥珀湖' AND fish_key = 'carp' AND weight < 40;

UPDATE fish_weight_override SET weight = 34
WHERE loc = '琥珀湖' AND fish_key = 'r_carp'
  AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 34;
UPDATE fish_paint SET weight = 34
WHERE loc = '琥珀湖' AND fish_key = 'r_carp'
  AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 34;
UPDATE brush_weight_preset SET weight = 34
WHERE loc = '琥珀湖' AND fish_key = 'r_carp' AND weight < 34;

UPDATE fish_weight_override SET weight = 32
WHERE loc = '琥珀湖' AND fish_key IN ('l_carp', 'g_carp')
  AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 32;
UPDATE fish_paint SET weight = 32
WHERE loc = '琥珀湖' AND fish_key IN ('l_carp', 'g_carp')
  AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 32;
UPDATE brush_weight_preset SET weight = 32
WHERE loc = '琥珀湖' AND fish_key IN ('l_carp', 'g_carp') AND weight < 32;

UPDATE fish_weight_override SET weight = 24
WHERE loc = '琥珀湖' AND fish_key = 'n_carp'
  AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 24;
UPDATE fish_paint SET weight = 24
WHERE loc = '琥珀湖' AND fish_key = 'n_carp'
  AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 24;
UPDATE brush_weight_preset SET weight = 24
WHERE loc = '琥珀湖' AND fish_key = 'n_carp' AND weight < 24;

UPDATE fish_weight_override SET weight = 14
WHERE loc = '琥珀湖' AND fish_key = 'carp_ghost'
  AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 14;
UPDATE fish_paint SET weight = 14
WHERE loc = '琥珀湖' AND fish_key = 'carp_ghost'
  AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 14;
UPDATE brush_weight_preset SET weight = 14
WHERE loc = '琥珀湖' AND fish_key = 'carp_ghost' AND weight < 14;

UPDATE fish_weight_override SET weight = 9
WHERE loc = '琥珀湖' AND fish_key IN ('carp_red', 'm_carp_ghost')
  AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 9;
UPDATE fish_paint SET weight = 9
WHERE loc = '琥珀湖' AND fish_key IN ('carp_red', 'm_carp_ghost')
  AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 9;
UPDATE brush_weight_preset SET weight = 9
WHERE loc = '琥珀湖' AND fish_key IN ('carp_red', 'm_carp_ghost') AND weight < 9;

UPDATE fish_weight_override SET weight = 8
WHERE loc = '琥珀湖' AND fish_key IN ('l_carp_ghost', 'm_carp_albino', 'r_carp_ghost')
  AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 8;
UPDATE fish_paint SET weight = 8
WHERE loc = '琥珀湖' AND fish_key IN ('l_carp_ghost', 'm_carp_albino', 'r_carp_ghost')
  AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 8;
UPDATE brush_weight_preset SET weight = 8
WHERE loc = '琥珀湖' AND fish_key IN ('l_carp_ghost', 'm_carp_albino', 'r_carp_ghost') AND weight < 8;

UPDATE fish_weight_override SET weight = 7
WHERE loc = '琥珀湖' AND fish_key IN ('carp_albino', 'l_carp_albino', 'r_carp_albino')
  AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 7;
UPDATE fish_paint SET weight = 7
WHERE loc = '琥珀湖' AND fish_key IN ('carp_albino', 'l_carp_albino', 'r_carp_albino')
  AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 7;
UPDATE brush_weight_preset SET weight = 7
WHERE loc = '琥珀湖' AND fish_key IN ('carp_albino', 'l_carp_albino', 'r_carp_albino') AND weight < 7;

UPDATE fish_weight_override SET weight = 6
WHERE loc = '琥珀湖' AND fish_key IN ('m_carp_red', 'n_carp_albino', 'n_carp_ghost')
  AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 6;
UPDATE fish_paint SET weight = 6
WHERE loc = '琥珀湖' AND fish_key IN ('m_carp_red', 'n_carp_albino', 'n_carp_ghost')
  AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 6;
UPDATE brush_weight_preset SET weight = 6
WHERE loc = '琥珀湖' AND fish_key IN ('m_carp_red', 'n_carp_albino', 'n_carp_ghost') AND weight < 6;
