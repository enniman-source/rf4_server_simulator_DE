-- Fix default v5 water layers for bottom-dwelling bivalves without touching custom admin overrides.
UPDATE fish_ecology
SET layer_min = 0.90, layer_pref = 0.98, layer_max = 1.0
WHERE fish_key = 'freshwater_mussel' AND profile_version = 5
  AND layer_min = 0.429 AND layer_pref = 0.609 AND layer_max = 0.849;

UPDATE fish_ecology
SET layer_min = 0.90, layer_pref = 0.98, layer_max = 1.0
WHERE fish_key = 'dreissena' AND profile_version = 5
  AND layer_min = 0.4192 AND layer_pref = 0.5992 AND layer_max = 0.8392;

UPDATE fish_ecology
SET layer_min = 0.90, layer_pref = 0.98, layer_max = 1.0
WHERE fish_key = 'chlamys_isl' AND profile_version = 5
  AND layer_min = 0.285 AND layer_pref = 0.6225 AND layer_max = 0.735;

UPDATE fish_ecology
SET layer_min = 0.90, layer_pref = 0.98, layer_max = 1.0
WHERE fish_key = 'mytilus_ed' AND profile_version = 5
  AND layer_min = 0.3159 AND layer_pref = 0.5909 AND layer_max = 0.7659;

UPDATE fish_ecology
SET layer_min = 0.90, layer_pref = 0.98, layer_max = 1.0
WHERE fish_key = 'ostrea_ed' AND profile_version = 5
  AND layer_min = 0.285 AND layer_pref = 0.6225 AND layer_max = 0.735;
