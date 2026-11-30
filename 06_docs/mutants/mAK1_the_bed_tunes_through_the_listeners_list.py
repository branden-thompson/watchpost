import pathlib
# The bed goes back to tuning through `tuneCallsign`, which searches the mount
# list the LISTENER's last tune left behind and returns in SILENCE when the
# callsign is not in it. The operator presses play, the row names the relay,
# and the station carries dead air (D-117).
p = pathlib.Path("app/internal/deck/bedrelay.go"); s = p.read_text()
old = """			dk.player.tuneResolved(chosen, relays)"""
assert old in s, "mAK1"
p.write_text(s.replace(old, """			dk.player.tuneCallsign(chosen.Callsign)
			_ = relays""", 1))
