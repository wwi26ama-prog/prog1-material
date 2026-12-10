package aufgabe2

import "fmt"

func ExampleSwapPairs() {

	fmt.Println(SwapPairs("abcdef"))
	fmt.Println(SwapPairs("Hallo"))
	fmt.Println(SwapPairs("Go"))
	fmt.Println(SwapPairs("aabb"))
	fmt.Println(SwapPairs("x"))
	fmt.Println(SwapPairs(""))

	// Output:
	// badcfe
	// aHllo
	// oG
	// aabb
	// x
	//
}
