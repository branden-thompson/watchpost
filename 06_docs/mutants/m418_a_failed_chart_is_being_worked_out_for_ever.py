import pathlib
# 0.19.0 AX-9: a failed answer is not available, with the key that asks again.
# Killed by TestAFailedAnswerSaysHowToAskAgain.
p = pathlib.Path('modes/tty/mapview/map_prop_words.go'); s = p.read_text()
old = '\tif mm.propChartFailed(e) {\n\t\treturn []wordSentence{said("targets"'
assert old in s, 'm418'
p.write_text(s.replace(old, '\tif mm.propChartFailed(e) && false {\n\t\treturn []wordSentence{said("targets"'))
