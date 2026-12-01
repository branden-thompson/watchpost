import pathlib
# 0.19.0 FR-3.6 (D-127): after a refresh the words say when they were updated.
# Killed by TestARefreshIsSaidOnce.
p = pathlib.Path('modes/tty/mapview/map_prop_words.go'); s = p.read_text()
old = '\tif mm.mapPane.propSess.applied > 1 {\n'
assert old in s, 'm331'
p.write_text(s.replace(old, '\tif mm.mapPane.propSess.applied > 99 {\n'))
