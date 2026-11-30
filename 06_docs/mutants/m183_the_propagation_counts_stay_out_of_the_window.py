import pathlib
# D-169: the propagation client's asks are in the counters the Status window reads.
# Killed by TestThePropagationClientsAsksReachTheStatusWindow.
p = pathlib.Path('app/internal/mapdata/feeds.go'); s = p.read_text()
old = 'fd.tiles.stats(), fd.propagation.requestStats())'
assert old in s, 'm183'
p.write_text(s.replace(old, 'fd.tiles.stats())'))
