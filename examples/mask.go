package main

import (
	"log"

	"github.com/bluelamar/graphics2d-go/g2d"
)

func main() {
	im, err := g2d.LoadImage("examples/baboon.png")
	if err != nil {
		log.Fatal(err)
	}

	dc := g2d.NewContext(512, 512)
	dc.DrawRoundedRectangle(0, 0, 512, 512, 64)
	dc.Clip()
	dc.DrawImage(im, 0, 0)
	dc.SavePNG("mask_out.png")
	dc.SaveJPG("mask_out.jpg", 75)
}

