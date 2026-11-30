import pathlib
# 0.19.6 D-95 (D-154): the root installs the moved station and never tells the
# deck, so a narrowed radius leaves the old fence on the rail and the bed
# offers the relays of the region the station has left.
# Killed by TestTheRootTellsTheDeckWhenTheStationMovesAndAttaches.
p = pathlib.Path('app/pool.go'); s = p.read_text()
old = '\tlp.deck.StationMoved(ctx)\n'
assert s.count(old) == 1, 'mRW1'
p.write_text(s.replace(old, '\t_ = ctx\n', 1))
