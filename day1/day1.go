package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func main() {
	solve()
}

func solve() {
	s := bufio.NewScanner(os.Stdin)

	// Kijkend naar de input zit het in de range 0-999. Kortom maken een array
	// waar elke index mapped op een ID.
	buff := make([]int, 1000)

	// Bevat de index van de 3 hoogste waardes in volgorde
	top3 := make([]int, 3)
	least3 := make([]int, 3)

	for s.Scan() {
		// Alle waardes zijn een getal dus skip error handling
		val64, _ := strconv.ParseInt(s.Text(), 10, 32)
		val := int(val64)
		buff[val]++
	}

	for i, v := range buff {
		if v == 0 {
			// ID komt niet voor dus skip dit
			continue
		}

		// Bereken en her organiseer top3
		if v > buff[top3[2]] {
			// Niet in de top3 maar groter dan de laagste waarde, vervang de
			// laagste waarde
			top3[2] = i
		}
		// Her organiseer de top3, kan zijn dat nummer twee nu nummer 1 is.
		if buff[top3[2]] > buff[top3[1]] {
			top3[2], top3[1] = top3[1], top3[2]
		}
		if buff[top3[1]] > buff[top3[0]] {
			top3[1], top3[0] = top3[0], top3[1]
		}

		// Berekend de least 3
		if v < buff[least3[2]] || buff[least3[2]] == 0 {
			least3[2] = i
		}
		// Her organiseer de least3, kan zijn dat nummer twee nu nummer 1 is.
		if buff[least3[2]] < buff[least3[1]] || buff[least3[1]] == 0 {
			least3[2], least3[1] = least3[1], least3[2]
		}
		if buff[least3[1]] < buff[least3[0]] || buff[least3[0]] == 0 {
			least3[1], least3[0] = least3[0], least3[1]
		}
	}

	fmt.Printf("Top 3:\n\t%d\n\t%d\n\t%d\n", top3[0], top3[1], top3[2])
	fmt.Printf("Multiplied: %d\n", top3[0]*top3[1]*top3[2])

	fmt.Printf("Least 3:\n\t%d\n\t%d\n\t%d\n", least3[0], least3[1], least3[2])
	fmt.Printf("Multiplied: %d\n", least3[0]*least3[1]*least3[2])
	fmt.Printf("DEBUG: 78: %d, 76: %d, 45: %d, 55: %dn", buff[78], buff[76], buff[45], buff[55])
}
