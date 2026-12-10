package subslices

import "fmt"

func Example() {

	s := "Hallo_Welt"

	fmt.Println(s)
	fmt.Println(s[:4])
	fmt.Println(s[2:])
	fmt.Println(s[2:4])

	// Den 7. Buchstaben übrig lassen
	fmt.Println(s[6:7])

	// Output:
	// Hallo_Welt
	// Hall
	// llo_Welt
	// ll
	// W
}
