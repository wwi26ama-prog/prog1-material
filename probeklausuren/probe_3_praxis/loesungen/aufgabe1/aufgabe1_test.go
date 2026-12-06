package aufgabe1

import (
	"fmt"
)

func ExampleEvenSuffix() {
	l1 := []int{1, 7, 3, 2, 5, 10, 4, 6}
	l2 := []int{2, 4, 6}
	l3 := []int{2, 4, 6, 7}
	l4 := []int{1, 3, 5}
	l5 := []int{-2, 3, -4, 0}
	l6 := []int{}

	fmt.Println(EvenSuffix(l1))
	fmt.Println(EvenSuffix(l2))
	fmt.Println(EvenSuffix(l3))
	fmt.Println(EvenSuffix(l4))
	fmt.Println(EvenSuffix(l5))
	fmt.Println(EvenSuffix(l6))

	// Output:
	// [10 4 6]
	// [2 4 6]
	// []
	// []
	// [-4 0]
	// []
}
