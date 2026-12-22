package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"

	"github.com/lucasb-eyer/go-colorful"
)

func main() {
	c1, _ := colorful.Hex("#fdffcc")
	c2, _ := colorful.Hex("#242a42")
	if err := blend(c1, c2, "colorblend.png"); err != nil {
		fmt.Println("Error:", err)
	}

	// These colors give invalid RGB colors in the HCL gradient.
	c1, _ = colorful.Hex("#eeef61")
	c2, _ = colorful.Hex("#1e3140")
	if err := blend(c1, c2, "clamped.png"); err != nil {
		fmt.Println("Error:", err)
	}
}

// blend draws c1 blended into c2 in several color spaces, one per row. Blocks
// with a color outside the sRGB gamut, which draw clamped, get a white corner.
func blend(c1, c2 colorful.Color, filename string) error {
	blocks := 10
	blockw := 40
	img := image.NewRGBA(image.Rect(0, 0, blocks*blockw, 7*40))

	for i := 0; i < blocks; i++ {
		t := float64(i) / float64(blocks-1)
		for row, c := range []colorful.Color{
			c1.BlendHsv(c2, t),
			c1.BlendLuv(c2, t),
			c1.BlendRgb(c2, t),
			c1.BlendLab(c2, t),
			c1.BlendHcl(c2, t),
			c1.BlendOkLab(c2, t),
			c1.BlendOkLch(c2, t),
		} {
			block := image.Rect(i*blockw, row*40, (i+1)*blockw, (row+1)*40)
			draw.Draw(img, block, &image.Uniform{c}, image.Point{}, draw.Src)
			if !c.IsValid() {
				markCorner(img, block)
			}
		}
	}

	f, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

// markCorner draws a white triangle in the top right corner of r.
func markCorner(img *image.RGBA, r image.Rectangle) {
	const size = 12
	for y := 0; y < size; y++ {
		for x := y; x < size; x++ {
			img.Set(r.Max.X-size+x, r.Min.Y+y, color.White)
		}
	}
}
