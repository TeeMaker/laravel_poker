package poker

import "testing"

func cardsOf(values ...int) []*Card {
	cards := make([]*Card, 0, len(values))
	for _, value := range values {
		cards = append(cards, &Card{Value: value})
	}
	return cards
}

func TestCompareHandsRanksCategories(t *testing.T) {
	ascending := []EvaluatedCards{
		{Cards: cardsOf(14, 13, 12, 11, 9)},
		{Cards: cardsOf(2, 2, 5, 4, 3), isPair: true},
		{Cards: cardsOf(3, 3, 2, 2, 4), isTwoPair: true},
		{Cards: cardsOf(2, 2, 2, 4, 3), isSet: true},
		{Cards: cardsOf(14, 5, 4, 3, 2), isStraight: true},
		{Cards: cardsOf(7, 5, 4, 3, 2), isFlush: true},
		{Cards: cardsOf(2, 2, 2, 3, 3), isFullHouse: true},
		{Cards: cardsOf(2, 2, 2, 2, 3), isQuads: true},
		{Cards: cardsOf(14, 5, 4, 3, 2), isStraight: true, isFlush: true},
	}

	for i, a := range ascending {
		for j, b := range ascending {
			want := 0
			if i > j {
				want = 1
			} else if i < j {
				want = -1
			}
			if got := CompareHands(a, b); got != want {
				t.Errorf("category %d vs %d: got %d, want %d", i, j, got, want)
			}
		}
	}
}

func TestCompareHandsBreaksTies(t *testing.T) {
	tests := map[string]struct{ winner, loser EvaluatedCards }{
		"high card last kicker": {
			EvaluatedCards{Cards: cardsOf(14, 12, 9, 6, 4)},
			EvaluatedCards{Cards: cardsOf(14, 12, 9, 6, 3)},
		},
		"pair beats higher kicker": {
			EvaluatedCards{Cards: cardsOf(9, 9, 4, 3, 2), isPair: true},
			EvaluatedCards{Cards: cardsOf(8, 8, 14, 13, 12), isPair: true},
		},
		"pair last kicker": {
			EvaluatedCards{Cards: cardsOf(9, 9, 14, 7, 4), isPair: true},
			EvaluatedCards{Cards: cardsOf(9, 9, 14, 7, 3), isPair: true},
		},
		"two pair higher top pair": {
			EvaluatedCards{Cards: cardsOf(13, 13, 2, 2, 3), isTwoPair: true},
			EvaluatedCards{Cards: cardsOf(12, 12, 11, 11, 14), isTwoPair: true},
		},
		"two pair kicker": {
			EvaluatedCards{Cards: cardsOf(13, 13, 2, 2, 5), isTwoPair: true},
			EvaluatedCards{Cards: cardsOf(13, 13, 2, 2, 4), isTwoPair: true},
		},
		"set second kicker": {
			EvaluatedCards{Cards: cardsOf(7, 7, 7, 14, 5), isSet: true},
			EvaluatedCards{Cards: cardsOf(7, 7, 7, 14, 4), isSet: true},
		},
		"six high straight beats wheel": {
			EvaluatedCards{Cards: cardsOf(6, 5, 4, 3, 2), isStraight: true},
			EvaluatedCards{Cards: cardsOf(14, 5, 4, 3, 2), isStraight: true},
		},
		"flush last card": {
			EvaluatedCards{Cards: cardsOf(14, 12, 9, 6, 4), isFlush: true},
			EvaluatedCards{Cards: cardsOf(14, 12, 9, 6, 3), isFlush: true},
		},
		"full house pair": {
			EvaluatedCards{Cards: cardsOf(7, 7, 7, 4, 4), isFullHouse: true},
			EvaluatedCards{Cards: cardsOf(7, 7, 7, 3, 3), isFullHouse: true},
		},
		"quads kicker": {
			EvaluatedCards{Cards: cardsOf(7, 7, 7, 7, 14), isQuads: true},
			EvaluatedCards{Cards: cardsOf(7, 7, 7, 7, 13), isQuads: true},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if got := CompareHands(tt.winner, tt.loser); got != 1 {
				t.Errorf("winner vs loser: got %d, want 1", got)
			}
			if got := CompareHands(tt.loser, tt.winner); got != -1 {
				t.Errorf("loser vs winner: got %d, want -1", got)
			}
			if got := CompareHands(tt.winner, tt.winner); got != 0 {
				t.Errorf("same hand: got %d, want 0", got)
			}
		})
	}
}
