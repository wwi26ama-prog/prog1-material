package aufgabe1

import (
	"fmt"
)

func ExampleAscendingPrefix() {
	l1 := []int{1, 3, 5, 4, 6, 8}
	l2 := []int{2, 4, 6, 8}
	l3 := []int{2, 2, 3}
	l4 := []int{9, 7, 5}
	l5 := []int{-3, -1, 0, 7, 7}
	l6 := []int{}

	fmt.Println(AscendingPrefix(l1))
	fmt.Println(AscendingPrefix(l2))
	fmt.Println(AscendingPrefix(l3))
	fmt.Println(AscendingPrefix(l4))
	fmt.Println(AscendingPrefix(l5))
	fmt.Println(AscendingPrefix(l6))

	// Output:
	// [1 3 5]
	// [2 4 6 8]
	// [2]
	// [9]
	// [-3 -1 0 7]
	// []
}
