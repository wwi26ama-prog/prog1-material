package aufgabe5

import "fmt"

func ExampleRect_Contains() {
	r := Rect{2, 1, 4, 3} // Ecken (2,1) und (6,4)

	fmt.Println(r.Contains(3, 2))
	fmt.Println(r.Contains(2, 1))
	fmt.Println(r.Contains(6, 4))
	fmt.Println(r.Contains(4, 4))
	fmt.Println(r.Contains(1, 2))
	fmt.Println(r.Contains(7, 2))
	fmt.Println(r.Contains(3, 0))
	fmt.Println(r.Contains(3, 5))
	fmt.Println(r.Contains(0, 0))

	p := Rect{-1, -1, 0, 0} // nur der Punkt (-1,-1)
	fmt.Println(p.Contains(-1, -1))
	fmt.Println(p.Contains(0, 0))

	// Output:
	// true
	// true
	// true
	// true
	// false
	// false
	// false
	// false
	// false
	// true
	// false
}
