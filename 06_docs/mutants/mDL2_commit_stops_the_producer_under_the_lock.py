import pathlib
# 0.19.6 B6 (D-16, design AP-3.6): commit's section stops the deck's producer,
# whose StopProducer takes the deck's lock, the root's own by pointer, from
# another package - a deadlock on itself.
# Killed by TestCommitAndStopAllFinishUnderTheSharedLock and
# TestNoSectionUnderTheSharedLockTakesItOrLeavesItsPackage.
p = pathlib.Path('app/dashboard.go'); s = p.read_text()
old = '\tlp.watchRefs = append([]snapshot.LocationRef(nil), watch...)'
assert s.count(old) == 1, 'mDL2'
p.write_text(s.replace(old, '\tlp.deck.StopProducer()\n' + old, 1))
