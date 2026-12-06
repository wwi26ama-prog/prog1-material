package aufgabe4

import "fmt"

func ExampleInterleave() {
	l1 := []int{1, 2, 3}
	l2 := []int{10, 20, 30}
	l3 := []int{7, 8, 9, 10, 11}
	l4 := []int{}

	fmt.Println(Interleave(l1, l2))
	fmt.Println(Interleave(l2, l1))
	fmt.Println(Interleave(l1, l3))
	fmt.Println(Interleave(l3, l1))
	fmt.Println(Interleave(l1, l4))
	fmt.Println(Interleave(l4, l4))

	// Output:
	// [1 10 2 20 3 30]
	// [10 1 20 2 30 3]
	// [1 7 2 8 3 9 10 11]
	// [7 1 8 2 9 3 10 11]
	// [1 2 3]
	// []
}
