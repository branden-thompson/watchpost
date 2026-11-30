import pathlib
# The operator's selection is read off `bedPick` — the INDEX — instead of the relay
# line that was actually tuned. `bedPick`'s zero value is a real relay, so a station
# nobody has touched reports its nearest transmitter as though the operator had
# selected it, and the row claims a tune that never happened.
p = pathlib.Path("app/internal/deck/bedrelay.go"); s = p.read_text()
old = """	dk.mu.Lock()
	defer dk.mu.Unlock()
	return dk.bedRelay
}"""
new = """	relays := dk.bedRelays()
	dk.mu.Lock()
	defer dk.mu.Unlock()
	if dk.bedPick >= len(relays) {
		return ""
	}
	return relayLine(relays[dk.bedPick])
}"""
assert old in s, "mY4"
p.write_text(s.replace(old, new, 1))
