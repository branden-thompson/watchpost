import pathlib
# Tab walks to the next group without asking whether this surface draws it, so on
# the console it lands in ALERTS - EVENTS or RELAY REPLAY — groups with no rows on
# screen. The focus is then somewhere the operator cannot see and the keyboard
# reads as dead (D-92).
#
# Re-pointed 2026-09-25 (0.18.0 D-62): tab now walks TABS, and the same defect is
# a tab's first row chosen without asking the surface - the console would land
# on the Maps tab, and Observer on the Broadcaster tab, whose rows it never draws.
#
# EQUIVALENT IN BEHAVIOUR since 0.18.0 D-70 (0.19.5 A-24): `shownOnSurface` is
# true for every row, so no behaviour test fails. It is CAUGHT by
# TestTheTreesKeepWhatTheCompilerDecided (tools/gcprobe), the call it deletes
# inlined at baseline (0.19.6 D-94). Kept, not retired: if a surface hides a
# row again, TestTheKeyboardNeverFocusesAHiddenRow can catch it.
p = pathlib.Path("modes/tty/setup_tabs.go"); s = p.read_text()
old = "if tabOfGroup(setupRowOf(id).group) == t && d.shownOnSurface(id) {"
new = "if tabOfGroup(setupRowOf(id).group) == t {"
assert old in s, "mAA4"
p.write_text(s.replace(old, new, 1))
