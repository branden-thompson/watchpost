import pathlib
# 0.19.0 D-192: a weak band is drawn ◌.
# Killed by TestAClosedBandIsDrawnByItsKind.
p = pathlib.Path('modes/tty/mapview/map_prop_chart.go'); s = p.read_text()
old = '\t\t\tg = render.Tint(mm.mark(propWeakGlyph, e), render.Tok(render.KeyChipMuted))'
assert old in s, 'm227'
p.write_text(s.replace(old, '\t\t\tg = render.Tint(mm.mark(propAbsorbedGlyph, e), render.Tok(render.KeyChipMuted))'))
