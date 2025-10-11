// add package name
package piscine
// import fmt for printing
import "fmt"
// write your function. Hint: func QuadC(x, y int) {
func QuadC(x, y int) {

// check if x or y are zero or negative
	if x <= 0 || y <= 0{
		// stop the function if invalid
		return
	}

// --- top row ---
// if width is 1 → print only "A"
	if x == 1{
		fmt.Println("A")
	} else {
		fmt.Println("A")
		for i:=0; i < x-2; i++ {
			fmt.Println("B")
		}
	}
// else:
//     print "A" first
//     print "B" (x-2) times
//     print "A" last, then go to a new line

// --- middle rows ---
// repeat (y-2) times
// if width is 1 → print only "B"
// else:
//     print left side "B"
//     print spaces (x-2) times
//     print right side "B" and go to new line

// --- bottom row ---
// only print if height > 1
// if width is 1 → print only "C"
// else:
//     print "C" first
//     print "B" (x-2) times
//     print "C" last and go to a new line

// close the function
```
