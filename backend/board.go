package main

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/png"
)

func decodeBoard(data []byte) (image.Image, error) {
	config, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	if config.Width <= 0 || config.Width > 2048 || config.Height <= 0 || config.Height > 2048 {
		return nil, errors.New("board dimensions outside allowed range")
	}
	return png.Decode(bytes.NewReader(data))
}

func findRows(board image.Image) []image.Rectangle {
	bounds := board.Bounds()
	minGap := min(12, max(4, (min(bounds.Dx(), bounds.Dy())+25)/50))
	var bands []image.Rectangle
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		left, right := bounds.Max.X, bounds.Min.X
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r, g, b, alpha := board.At(x, y).RGBA()
			if alpha-min(r, g, b) < 38*257 {
				continue
			}
			left, right = min(left, x), x+1
		}
		if right-left < 2 {
			continue
		}
		line := image.Rect(left, y, right, y+1)
		if n := len(bands); n > 0 && y-bands[n-1].Max.Y <= minGap {
			bands[n-1] = bands[n-1].Union(line)
		} else {
			bands = append(bands, line)
		}
	}

	fractionBars := make([]bool, len(bands))
	for i := 1; i+1 < len(bands); i++ {
		fractionBars[i] = isFractionBar(bands[i], bands[i-1], bands[i+1])
	}
	var rows []image.Rectangle
	for i, band := range bands {
		if i > 0 {
			prev := bands[i-1]
			gap := band.Min.Y - prev.Max.Y
			if fractionBars[i] || fractionBars[i-1] || isDetachedMark(prev, band, gap) {
				rows[len(rows)-1] = rows[len(rows)-1].Union(band)
				continue
			}
		}
		rows = append(rows, band)
	}
	return rows
}

// A close gap alone does not join two full steps. Small superscripts and
// subscripts can share a line with a taller, horizontally aligned expression.
func isDetachedMark(a, b image.Rectangle, gap int) bool {
	if a.Dy() > b.Dy() {
		a, b = b, a
	}
	return 2*a.Dy() <= b.Dy() && 3*a.Dx() <= b.Dx() && 3*gap <= a.Dy() &&
		a.Min.X < b.Max.X && b.Min.X < a.Max.X
}

func isFractionBar(bar, above, below image.Rectangle) bool {
	if bar.Dx() < 4*bar.Dy() {
		return false
	}
	for _, row := range []image.Rectangle{above, below} {
		overlap := min(row.Max.X, bar.Max.X) - max(row.Min.X, bar.Min.X)
		gap := max(bar.Min.Y-row.Max.Y, row.Min.Y-bar.Max.Y)
		if 2*overlap < row.Dx() || 2*bar.Dy() > row.Dy() || gap > row.Dy() {
			return false
		}
	}
	return true
}

func cropFormula(board image.Image, row image.Rectangle) ([]byte, error) {
	pad := max(12, (12*row.Dy()+50)/100)
	cropped := image.NewRGBA(image.Rect(0, 0, row.Dx()+2*pad, row.Dy()+2*pad))
	draw.Draw(cropped, cropped.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	draw.Draw(cropped, image.Rect(pad, pad, pad+row.Dx(), pad+row.Dy()), board, row.Min, draw.Over)
	var data bytes.Buffer
	err := (&png.Encoder{CompressionLevel: png.BestSpeed}).Encode(&data, cropped)
	return data.Bytes(), err
}
