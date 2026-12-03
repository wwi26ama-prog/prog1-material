package karten

import (
	"2026_12_03/karten/rank"
	"2026_12_03/karten/suit"
	"fmt"
)

func Example() {
	kreuz := suit.Kreuz
	dame := rank.Dame

	fmt.Println(kreuz)
	fmt.Println(dame)

	// Output:
	// ♣
	// D
}
