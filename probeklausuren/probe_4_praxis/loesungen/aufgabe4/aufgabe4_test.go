package aufgabe4

import "fmt"

func ExamplePickElements() {
	l1 := []int{10, 20, 30, 40}
	l2 := []int{3, 0, 0, 7}
	l3 := []int{0, 1, 2, 3}
	l4 := []int{-1, 4, 2}
	l5 := []int{}

	fmt.Println(PickElements(l1, l2))
	fmt.Println(PickElements(l1, l3))
	fmt.Println(PickElements(l3, l1))
	fmt.Println(PickElements(l1, l4))
	fmt.Println(PickElements(l1, l5))
	fmt.Println(PickElements(l5, l3))

	// Output:
	// [40 10 10]
	// [10 20 30 40]
	// []
	// [30]
	// []
	// []
}
