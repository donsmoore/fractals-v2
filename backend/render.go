package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"math/big"
)

const (
	defaultTileSize = 256
	maxTileSize     = 512
)

// RenderParams encapsulates high-precision fractal tile inputs.
type RenderParams struct {
	CenterX   *big.Float
	CenterY   *big.Float
	Zoom      int
	Size      int
	MaxIter   int
	Precision uint
}

// RenderTile produces a PNG-encoded tile for the supplied parameters.
func RenderTile(ctx context.Context, params RenderParams) ([]byte, error) {
	if params.CenterX == nil || params.CenterY == nil {
		return nil, errors.New("center coordinates are required")
	}
	if params.Zoom <= 0 {
		return nil, errors.New("zoom must be positive")
	}

	size := params.Size
	if size == 0 {
		size = defaultTileSize
	}
	if size != 256 && size != 512 {
		return nil, fmt.Errorf("size %d is unsupported", size)
	}

	maxIter := params.MaxIter
	if maxIter <= 0 {
		maxIter = 4096
	}

	precision := params.Precision
	if precision == 0 {
		precision = calcPrecision(params.Zoom)
	}

	span := new(big.Float).SetPrec(precision).SetFloat64(3.5)
	span.Quo(span, new(big.Float).SetPrec(precision).SetFloat64(float64(params.Zoom)))
	pixelSize := new(big.Float).SetPrec(precision).Quo(span, new(big.Float).SetPrec(precision).SetFloat64(float64(size)))

	halfSpan := new(big.Float).SetPrec(precision).Quo(span, new(big.Float).SetPrec(precision).SetFloat64(2))
	left := new(big.Float).SetPrec(precision).Sub(params.CenterX, halfSpan)
	top := new(big.Float).SetPrec(precision).Add(params.CenterY, halfSpan)

	img := image.NewRGBA(image.Rect(0, 0, size, size))

	for py := 0; py < size; py++ {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}

		yOffset := new(big.Float).SetPrec(precision).Mul(pixelSize, new(big.Float).SetPrec(precision).SetFloat64(float64(py)))
		cy := new(big.Float).SetPrec(precision).Sub(top, yOffset)

		for px := 0; px < size; px++ {
			xOffset := new(big.Float).SetPrec(precision).Mul(pixelSize, new(big.Float).SetPrec(precision).SetFloat64(float64(px)))
			cx := new(big.Float).SetPrec(precision).Add(left, xOffset)

			iter := iterateBig(cx, cy, maxIter, precision)
			img.Set(px, py, colorForIter(iter, maxIter))
		}
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func calcPrecision(zoom int) uint {
	prec := 128 + zoom*4
	if prec > 4096 {
		prec = 4096
	}
	return uint(prec)
}

func iterateBig(cx, cy *big.Float, maxIter int, prec uint) int {
	zx := new(big.Float).SetPrec(prec)
	zy := new(big.Float).SetPrec(prec)
	zx2 := new(big.Float).SetPrec(prec)
	zy2 := new(big.Float).SetPrec(prec)
	sum := new(big.Float).SetPrec(prec)
	tmp := new(big.Float).SetPrec(prec)
	two := new(big.Float).SetPrec(prec).SetFloat64(2)
	four := new(big.Float).SetPrec(prec).SetFloat64(4)

	for i := 0; i < maxIter; i++ {
		zx2.Mul(zx, zx)
		zy2.Mul(zy, zy)
		sum.Add(zx2, zy2)
		if sum.Cmp(four) == 1 {
			return i
		}

		tmp.Sub(zx2, zy2)
		tmp.Add(tmp, cx)

		zy.Mul(zx, zy)
		zy.Mul(zy, two)
		zy.Add(zy, cy)

		zx.Set(tmp)
	}

	return maxIter
}

func colorForIter(iter, maxIter int) color.RGBA {
	if iter >= maxIter {
		return color.RGBA{5, 5, 12, 255}
	}

	t := float64(iter) / float64(maxIter)
	r := uint8(9 * (1 - t) * t * t * t * 255)
	g := uint8(15 * (1 - t) * (1 - t) * t * t * 255)
	b := uint8(8.5 * math.Sqrt(t) * 255)
	return color.RGBA{r, g, b, 255}
}
