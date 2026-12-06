package aufgabe3

import "fmt"

func ExampleCountPalindromes() {
	l1 := []string{"otto", "hallo", "anna", "Otto", "rentner"}
	l2 := []string{"abc", "de"}
	l3 := []string{"", "a", "aa", "ab"}
	l4 := []string{}

	fmt.Println(CountPalindromes(l1))
	fmt.Println(CountPalindromes(l2))
	fmt.Println(CountPalindromes(l3))
	fmt.Println(CountPalindromes(l4))

	// Output:
	// 3
	// 0
	// 3
	// 0
}
