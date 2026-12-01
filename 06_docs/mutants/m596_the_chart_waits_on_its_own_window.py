import pathlib
# 0.19.0 batch 80: a chart opened over a settling view waits for a settle that waits for it.
# Killed by TestAChartOpenedAsTheViewMovesIsWorkedOut.
p = pathlib.Path('modes/tty/mapview/map_prop_chart.go'); s = p.read_text()
old = '\tif mm.viewSettling() && mm.propRole(e).origin == propFromCentre && e.Window != MapModalPropChart {\n'
assert s.count(old) == 1, 'm596'
p.write_text(s.replace(old, '\tif mm.viewSettling() && mm.propRole(e).origin == propFromCentre {\n', 1))
