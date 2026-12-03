package suit

// Suit repräsentiert die Farbe einer Spielkarte.
type Suit int

const (
	Karo Suit = iota
	Herz
	Pik
	Kreuz
)

func (s Suit) String() string {
	symbols := [4]string{"♦", "❤", "♠", "♣"}

	return symbols[s]
}
