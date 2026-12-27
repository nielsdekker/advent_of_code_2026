package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

type forest struct {
	raw    []bool
	width  int
	height int
}

func main() {
	b, _ := io.ReadAll(os.Stdin)
	f := toForest(string(b))
	fmt.Println(f.numSquaresWithRotation())
}

func toForest(input string) forest {
	f := forest{}
	f.width = strings.Index(input, "\n")

	for _, s := range input {
		if s != '.' && s != '#' {
			continue
		}

		f.raw = append(f.raw, s == '#')
	}

	f.height = len(f.raw) / f.width
	return f
}

func (f forest) isTree(x int, y int) bool {
	if x >= f.width || y >= f.height || x < 0 || y < 0 {
		return false
	}

	return f.raw[y*f.width+x]
}

func (f forest) numSquares() int {
	totalSquares := 0

	for y := range f.height {
		xTrees := []int{}
		for x := range f.width {
			if f.isTree(x, y) {
				xTrees = append(xTrees, x)
			}
		}

		for i := range len(xTrees) - 1 {
			currentX := xTrees[i]

			// Check of dit een vierkant is met de volgende x waardes
			for n := i + 1; n < len(xTrees); n++ {
				nextX := xTrees[n]
				distance := nextX - currentX

				if f.isTree(currentX, y+distance) && f.isTree(nextX, y+distance) {
					totalSquares++
				}
			}
		}
	}

	return totalSquares
}

func (f forest) numSquaresWithRotation() int {
	numSquares := 0

	for i := range len(f.raw) {
		if !f.raw[i] {
			continue
		}

		// Vind de volgende boom
		for n := i + 1; n < len(f.raw); n++ {
			if !f.raw[n] {
				continue
			}

			xi := i % f.width
			yi := i / f.height
			xn := n % f.width
			yn := n / f.height

			// Voorkomt dat hetzelfde vierkant meerdere keren geteld wordt
			if xn <= xi {
				continue
			}

			distX := xn - xi
			distY := yn - yi
			dist := distX + distY

			if f.isTree(
				xi-distY,
				yi+dist-distY,
			) && f.isTree(
				xi+distX-distY,
				yi+dist,
			) {
				// f.debugPrintSquare(
				// 	xi, yi,
				// 	xn, yn,
				// 	xi-distY, yi+dist-distY,
				// 	xi+distX-distY, yi+dist,
				// )
				numSquares++
			}
		}
	}

	return numSquares
}

func (f forest) debugPrintSquare(
	x1, y1,
	x2, y2,
	x3, y3,
	x4, y4 int,
) {
	output := make([]bool, len(f.raw))
	output[y1*f.width+x1] = true
	output[y2*f.width+x2] = true
	output[y3*f.width+x3] = true
	output[y4*f.width+x4] = true

	outputString := ""

	for y := range f.height {
		startI := y * f.width
		for i := range f.width {
			if output[startI+i] {
				outputString += "#"
			} else {
				outputString += "."
			}
		}
		outputString += "\n"
	}

	fmt.Printf("Found square: %d,%d -> %d,%d -> %d,%d -> %d,%d\n",
		x1, y1,
		x2, y2,
		x3, y3,
		x4, y4,
	)
	fmt.Println(outputString)
}
