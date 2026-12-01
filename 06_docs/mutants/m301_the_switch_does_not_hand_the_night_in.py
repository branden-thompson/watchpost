import pathlib
# 0.19.0 D-199: switching Day / night hands the night in at once.
# Killed by TestDayNightIsAMapDetailOption.
p = pathlib.Path('modes/tty/mapview/map_boxes.go'); s = p.read_text()
old = "\treturn mm.setNight(e) // Day / night is the map's own overlay (0.19.0 D-199)"
assert old in s, 'm301'
p.write_text(s.replace(old, "\treturn mm // Day / night is the map's own overlay (D-199)"))
