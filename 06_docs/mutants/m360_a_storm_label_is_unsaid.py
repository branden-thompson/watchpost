import pathlib
# 0.19.0 D-109: during a storm the hour ahead's label says typical may not hold.
# Killed by TestAStormSaysTypicalMayNotHold.
p = pathlib.Path('modes/tty/mapview/map_prop_ahead.go'); s = p.read_text()
old = '\tif propStorm(mm.mapPane.propSnap.Scales) {\n\t\tlabel +='
assert old in s, 'm360'
p.write_text(s.replace(old, '\tif false && propStorm(mm.mapPane.propSnap.Scales) {\n\t\tlabel +='))
