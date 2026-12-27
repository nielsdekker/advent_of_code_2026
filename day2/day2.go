package main

import (
	"fmt"
	"os"
	"slices"
)

var distMap = map[byte]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func main() {
	b := make([]byte, 1024)
	buf := []byte{}
	for {
		n, _ := os.Stdin.Read(b)
		if n == 0 {
			break
		}

		for _, bb := range b[0:n] {
			if _, ok := distMap[bb]; ok {
				buf = append(buf, bb)
			}
		}
	}

	solveOne(buf)
	solveTwo(buf)
}

func solveOne(buf []byte) {
	currentPos := byte('r')
	totalDistance := 0

	for _, v := range buf {
		totalDistance += distance(currentPos, v)
		currentPos = v
	}

	fmt.Printf("distance: %d\n", totalDistance)
}

func solveTwo(b []byte) {
	// Sorteer alles, praktisch komt dit neer op dat alle data als volgt
	// gesorteerd wordt in de volgende structuur: `rrvvbbggyyoo`. Dat is altijd
	// de grootste afstand.
	orderMap := map[byte]int{
		'r': 0,
		'v': 1,
		'b': 2,
		'g': 3,
		'y': 4,
		'o': 5,
	}

	slices.SortFunc(b, func(a byte, b byte) int {
		return orderMap[a] - orderMap[b]
	})

	solveOne(b)
}

func distance(currentPos byte, to byte) int {
	a, okA := distMap[currentPos]
	b, okB := distMap[to]

	if !okA || !okB {
		return 0
	}

	if b > a {
		return b - a
	} else {
		return 6 - (a - b)
	}
}
