package aufgabe5

import "fmt"

func ExampleDate_Before() {
	d1 := Date{24, 12, 2025}
	d2 := Date{1, 1, 2026}
	d3 := Date{31, 1, 2026}
	d4 := Date{25, 11, 2025}

	fmt.Println(d1.Before(d2))
	fmt.Println(d2.Before(d1))
	fmt.Println(d2.Before(d3))
	fmt.Println(d3.Before(d2))
	fmt.Println(d4.Before(d1))
	fmt.Println(d1.Before(d4))
	fmt.Println(d1.Before(d1))

	// Output:
	// true
	// false
	// true
	// false
	// true
	// false
	// false
}
