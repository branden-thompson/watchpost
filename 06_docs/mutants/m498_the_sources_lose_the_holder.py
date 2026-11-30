import pathlib
# 0.19.0 G1: the diagnostic sources are not handed the map data's wire count (0.19.6 D-22).
# Killed by TestThePropagationClientsWireBytesReachTheCounters.
p = pathlib.Path('app/stats.go'); s = p.read_text()
old = ' wire: lp.maps, timings:'
assert s.count(old) == 1, 'm498'
p.write_text(s.replace(old, ' timings:', 1))
