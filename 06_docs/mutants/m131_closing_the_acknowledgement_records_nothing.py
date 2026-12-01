import pathlib
# W2.5 (FR-11.2, A-9): closing it records the wording's version.
# Killed by TestClosingTheAcknowledgementRecordsItSeen.
p = pathlib.Path("modes/tty/mapview/map_prop_ack.go"); s = p.read_text()
old = '\tmm.ackSeen = propAckVersion\n\treturn mm, nil, MapWant{Close: true, Then: MapStepAckAsk}'
assert old in s, "m131"
p.write_text(s.replace(old, '\treturn mm, nil, MapWant{Close: true, Then: MapStepAckAsk}'))
