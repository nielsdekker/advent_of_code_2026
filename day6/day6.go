package main

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"
)

var data = parse(os.Stdin)
var gridData = make([]int, len(data))
var wh = int(math.Sqrt(float64(len(data))))

func main() {
	// Bepaal de start hoek
	for k, v := range data {
		// k 1112 is de juiste corner voor vraag 2 die matched met de
		// coördinaten.
		if len(v) == 2 && k == 1112 {
			fmt.Printf("Starting corner %d\n", k)
			gridData[0] = k
			gridData[1] = v[1]
			gridData[wh] = v[0]
			break
		}
	}

	determine := func(x int, y int) {
		if x+1 > wh || y+1 > wh {
			return
		}

		if gridData[x+y*wh] > 0 {
			// noop, al ingevuld
		} else if y == 0 {
			// Dit is een edge dus kijk naar de enige niet ingevulde waarde
			remaining := connRemaining(x-1, y)
			if len(remaining) == 1 {
				gridData[x+(y*wh)] = remaining[0]
			}
		} else if x == 0 {
			// Dit is een edge dus kijk naar de enige niet ingevulde waarde
			remaining := connRemaining(x, y-1)
			if len(remaining) == 1 {
				gridData[x+(y*wh)] = remaining[0]
			}
		} else {
			// Geen edge, kijk naar de waarde links en erboven
			unionValues := connIntersect(x, y)
			if len(unionValues) == 1 {
				gridData[x+(y*wh)] = unionValues[0]
			}
		}
	}

	for y := range wh {
		for x := range wh {
			determine(x, y)
			determine(x, y+1)
		}
	}

	fmt.Printf("wh: %d\n", wh)
	fmt.Printf("Center: %d\n", gridData[len(gridData)/2])

	// Voor dit, soms komt de map er in spiegelbeeld uit, gewoon 2-3 keer
	// draaien totdat coördinaten kloppen
	fmt.Printf("ID 1 = %d\n", getCoords(1))
	fmt.Printf("ID 2 = %d\n", getCoords(2))
	fmt.Printf("ID 3 = %d\n", getCoords(3))
	fmt.Printf("ID 2026 = %d\n", getCoords(2026))
}

func parse(in io.Reader) map[int][]int {
	output := map[int]map[int]struct{}{}
	s := bufio.NewScanner(in)

	for s.Scan() {
		line := s.Text()
		raw := strings.Split(line, "-")
		id, _ := strconv.Atoi(raw[0])

		for s := range strings.SplitSeq(raw[1], ",") {
			r, _ := strconv.Atoi(s)
			// Data is bidirectioneel, dus voeg beide lijntjes toe
			if _, ok := output[id]; !ok {
				output[id] = map[int]struct{}{}
			}
			if _, ok := output[r]; !ok {
				output[r] = map[int]struct{}{}
			}

			output[id][r] = struct{}{}
			output[r][id] = struct{}{}
		}
	}

	parsed := map[int][]int{}
	for k, v := range output {
		allC := []int{}
		for c := range v {
			allC = append(allC, c)
		}
		parsed[k] = allC
	}

	return parsed
}

func connRemaining(x int, y int) []int {
	conn := data[gridData[y*wh+x]]
	remaining := map[int]struct{}{}

	for _, c := range conn {
		remaining[c] = struct{}{}
	}

	if x > 0 {
		delete(remaining, gridData[y*wh+x-1])
	}
	if x+1 < wh {
		delete(remaining, gridData[y*wh+x+1])
	}
	if y > 0 {
		delete(remaining, gridData[(y-1)*wh+x])
	}
	if y+1 < wh {
		delete(remaining, gridData[(y+1)*wh+x])
	}

	remainingEdges := []int{}
	for k := range remaining {
		remainingEdges = append(remainingEdges, k)
	}

	return remainingEdges
}

func connIntersect(x int, y int) []int {
	conn1 := data[gridData[x-1+y*wh]]
	conn2 := data[gridData[x+(y-1)*wh]]
	exclude := gridData[x-1+(y-1)*wh]

	unionValues := []int{}
	for _, c1 := range conn1 {
		for _, c2 := range conn2 {
			if c1 == c2 && c1 != exclude {
				unionValues = append(unionValues, c1)
			}
		}
	}

	return unionValues
}

func getCoords(id int) []int {
	for i, g := range gridData {
		if g != id {
			continue
		}

		x := i % wh
		y := i / wh

		// Modifiers gebaseerd op de gegeven data
		return []int{x + 20, y + 26}
	}
	return []int{0, 0}
}
