import pathlib
# 0.19.3 D-360 (A-107 (10)): under Reduce motion a pressed chip's mark is steady.
# Killed by TestReduceMotionMakesTheBlinksSteady.
p = pathlib.Path('modes/tty/internal/controls/chips.go'); s = p.read_text()
old = '\tif reduce {\n\t\treturn frame.ClockOf(now).Add(steadyMark)'
assert s.count(old) == 1, 'm620'
p.write_text(s.replace(old, '\tif false {\n\t\treturn frame.ClockOf(now).Add(steadyMark)', 1))
