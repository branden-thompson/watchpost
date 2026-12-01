import pathlib
# 0.19.0 FR-3.6: the first answer is no refresh.
# Killed by TestARefreshIsSaidOnce.
p = pathlib.Path('modes/tty/mapview/map_prop_words.go'); s = p.read_text()
old = '\tif mm.mapPane.propSess.applied > 1 {\n'
assert old in s, 'm332'
p.write_text(s.replace(old, '\tif mm.mapPane.propSess.applied > 0 {\n'))
