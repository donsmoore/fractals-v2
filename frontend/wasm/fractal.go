package main

import (
	"math"
	"math/cmplx"
	"math/rand"
	"syscall/js"
	"time"
)

var (
	fractalMode     = "mandelbrot"
	colorScheme     = "classic"
	colorCycleOn    = false
	colorCyclePhase = 0.0
	juliaConstRe    = -0.70176
	juliaConstIm    = -0.3842
	randomFreq      = [3]float64{2.1, 2.8, 3.5}
	randomPhase     = [3]float64{0.0, 0.4, 0.8}
	randomShift     = [3]float64{0.0, 0.2, 0.4}
)

func init() {
	rand.Seed(time.Now().UnixNano())
	refreshRandomPalette()
}

// Compute generates a linear RGBA buffer for the requested viewport.
func Compute(width, height int, centerX, centerY, scale float64, maxIter int) []uint8 {
	if width <= 0 || height <= 0 {
		return []uint8{}
	}
	if maxIter <= 0 {
		maxIter = 500
	}
	if scale <= 0 {
		scale = 3.5
	}

	buffer := make([]uint8, width*height*4)
	aspect := float64(height) / float64(width)
	horizSpan := scale
	vertSpan := scale * aspect
	startX := centerX - horizSpan/2
	startY := centerY - vertSpan/2
	stepX := horizSpan / float64(width)
	stepY := vertSpan / float64(height)

	idx := 0
	for py := 0; py < height; py++ {
		cy := startY + float64(py)*stepY
		for px := 0; px < width; px++ {
			cx := startX + float64(px)*stepX
			iter := iteratePoint(cx, cy, maxIter)
			r, g, b, a := colorize(iter, maxIter)
			buffer[idx+0] = r
			buffer[idx+1] = g
			buffer[idx+2] = b
			buffer[idx+3] = a
			idx += 4
		}
	}

	return buffer
}

func iteratePoint(cx, cy float64, maxIter int) int {
	var z complex128
	c := complex(cx, cy)

	if fractalMode == "julia" {
		z = c
		c = complex(juliaConstRe, juliaConstIm)
	}

	for i := 0; i < maxIter; i++ {
		if cmplx.Abs(z) > 2 {
			return i
		}
		z = z*z + c
	}

	return maxIter
}

func colorize(iter, maxIter int) (uint8, uint8, uint8, uint8) {
	if iter >= maxIter {
		return 5, 5, 12, 255
	}

	t := float64(iter) / float64(maxIter)
	offset := 0.0
	phase := colorCyclePhase
	if colorCycleOn {
		offset = math.Mod(colorCyclePhase/(2*math.Pi), 1)
	}

	switch colorScheme {
	case "fire":
		return firePalette(t, offset)
	case "ice":
		return icePalette(t, offset)
	case "psychedelic":
		return psychedelicPalette(t, phase)
	case "random":
		return randomPalette(t, phase)
	case "rainbow":
		return rainbowPalette(t, offset)
	default:
		return classicPalette(t, offset)
	}
}

func classicPalette(t, offset float64) (uint8, uint8, uint8, uint8) {
	hue := paletteHue(t, offset, 0.55, 1.0, 2.5)
	sat := clamp01(0.55 + 0.35*(1-math.Abs(0.5-math.Mod(t*2, 1))*2))
	val := clamp01(0.6 + 0.35*(1-math.Pow(t, 0.35)))
	r, g, b := hsvToRGB(hue, sat, val)
	return r, g, b, 255
}

func firePalette(t, offset float64) (uint8, uint8, uint8, uint8) {
	hue := paletteHue(t, offset, 0.0, 0.12, 4)
	sat := clamp01(0.8 + 0.15*(1-math.Pow(t, 0.3)))
	val := clamp01(0.65 + 0.35*(1-math.Pow(t, 0.5)))
	r, g, b := hsvToRGB(hue, sat, val)
	return r, g, b, 255
}

func icePalette(t, offset float64) (uint8, uint8, uint8, uint8) {
	hue := paletteHue(t, offset, 0.45, 0.65, 4)
	sat := clamp01(0.45 + 0.35*math.Sin(t*math.Pi))
	val := clamp01(0.7 + 0.25*(1-math.Abs(0.5-math.Mod(t*2, 1))*2))
	r, g, b := hsvToRGB(hue, sat, val)
	return r, g, b, 255
}

func rainbowPalette(t, offset float64) (uint8, uint8, uint8, uint8) {
	hue := math.Mod(t*3+offset, 1)
	r, g, b := hsvToRGB(hue, 0.85, 1)
	return r, g, b, 255
}

func psychedelicPalette(t, phase float64) (uint8, uint8, uint8, uint8) {
	r := uint8((math.Sin(6*math.Pi*t+phase) + 1) * 127.5)
	g := uint8((math.Sin(8*math.Pi*t+phase+2*math.Pi/3) + 1) * 127.5)
	b := uint8((math.Sin(10*math.Pi*t+phase+4*math.Pi/3) + 1) * 127.5)
	return r, g, b, 255
}

func randomPalette(t, phase float64) (uint8, uint8, uint8, uint8) {
	r := uint8((math.Sin(randomFreq[0]*2*math.Pi*(t+randomShift[0])+randomPhase[0]+phase) + 1) * 127.5)
	g := uint8((math.Sin(randomFreq[1]*2*math.Pi*(t+randomShift[1])+randomPhase[1]+phase) + 1) * 127.5)
	b := uint8((math.Sin(randomFreq[2]*2*math.Pi*(t+randomShift[2])+randomPhase[2]+phase) + 1) * 127.5)
	return r, g, b, 255
}

func refreshRandomPalette() {
	for i := 0; i < 3; i++ {
		randomFreq[i] = 1.5 + rand.Float64()*4
		randomPhase[i] = rand.Float64() * 2 * math.Pi
		randomShift[i] = rand.Float64()
	}
}

func paletteHue(t, offset, start, end, cycles float64) float64 {
	span := end - start
	if span < 0 {
		span += 1
	}
	return math.Mod(start+math.Mod(t*cycles+offset, 1)*span, 1)
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func hsvToRGB(h, s, v float64) (uint8, uint8, uint8) {
	h = math.Mod(h, 1)
	i := math.Floor(h * 6)
	f := h*6 - i
	p := v * (1 - s)
	q := v * (1 - f*s)
	t := v * (1 - (1-f)*s)

	var r, g, b float64
	switch int(i) % 6 {
	case 0:
		r, g, b = v, t, p
	case 1:
		r, g, b = q, v, p
	case 2:
		r, g, b = p, v, t
	case 3:
		r, g, b = p, q, v
	case 4:
		r, g, b = t, p, v
	default:
		r, g, b = v, p, q
	}

	return uint8(r * 255), uint8(g * 255), uint8(b * 255)
}

func computeWrapper(this js.Value, args []js.Value) interface{} {
	if len(args) < 6 {
		panic("compute requires width, height, centerX, centerY, scale, maxIter")
	}

	width := args[0].Int()
	height := args[1].Int()
	centerX := args[2].Float()
	centerY := args[3].Float()
	scale := args[4].Float()
	maxIter := args[5].Int()

	pixels := Compute(width, height, centerX, centerY, scale, maxIter)
	out := js.Global().Get("Uint8Array").New(len(pixels))
	js.CopyBytesToJS(out, pixels)
	return out
}

func setModeWrapper(this js.Value, args []js.Value) interface{} {
	if len(args) < 1 {
		return nil
	}

	mode := args[0].String()
	if mode != "julia" {
		fractalMode = "mandelbrot"
		return nil
	}

	fractalMode = "julia"
	if len(args) >= 3 {
		juliaConstRe = args[1].Float()
		juliaConstIm = args[2].Float()
	}
	return nil
}

func setPaletteWrapper(this js.Value, args []js.Value) interface{} {
	if len(args) < 1 {
		return nil
	}
	setPalette(args[0].String())
	return nil
}

func setPalette(name string) {
	switch name {
	case "fire", "ice", "psychedelic", "random", "classic", "rainbow":
		colorScheme = name
	default:
		colorScheme = "classic"
	}
	if colorScheme == "random" {
		refreshRandomPalette()
	}
}

func registerCallbacks() {
	js.Global().Set("goFractalCompute", js.FuncOf(computeWrapper))
	js.Global().Set("goFractalSetMode", js.FuncOf(setModeWrapper))
	js.Global().Set("goFractalSetPalette", js.FuncOf(setPaletteWrapper))
	js.Global().Set("goFractalSetColorCycle", js.FuncOf(setColorCycleWrapper))
	js.Global().Set("goFractalSetCyclePhase", js.FuncOf(setCyclePhaseWrapper))
}

func setColorCycleWrapper(this js.Value, args []js.Value) interface{} {
	if len(args) < 1 {
		return nil
	}
	colorCycleOn = args[0].Bool()
	if !colorCycleOn {
		colorCyclePhase = 0
	}
	return nil
}

func setCyclePhaseWrapper(this js.Value, args []js.Value) interface{} {
	if len(args) < 1 {
		return nil
	}
	colorCyclePhase = args[0].Float()
	return nil
}

func main() {
	registerCallbacks()
	select {}
}
