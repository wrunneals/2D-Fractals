package renderer

import(
	"image"
	"image/color"
	"math"
	"runtime"
	"sync"
	"utils/palette"
)

const coloringMode string = "histogram"
const resX int = 1920 * 4
const resY int = 1080 * 4
const maxIter int = 50000
var scale float64
var center complex128
var aspectRatio float64

//Main function to be called to generate the image.
func RenderImage(s float64, c complex128) * image.RGBA{
	imgOut := image.NewRGBA(image.Rect(0, 0, resX, resY))
	aspectRatio = float64(resX) / float64(resY)
	scale = s
	center = c

	// Render by rows for each worker
	iterCounts := make([]float64, resX * resY)
	rows := make(chan int, resY)
	for y := 0; y < resY; y++ {
		rows <- y
	}
	close(rows)

	// Assign workers rows and get iteration counts for pixels
	var wg sync.WaitGroup
	for w := 0; w < runtime.NumCPU(); w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for y := range rows {
				for x := 0; x < resX; x++ {
					iterCounts[flatten(x, y)] = iteratePixel(x, y)
				}
			}
		}()
	}
	wg.Wait()
	
	// Generate histogram for iterations
	total := 0
	hist := make([]int, maxIter)
	for i := range iterCounts {
		result := iterCounts[i]
		if result < float64(maxIter) && result >= 0{
			hist[int(result)] ++
			total ++
		}
	}
	// Get running totals
	for i := 1; i < maxIter; i ++ {
		hist[i] += hist[i - 1]
	}

	// Get color by rows for each worker
	colorRows := make(chan int, resY)
	for y := 0; y < resY; y ++ {
		colorRows <- y
	}
	close(colorRows)

	// Generate/Color image
	for w := 0; w < runtime.NumCPU(); w ++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for y := range colorRows {
				for x := 0; x < resX; x ++ {
					imgOut.Set(x, y, getPixelColor(iterCounts[flatten(x, y)], hist, total))
				}
			}
		}()
	}
	wg.Wait()
	return imgOut
}

// Flattens a 2D array
func flatten(x, y int) int{
	return x + resX * y
}

// Maps a pixel to a point on the complex plane given a center and view
func mapPixel(x, y int) complex128{
	r := (real(center) - scale * aspectRatio / 2.0) + float64(x) / float64(resX) * scale * aspectRatio
	i := (imag(center) + scale / 2.0) - float64(y) / float64(resY) * scale
	return complex(r, i)
}

//Iterates over fractal formula and returns the escape value given a pixel point (x, y)
func iteratePixel(x, y int) float64{
	// Convert pixel to complex point
	c := mapPixel(x, y)
	
	// For power 2 mandelbrot only
	x0, y0 := real(c), imag(c)
	q := (x0-0.25)*(x0-0.25) + y0*y0
	if q*(q+x0-0.25) <= 0.25*y0*y0 || (x0+1)*(x0+1)+y0*y0 <= 0.0625 {
		return float64(-1)
	}

	// Iterate
	z := 0 + 0i
	bailout := 1024.0
	for i := 0; i < maxIter; i++ {
		mag2 := real(z) * real(z) + imag(z) * imag(z)
		if mag2 >= bailout * bailout {
			logZ := 0.5 * math.Log(mag2)
			// Smooth iteration count
			mu := float64(i) + 1 - math.Log2(logZ / math.Log(bailout))
			return math.Max(mu, 0)
		}
		z = z * z + c
	}
	return float64(-1)
}

func getPixelColor(mu float64, hist []int, total int) color.RGBA {
	if coloringMode == "escape" {
		return palette.GetEscapeColor(mu / float64(maxIter))
	}

	if int(mu) == -1 {
		return palette.GetPaletteColor(-1)
	}

	n := int(mu)
	frac := mu - float64(n)
	below := 0
	if n > 0 {
		below = hist[n-1]
	}

	return palette.GetPaletteColor((float64(below) + frac*float64(hist[n] - below)) / float64(total))
}