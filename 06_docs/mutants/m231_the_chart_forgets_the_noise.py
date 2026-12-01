import pathlib
# 0.19.0 D-187: the chart's key carries the snapshot's options, its noise among them.
# Killed by TestTheChartIsAskedAnewForANewNoise.
p = pathlib.Path('modes/tty/mapview/map_prop_chart.go'); s = p.read_text()
old = 'made: mm.madeFromHeld(shown),'
assert s.count(old) == 1, 'm231'
p.write_text(s.replace(old, 'made: propMade{computed: shown.Computed, built: mm.mapPane.propBuilt},', 1))
