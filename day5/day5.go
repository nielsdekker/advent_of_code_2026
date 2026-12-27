package main

import (
	"fmt"
	"strconv"
	"strings"
)

type operator func(int) int

func main() {
	operators := []operator{
		div(2),
		repl(0, 1),
		repl(1, 9),
		bksp(),
		mul(5),
		num(2),
		num(9),
		mul(8),
		oct(),
	}

	solveOne(operators)
	solveTwo(operators)
}

func solveOne(operators []operator) {
	results := map[int]struct{}{}

	for _, o1 := range operators {
		r1 := o1(0)
		results[r1] = struct{}{}

		for _, o2 := range operators {
			r2 := o2(r1)
			results[r2] = struct{}{}

			for _, o3 := range operators {
				r3 := o3(r2)
				results[r3] = struct{}{}
			}
		}
	}

	sum := 0
	for k := range results {
		sum += k
	}

	fmt.Printf("Total sum: %d\n", sum)
}

func solveTwo(operators []operator) {
	results := map[int]struct{}{}
	var keepClicking func(current int)
	keepClicking = func(current int) {
		for _, o := range operators {
			res := o(current)
			_, alreadyParsed := results[res]
			if res <= 9999 && !alreadyParsed {
				results[res] = struct{}{}
				keepClicking(res)
			}
		}
	}

	keepClicking(0)

	sum := 0
	for k := range results {
		sum += k
	}

	fmt.Printf("Total sum: %d\n", sum)
}

func num(mod int) operator {
	return func(input int) int {
		return input*10 + mod
	}
}

func mul(mod int) operator {
	return func(input int) int {
		return input * mod
	}
}

func div(mod int) operator {
	return func(input int) int {
		return input / mod
	}
}

func bksp() operator {
	return func(input int) int {
		return input / 10
	}
}

func repl(a int, b int) operator {
	aa := strconv.Itoa(a)
	bb := strconv.Itoa(b)

	return func(input int) int {
		asString := strconv.Itoa(input)
		asString = strings.ReplaceAll(asString, aa, bb)

		newValue, _ := strconv.Atoi(asString)
		return newValue
	}
}

func oct() operator {
	return func(input int) int {
		asString := strconv.FormatInt(int64(input), 8)
		newDisplay, _ := strconv.Atoi(asString)
		return newDisplay
	}
}
