import cardSheet from '../../images/opersze-cards-basic.png';

export interface Card {
    suit: string;
    value: number;
    name: string;
}

// The sheet holds 14 columns (2 to ace, then card backs and jokers) by 4 rows of 55x77 cards.
const COLUMNS = 14;
const BACK = { column: 13, row: 0 };
const SUIT_ROWS = ['Hearts', 'Spades', 'Diamonds', 'Clubs'];
const WIDTH = 55;
const HEIGHT = 77;

interface Props {
    /** Leave out to show the back. */
    card?: Card;
    highlighted?: boolean;
    scale?: number;
}

export default function PlayingCard({ card, highlighted = false, scale = 2 }: Props) {
    const { column, row } = card ? { column: card.value - 2, row: SUIT_ROWS.indexOf(card.suit) } : BACK;
    const width = WIDTH * scale;
    const height = HEIGHT * scale;

    return (
        <div
            role="img"
            aria-label={card ? `${card.name} of ${card.suit}${highlighted ? ' (winning card)' : ''}` : 'Face-down card'}
            className={highlighted ? 'rounded-lg outline-4 outline-yellow-400' : undefined}
            style={{
                width,
                height,
                backgroundImage: `url(${cardSheet})`,
                backgroundSize: `${COLUMNS * width}px ${SUIT_ROWS.length * height}px`,
                backgroundPosition: `-${column * width}px -${row * height}px`,
                imageRendering: 'pixelated',
            }}
        />
    );
}
