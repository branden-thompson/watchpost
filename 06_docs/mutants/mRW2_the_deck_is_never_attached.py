import pathlib
# 0.19.6 D-96: the root keeps the program and never hands it to the deck, so
# the first publish reaches a deck with no severe index, and the player plays
# with no program and no air gate.
# Killed by TestTheRootTellsTheDeckWhenTheStationMovesAndAttaches.
p = pathlib.Path('app/dashboard.go'); s = p.read_text()
old = '\tlp.deck.Attach(p)\n'
assert s.count(old) == 1, 'mRW2'
p.write_text(s.replace(old, '', 1))
