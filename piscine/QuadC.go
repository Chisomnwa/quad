package piscine

import "fmt"

// QuadC prints a rectangle pattern with letters A, B, and C.
func QuadC(x, y int) {
	if x <= 0 || y <= 0 {
		return
	}

	// --- Top row ---
	if x == 1 {
		fmt.Println("A")
	} else {
		fmt.Print("A")
		for i := 0; i < x-2; i++ {
			fmt.Print("B")
		}
		fmt.Println("A")
	}

	// --- Middle rows ---
	for row := 0; row < y-2; row++ {
		if x == 1 {
			fmt.Println("B")
		} else {
			fmt.Print("B")
			for i := 0; i < x-2; i++ {
				fmt.Print(" ")
			}
			fmt.Println("B")
		}
	}

	// --- Bottom row ---
	if y > 1 {
		if x == 1 {
			fmt.Println("C")
		} else {
			fmt.Print("C")
			for i := 0; i < x-2; i++ {
				fmt.Print("B")
			}
			fmt.Println("C")
		}
	}
}
