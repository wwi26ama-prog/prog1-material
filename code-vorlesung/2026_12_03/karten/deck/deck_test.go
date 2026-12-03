package deck

import "fmt"

func ExampleNew32() {
	d := New32()
	fmt.Println(len(d.Cards))

	c1 := d.Cards[0]
	c2 := d.Cards[1]
	c3 := d.Cards[2]
	c4 := d.Cards[3]

	fmt.Println(c1.Rank, c1.Suit)
	fmt.Println(c2.Rank, c2.Suit)
	fmt.Println(c3.Rank, c3.Suit)
	fmt.Println(c4.Rank, c4.Suit)

	// Output:
	// 32
	// 7 ♦
	// 7 ❤
	// 7 ♠
	// 7 ♣
}

func ExampleDeck_Shuffle() {
	d1 := New32()

	d1.Shuffle()

	// Anmerkung: Ein einfacher Smoke-Test wäre, jetzt einfach
	// Karten ausgeben zu lassen und manuell zu prüfen, ob da
	// gemischt wurde. Z.B.:

	// 	fmt.Println(d1.Cards[:3])

	// Für einen etwas sichereren Test prüfen wir zumindest,
	// ob die Anzahl der Karten noch stimmt:

	fmt.Println(len(d1.Cards))

	// Anschließend könnte man z.B. 10000 mal mischen und die
	// Verteilung analysieren, um genauer zu sehen,
	// ob Shuffle "gut genug" ist.

	// Output:
	// 32
}
