import pathlib
# 0.19.0 D-193: on Observer the centre is the origin, never asked as a target.
# Killed by TestTheOriginFollowsTheUIMode.
p = pathlib.Path('modes/tty/mapview/map_prop_centre.go'); s = p.read_text()
old = 'if !ok || e.Window != MapModalMap || !mm.propRole(e).target {'
assert old in s, 'm251'
p.write_text(s.replace(old, 'if !ok || e.Window != MapModalMap {'))
