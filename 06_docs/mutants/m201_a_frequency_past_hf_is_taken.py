import pathlib
# 0.19.0 FR-1.16, R-3.5: a frequency outside 1.8 to 30 MHz is refused.
# Killed by TestABadFrequencyIsSaidNotGuessed.
p = pathlib.Path('modes/tty/mapview/map_prop_freq.go'); s = p.read_text()
old = '\tif err != nil || !(v >= propFreqLow && v <= propFreqHigh) {\n'
assert old in s, 'm201'
p.write_text(s.replace(old, '\tif err != nil {\n'))
