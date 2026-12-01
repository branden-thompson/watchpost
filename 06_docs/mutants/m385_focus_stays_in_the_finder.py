import pathlib
# 0.19.0 FR-1.10: focus returns to the map once a place is found.
# Killed by TestFocusReturnsAfterAFind.
p = pathlib.Path('modes/tty/mapview/map_prop_find.go'); s = p.read_text()
old = '\tif e.Window == WindowPropFind {\n\t\treturn mm, nil, Want{Close: true, Then: StepFoundRecentre} // focus back on the map (0.19.0 FR-1.10), then the place\n'
assert old in s, 'm385'
p.write_text(s.replace(old, '\tif false && e.Window == WindowPropFind {\n\t\treturn mm, nil, Want{Close: true, Then: StepFoundRecentre} // focus back on the map (0.19.0 FR-1.10), then the place\n'))
