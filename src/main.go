package main

import(
	"fmt"
	"image/jpeg"
	"os"
	"utils/renderer"
)

func main(){
	var opt jpeg.Options
	frames := 1000
	scale := 2.0
	center := -0.7746806106269039 + -0.1374168856037867i
	for i := 0; i < frames; i++{
		imgOut := renderer.RenderImage(scale, center)
		f, _ := os.Create(fmt.Sprintf("../output%d.jpg", i))
		opt.Quality = 100
		jpeg.Encode(f, imgOut, &opt)
		fmt.Println("Successfully rendered output", i, ":\n    Center: ", center, "\n    Scale: ", scale)
		scale = scale * 0.98
	}
}
