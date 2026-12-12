package main

import "fmt"
import "github.com/bluelamar/graphics2d-go/g2d"

func main() {
	const S = 1024
	dc := g2d.NewContext(S, S)
	dc.SetRGB(1, 1, 1)
	dc.Clear()
	dc.SetRGB(0, 0, 0)

	// ttf := "./examples/FranklinGothic.ttf"
	// ttf := "./examples/firstorder.ttf"
	ttf := "./examples/African-l6d-repaired.ttf"
	if err := dc.LoadFontFace(ttf, 96); err != nil {
		panic(err)
	}
	dc.DrawStringAnchored("Hello, world!", S/2, S/2, 0.5, 0.5)
	err := dc.SavePNG("text_out.png")
	if err != nil {
		fmt.Printf("SavePNG failed: %v\n", err)
	}

	err = dc.SaveJPG("text_out.jpg", 75)
	if err != nil {
		fmt.Printf("SaveJPG failed: %v\n", err)
	}

	//dc.LoadFontFace(ttf, fontSize)
	//dc.DrawStringWrapped(text, px, py, anchorX, anchorY, float64(opts.MaxWidth), 1.4, gg.AlignLeft)

}

