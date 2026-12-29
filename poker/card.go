package poker

import "math/rand"

type Card struct {
	Suit  string `json:"suit"`
	Value int    `json:"value"`
	Name  string `json:"name"`
}

type Deck struct {
	Cards []Card
}

func NewDeck() *Deck {
	suits := []string{"Hearts", "Diamonds", "Clubs", "Spades"}
	values := map[int]string{2: "2", 3: "3", 4: "4", 5: "5", 6: "6", 7: "7", 8: "8", 9: "9", 10: "T", 11: "J", 12: "Q", 13: "K", 14: "A"}
	cards := make([]Card, 0, len(suits)*len(values))

	for _, suit := range suits {
		for i := 2; i < 15; i++ {
			cards = append(cards, Card{Suit: suit, Value: i, Name: values[i]})
		}
	}

	return &Deck{Cards: cards}
}

func (d *Deck) Shuffle() {
	// Implement a shuffle algorithm here (e.g., Fisher-Yates shuffle)
	for i := len(d.Cards) - 1; i > 0; i-- {
		j := rand.Intn(i + 1)
		d.Cards[i], d.Cards[j] = d.Cards[j], d.Cards[i]
	}
}

func (d *Deck) Draw() *Card {
	if len(d.Cards) == 0 {
		return nil
	}

	card := d.Cards[len(d.Cards)-1]
	d.Cards = d.Cards[:len(d.Cards)-1]
	return &card
}
