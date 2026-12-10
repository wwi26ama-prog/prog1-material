package aufgabe6

import "fmt"

func ExampleSameElements() {
	l1 := []int{1, 2, 3}
	l2 := []int{3, 1, 2}
	l3 := []int{1, 1, 2}
	l4 := []int{1, 2, 2}
	l5 := []int{1, 2, 3, 3}
	l6 := []int{4, 1, 4}
	l7 := []int{1, 4, 4}
	l8 := []int{}

	fmt.Println(SameElements(l1, l2))
	fmt.Println(SameElements(l2, l1))
	fmt.Println(SameElements(l3, l4))
	fmt.Println(SameElements(l1, l5))
	fmt.Println(SameElements(l5, l1))
	fmt.Println(SameElements(l6, l7))
	fmt.Println(SameElements(l1, l8))
	fmt.Println(SameElements(l8, l8))

	// Output:
	// true
	// true
	// false
	// false
	// false
	// true
	// false
	// true
}
