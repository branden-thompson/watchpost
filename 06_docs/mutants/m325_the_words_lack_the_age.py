import pathlib
# 0.19.0 FR-5.1: the words say the field's age.
# Killed by TestTheFieldsAgeIsAlwaysSaid.
p = pathlib.Path('modes/tty/mapview/map_prop_update.go'); s = p.read_text()
old = 'words := snapshotWords(*snap, mm.mapPane.propLayer) + " · " + age //'
assert old in s, 'm325'
p.write_text(s.replace(old, 'words := snapshotWords(*snap, mm.mapPane.propLayer) + age[:0] //'))
