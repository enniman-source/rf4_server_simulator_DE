-- Migration 00155: Make Amur Sleeper (a.sleeper) strongly diurnal (near-silent at night).
-- Note: Insect bait selectivity (blocking sleeper/roach/crucian/gibel/tench/bream/ruffe/eel
-- from insects regardless of static companion_bait_fish rows) is enforced in gameserver
-- biological bait gates (lure_realism.go / fish_bite_gates.go / fishing_bait_rules.go).

UPDATE fish_ecology
   SET diel_curve = '[0.03,0.18,1.0,0.45]'
 WHERE fish_key = 'a.sleeper';
