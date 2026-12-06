package aufgabe2

import "fmt"

func ExampleCollapseRepeats() {

	fmt.Println(CollapseRepeats("aabccc"))
	fmt.Println(CollapseRepeats("Hallo"))
	fmt.Println(CollapseRepeats("abc"))
	fmt.Println(CollapseRepeats("aaaa"))
	fmt.Println(CollapseRepeats("abba"))
	fmt.Println(CollapseRepeats(""))

	// Output:
	// abc
	// Halo
	// abc
	// a
	// aba
	//
}
