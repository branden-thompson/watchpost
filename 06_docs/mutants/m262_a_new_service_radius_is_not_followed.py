import pathlib
# 0.19.0 D-195: an open map follows the station saved in Settings.
# Killed by TestASavedRadiusReachesTheOpenMap.
p = pathlib.Path('modes/tty/setup.go'); s = p.read_text()
old = '\tif moved {\n\t\td.mapModel = d.mapModel.StationMoved(d.mapEnv())\n'
assert old in s, 'm262'
p.write_text(s.replace(old, '\tif false {\n\t\td.mapModel = d.mapModel.StationMoved(d.mapEnv())\n'))
