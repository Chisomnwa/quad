package piscine

import "fmt"

// QuadB prints a rectangle pattern made with /, \, and *.
func QuadB(x, y int) {
	if x <= 0 || y <= 0 {
		return
	}

	// --- Top row ---
	if x == 1 {
		fmt.Println("/")
	} else {
		fmt.Print("/")
		for i := 0; i < x-2; i++ {
			fmt.Print("*")
		}
		fmt.Println("\\")
	}

	// --- Middle rows ---
	for row := 0; row < y-2; row++ {
		if x == 1 {
			fmt.Println("*")
		} else {
			fmt.Print("*")
			for i := 0; i < x-2; i++ {
				fmt.Print(" ")
			}
			fmt.Println("*")
		}
	}

	// --- Bottom row ---
	if y > 1 {
		if x == 1 {
			fmt.Println("\\")
		} else {
			fmt.Print("\\")
			for i := 0; i < x-2; i++ {
				fmt.Print("*")
			}
			fmt.Println("/")
		}
	}
}
