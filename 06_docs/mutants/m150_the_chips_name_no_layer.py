import pathlib
# 0.19.0 W2.4 (FR-1.14): the chips say the layer drawn.
# Killed by TestEachControlsStateIsSaid.
p = pathlib.Path('modes/tty/mapview/map_pane.go'); s = p.read_text()
old = '{actMapLayer, propLayerName(mm.mapPane.propLayer)}'
assert old in s, 'm150'
p.write_text(s.replace(old, '{actMapLayer, "Layer"}'))
