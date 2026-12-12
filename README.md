# graphics2d-go
Library to render 2D graphics.

## Summary

Programatically generate 2D images as png or jpg.

It contains a utility to repair broken opensource ttf files.


### Shout out to **gg**

Shout out to `https://github.com/fogleman/gg.git` on which this implementation is based.
That project is a bit out of date and doesnt seem to be supported any longer.
That project uses Go's legacy github.com/golang/freetype library which is an incomplete, unmaintained port.
This library uses the official, actively maintained `golang.org/x/image/font/opentype`.
It handles modern OpenType and TrueType cmap tables **without** the following restriction:

cmap parser explicitly rejects any subtable where language != 0 with UnsupportedError("language: 1")

Example error output from the legacy `github.com/golang/freetype` library:
```
ttf: freetype: unsupported TrueType feature: language: 1
```


### Repairing broken **ttf** files

The **examples/African-l6d.ttf** is an opensource font that is broken.

Its horizontal metrics table (hmtx) is inconsistent: it declares 399 glyphs and 399 horizontal metrics, which requires 1,596 bytes, but the table is 1,600 bytes. The OpenType parser rejects that mismatch.

Example of processing the  opensource ttf `examples/African-l6d.ttf` produces this error:
```
$ go run ./examples/text.go
panic: sfnt: invalid hmtx table

goroutine 1 [running]:
main.main()
    /Users/marklakes/projs/graphics2d-go/examples/text.go:17 +0x37c
```

That **ttf** can be repaired from running the python script `repair_font.py`.
```
$ repair_font.py examples/African-l6d.ttf
```

Now use the repaired font file successfully: `examples/African-l6d-repaired.ttf`


## Installation

```bash
# To get the latest released Go client:
go get github.com/bluelamar/graphics2d-go@latest
```

