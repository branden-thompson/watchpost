import pathlib
# 0.19.0 W2.4, D-156: U asks for an update now.
# Killed by TestURefreshesNowUnderTheThrottle.
p = pathlib.Path('modes/tty/mapview/map_prop_draw.go'); s = p.read_text()
old = '\treturn mm.askPropagation(e)\n}'
assert old in s, 'm147'
p.write_text(s.replace(old, '\treturn mm, nil\n}'))
