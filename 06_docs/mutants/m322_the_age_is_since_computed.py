import pathlib
# 0.19.0 FR-5.1: the age is the oldest input's, never the time computed.
# Killed by TestTheAgeIsTheOldestInputs.
p = pathlib.Path('modes/tty/mapview/map_prop_update.go'); s = p.read_text()
old = '\tage = max(e.Now().Sub(oldest), 0)\n'
assert old in s, 'm322'
p.write_text(s.replace(old, '\tage = max(e.Now().Sub(s.Computed), oldest.Sub(oldest))\n'))
