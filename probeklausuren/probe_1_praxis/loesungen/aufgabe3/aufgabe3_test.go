package aufgabe3

import "fmt"

func ExampleLongestOddRun() {
	fmt.Println(LongestOddRun([]int{1, 2, 3, 4, 5, 6, 7}))
	fmt.Println(LongestOddRun([]int{2, 4, 6, 8}))
	fmt.Println(LongestOddRun([]int{1, 3, 5, 7}))
	fmt.Println(LongestOddRun([]int{1, 2, 3, 5, 7, 8, 9}))

	// Output:
	// 1
	// 0
	// 4
	// 3
}
