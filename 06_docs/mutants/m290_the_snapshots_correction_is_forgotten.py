import pathlib
# 0.19.0 D-105: the snapshot shown keeps the correction it was asked with.
# Killed by TestTheNoReadingsCorrectionIsASetting.
p = pathlib.Path('modes/tty/mapview/map_prop_update.go'); s = p.read_text()
old = 'mm.mapPane.propSnap, mm.mapPane.propSnapCorrect = &snap, v.correct'
assert old in s, 'm290'
p.write_text(s.replace(old, 'mm.mapPane.propSnap, mm.mapPane.propSnapCorrect = &snap, false'))
