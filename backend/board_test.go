package main

import (
	"image"
	"image/color"
	"image/draw"
	"testing"
)

func TestCloseDiscriminantAndRootRows(t *testing.T) {
	board := image.NewRGBA(image.Rect(0, 0, 720, 340))
	draw.Draw(board, board.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	ink(board, image.Rect(25, 30, 665, 125))
	// The root line contains a numerator, a fraction bar, a denominator and
	// an equality beside the fraction, as on a handwritten solution.
	ink(board, image.Rect(130, 145, 245, 188))
	ink(board, image.Rect(110, 190, 265, 196))
	ink(board, image.Rect(165, 206, 210, 265))
	ink(board, image.Rect(30, 172, 105, 223))
	ink(board, image.Rect(270, 183, 390, 249))

	rows := findRows(board)
	if len(rows) != 2 || rows[0] != image.Rect(25, 30, 665, 125) ||
		rows[1] != image.Rect(30, 145, 390, 265) {
		t.Fatalf("want two separate lines, with the fraction intact; got %v", rows)
	}
}

func TestDetachedSuperscriptStaysWithFormula(t *testing.T) {
	board := boardFixture()
	ink(board, image.Rect(104, 55, 120, 79))
	ink(board, image.Rect(60, 85, 200, 150))
	if rows := findRows(board); len(rows) != 1 {
		t.Fatalf("a detached superscript should stay with its formula, got %v", rows)
	}
}
