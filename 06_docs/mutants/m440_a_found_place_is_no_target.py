import pathlib
# 0.19.0 D-204: on the Observer a place found joins the chart as a target row.
# Killed by TestAFoundPlaceIsAnsweredAndNotKept.
p = pathlib.Path('modes/tty/mapview/map_prop_chart.go'); s = p.read_text()
old = '\tif f := mm.mapPane.propFound; f != nil && !mm.propRole(e).target {\n'
assert old in s, 'm440'
p.write_text(s.replace(old, '\tif f := mm.mapPane.propFound; f != nil && false {\n'))
