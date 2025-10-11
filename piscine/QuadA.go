package piscine

import "fmt"

func QuadA(x, y int) {
	if x <= 0 || y <= 0 {
		return
	}

	// --- Top row ---
	if x == 1 {
		fmt.Println("o")
	} else {
		fmt.Print("o")
		for i := 0; i < x-2; i++ {
			fmt.Print("-")
		}
		fmt.Println("o")
	}

	// --- Middle rows ---
	for row := 0; row < y-2; row++ {
		if x == 1 {
			fmt.Println("|")
		} else {
			fmt.Print("|")
			for i := 0; i < x-2; i++ {
				fmt.Print(" ")
			}
			fmt.Println("|")
		}
	}

	// --- Bottom row ---
	if y > 1 {
		if x == 1 {
			fmt.Println("o")
		} else {
			fmt.Print("o")
			for i := 0; i < x-2; i++ {
				fmt.Print("-")
			}
			fmt.Println("o")
		}
	}
}
