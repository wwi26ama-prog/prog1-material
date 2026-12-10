package aufgabe3

import "fmt"

func ExampleCountPeaks() {
	l1 := []int{1, 3, 2, 5, 4}
	l2 := []int{1, 2, 3, 4}
	l3 := []int{5, 1, 5}
	l4 := []int{1, 5, 5, 1}
	l5 := []int{0, 2, 0, 2, 0, 2}
	l6 := []int{-3, -1, -2}
	l7 := []int{7}
	l8 := []int{}

	fmt.Println(CountPeaks(l1))
	fmt.Println(CountPeaks(l2))
	fmt.Println(CountPeaks(l3))
	fmt.Println(CountPeaks(l4))
	fmt.Println(CountPeaks(l5))
	fmt.Println(CountPeaks(l6))
	fmt.Println(CountPeaks(l7))
	fmt.Println(CountPeaks(l8))

	// Output:
	// 2
	// 0
	// 0
	// 0
	// 2
	// 1
	// 0
	// 0
}
