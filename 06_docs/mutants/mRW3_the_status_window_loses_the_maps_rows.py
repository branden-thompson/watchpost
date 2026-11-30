import pathlib
# 0.19.6 A-32 (design AP-9, R-AP-1): the root builds [S]'s view without the map
# data's rows, so the Status window shows no map counters, no zone shapes and
# none of the map's problems.
# Killed by TestTheStatusWindowCarriesTheMapsRows.
p = pathlib.Path('app/stats.go'); s = p.read_text()
old = '\tlp.maps.FillStats(&st) // the map\'s rows'
assert s.count(old) == 1, 'mRW3'
p.write_text(s.replace(old, '\t_ = st // the map\'s rows', 1))
