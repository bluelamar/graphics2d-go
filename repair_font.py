# -*- coding: utf-8 -*-

"""
repair_font can be used to repair (typically opensource) ttf's.

Example error seen when testing a font:

$ go run ./examples/text.go 
panic: sfnt: invalid hmtx table

goroutine 1 [running]:
main.main()
	/Users/marklakes/projs/graphics2d-go/examples/text.go:17 +0x37c

Then after running this script:

$ repair_font.py examples/African-l6d.ttf

Then use the repaired font file successfully: examples/African-l6d-repaired.ttf

"""

import argparse
from pathlib import Path

from fontTools.ttLib import TTFont

parser = argparse.ArgumentParser(description="Repair a TrueType font's hmtx table.")
parser.add_argument("source", type=Path, help="path to the source TTF file")
args = parser.parse_args()

output = args.source.with_name(f"{args.source.stem}-repaired{args.source.suffix}")
font = TTFont(args.source, lazy=False)
font["hmtx"].metrics
font.save(output)
print(f"Saved repaired font to {output}")

