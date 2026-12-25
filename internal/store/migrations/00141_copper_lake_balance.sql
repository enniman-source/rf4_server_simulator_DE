-- Copper Lake (铜湖) realistic carp-lake tuning:
-- 1. Calm carp-lake bite cadence ONLY for Copper Lake (leaves all other 17 waterbodies untouched).
-- 2. Rebalance Copper Lake species weights so tench/F1/crucian are realistic bycatch
--    while common/mirror/linear/koi carp variants take center stage.

INSERT OR IGNORE INTO fish_bite_setting(
  loc, bite_probability, bite_delay_fixed, bite_delay_scale, bite_delay_max, bite_delay_lure_max, updated_ts, updated_by
) VALUES (
  '铜湖', 1.0, 0.0, 2.0, 65.0, 12.0, strftime('%s','now'), 'realistic_copper_141'
);

-- Reduce over-dominant tench, F1, crucian, and small panfish at Copper Lake.
UPDATE fish_weight_override SET weight = 16
WHERE loc = '铜湖' AND fish_key IN ('kw_tench', 'tench', 'crucian', 's.bream')
  AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight > 16;
UPDATE fish_paint SET weight = 16
WHERE loc = '铜湖' AND fish_key IN ('kw_tench', 'tench', 'crucian', 's.bream')
  AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight > 16;
UPDATE brush_weight_preset SET weight = 16
WHERE loc = '铜湖' AND fish_key IN ('kw_tench', 'tench', 'crucian', 's.bream') AND weight > 16;

UPDATE fish_weight_override SET weight = 20
WHERE loc = '铜湖' AND fish_key IN ('karasekarp', 'ruffe')
  AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight > 20;
UPDATE fish_paint SET weight = 20
WHERE loc = '铜湖' AND fish_key IN ('karasekarp', 'ruffe')
  AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight > 20;
UPDATE brush_weight_preset SET weight = 20
WHERE loc = '铜湖' AND fish_key IN ('karasekarp', 'ruffe') AND weight > 20;

UPDATE fish_weight_override SET weight = 14
WHERE loc = '铜湖' AND fish_key = 'c.carp'
  AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight > 14;
UPDATE fish_paint SET weight = 14
WHERE loc = '铜湖' AND fish_key = 'c.carp'
  AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight > 14;
UPDATE brush_weight_preset SET weight = 14
WHERE loc = '铜湖' AND fish_key = 'c.carp' AND weight > 14;

UPDATE fish_weight_override SET weight = 10
WHERE loc = '铜湖' AND fish_key = 'a.sleeper'
  AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight > 10;
UPDATE fish_paint SET weight = 10
WHERE loc = '铜湖' AND fish_key = 'a.sleeper'
  AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight > 10;
UPDATE brush_weight_preset SET weight = 10
WHERE loc = '铜湖' AND fish_key = 'a.sleeper' AND weight > 10;

UPDATE fish_weight_override SET weight = 22
WHERE loc = '铜湖' AND fish_key = 'bream'
  AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight > 22;
UPDATE fish_paint SET weight = 22
WHERE loc = '铜湖' AND fish_key = 'bream'
  AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight > 22;
UPDATE brush_weight_preset SET weight = 22
WHERE loc = '铜湖' AND fish_key = 'bream' AND weight > 22;

-- Strengthen authentic Copper Lake carp & koi roster.
UPDATE fish_weight_override SET weight = 42
WHERE loc = '铜湖' AND fish_key = 'm_carp'
  AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 42;
UPDATE fish_paint SET weight = 42
WHERE loc = '铜湖' AND fish_key = 'm_carp'
  AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 42;
UPDATE brush_weight_preset SET weight = 42
WHERE loc = '铜湖' AND fish_key = 'm_carp' AND weight < 42;

UPDATE fish_weight_override SET weight = 40
WHERE loc = '铜湖' AND fish_key = 'carp'
  AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 40;
UPDATE fish_paint SET weight = 40
WHERE loc = '铜湖' AND fish_key = 'carp'
  AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 40;
UPDATE brush_weight_preset SET weight = 40
WHERE loc = '铜湖' AND fish_key = 'carp' AND weight < 40;

UPDATE fish_weight_override SET weight = 30
WHERE loc = '铜湖' AND fish_key = 'din_m_carp'
  AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 30;
UPDATE fish_paint SET weight = 30
WHERE loc = '铜湖' AND fish_key = 'din_m_carp'
  AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 30;
UPDATE brush_weight_preset SET weight = 30
WHERE loc = '铜湖' AND fish_key = 'din_m_carp' AND weight < 30;

UPDATE fish_weight_override SET weight = 22
WHERE loc = '铜湖' AND fish_key = 'n_carp'
  AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 22;
UPDATE fish_paint SET weight = 22
WHERE loc = '铜湖' AND fish_key = 'n_carp'
  AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 22;
UPDATE brush_weight_preset SET weight = 22
WHERE loc = '铜湖' AND fish_key = 'n_carp' AND weight < 22;

UPDATE fish_weight_override SET weight = 16
WHERE loc = '铜湖' AND fish_key IN ('din_l_carp', 'o_ogon')
  AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 16;
UPDATE fish_paint SET weight = 16
WHERE loc = '铜湖' AND fish_key IN ('din_l_carp', 'o_ogon')
  AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 16;
UPDATE brush_weight_preset SET weight = 16
WHERE loc = '铜湖' AND fish_key IN ('din_l_carp', 'o_ogon') AND weight < 16;

UPDATE fish_weight_override SET weight = 14
WHERE loc = '铜湖' AND fish_key = 's_freaks'
  AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 14;
UPDATE fish_paint SET weight = 14
WHERE loc = '铜湖' AND fish_key = 's_freaks'
  AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 14;
UPDATE brush_weight_preset SET weight = 14
WHERE loc = '铜湖' AND fish_key = 's_freaks' AND weight < 14;

UPDATE fish_weight_override SET weight = 9
WHERE loc = '铜湖' AND fish_key = 'kohaku'
  AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 9;
UPDATE fish_paint SET weight = 9
WHERE loc = '铜湖' AND fish_key = 'kohaku'
  AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 9;
UPDATE brush_weight_preset SET weight = 9
WHERE loc = '铜湖' AND fish_key = 'kohaku' AND weight < 9;

UPDATE fish_weight_override SET weight = 8
WHERE loc = '铜湖' AND fish_key = 'yotsushiro'
  AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 8;
UPDATE fish_paint SET weight = 8
WHERE loc = '铜湖' AND fish_key = 'yotsushiro'
  AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 8;
UPDATE brush_weight_preset SET weight = 8
WHERE loc = '铜湖' AND fish_key = 'yotsushiro' AND weight < 8;

UPDATE fish_weight_override SET weight = 7
WHERE loc = '铜湖' AND fish_key IN ('hi_utsri', 'n_asagi')
  AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 7;
UPDATE fish_paint SET weight = 7
WHERE loc = '铜湖' AND fish_key IN ('hi_utsri', 'n_asagi')
  AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 7;
UPDATE brush_weight_preset SET weight = 7
WHERE loc = '铜湖' AND fish_key IN ('hi_utsri', 'n_asagi') AND weight < 7;

UPDATE fish_weight_override SET weight = 6
WHERE loc = '铜湖' AND fish_key IN ('din_n_carp', 'm_goshiki')
  AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 6;
UPDATE fish_paint SET weight = 6
WHERE loc = '铜湖' AND fish_key IN ('din_n_carp', 'm_goshiki')
  AND updated_by IN ('fish_config_all_geo_20261217', 'admin') AND weight < 6;
UPDATE brush_weight_preset SET weight = 6
WHERE loc = '铜湖' AND fish_key IN ('din_n_carp', 'm_goshiki') AND weight < 6;
