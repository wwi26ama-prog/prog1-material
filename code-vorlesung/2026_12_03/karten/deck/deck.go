package deck

import (
	"2026_12_03/karten/card"
	"2026_12_03/karten/rank"
	"2026_12_03/karten/suit"
	"math/rand/v2"
)

type Deck struct {
	Cards []card.Card
}

func New32() Deck {
	d := Deck{Cards: []card.Card{}}

	for r := rank.Sieben; r <= rank.Ass; r++ {
		for s := suit.Karo; s <= suit.Kreuz; s++ {
			c := card.New(r, s)
			d.Cards = append(d.Cards, c)
		}
	}

	return d
}

func (d *Deck) Shuffle() {
	newCards := []card.Card{d.Cards[0]}

	for _, c := range d.Cards[1:] {
		newPosition := rand.IntN(len(newCards))

		backup := make([]card.Card, len(newCards[newPosition:]))
		copy(backup, newCards[newPosition:])

		newCards = append(newCards[:newPosition], c)
		newCards = append(newCards, backup...)
	}

	d.Cards = newCards
}
