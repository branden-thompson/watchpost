import pathlib
# 0.19.5 Q9.3 (JM-8): a saved Setting's change marks the window for saving, or closing Settings loses it.
# Killed by TestAnArrowOnASavedSettingMarksItForSaving.
p = pathlib.Path('modes/tty/mapview/map_prefs.go'); s = p.read_text()
old = '\tmm.mapQuakeFeed = controls.CycleIn(quakeFeeds, controls.Itself, mm.mapQuakeFeed, forward)\n\treturn mm.wantTouched()\n'
assert s.count(old) == 1, 'm798'
p.write_text(s.replace(old, '\tmm.mapQuakeFeed = controls.CycleIn(quakeFeeds, controls.Itself, mm.mapQuakeFeed, forward)\n\treturn mm, MapWant{}\n', 1))
