import pathlib
# 0.19.3 F-191 (A-107 (3)): under --ascii Help does not say the picture is braille.
# Killed by TestTheMapHelpSaysThePictureIsBraille.
p = pathlib.Path('modes/tty/mapview/map_api.go'); s = p.read_text()
old = '\tif ascii {\n\t\treturn notes\n\t}\n'
assert s.count(old) == 1, 'm608'
p.write_text(s.replace(old, '\tif ascii && false {\n\t\treturn notes\n\t}\n', 1))
