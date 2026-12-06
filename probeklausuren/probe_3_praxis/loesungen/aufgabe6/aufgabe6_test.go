package aufgabe6

import "fmt"

func ExampleDuplicates() {
	l1 := []int{1, 2, 3}
	l2 := []int{1, 2, 3, 1}
	l3 := []int{3, 1, 2, 3, 1, 3}
	l4 := []int{5, 5, 5, 5}
	l5 := []int{}

	fmt.Println(Duplicates(l1))
	fmt.Println(Duplicates(l2))
	fmt.Println(Duplicates(l3))
	fmt.Println(Duplicates(l4))
	fmt.Println(Duplicates(l5))

	// Output:
	// []
	// [1]
	// [3 1]
	// [5]
	// []
}
