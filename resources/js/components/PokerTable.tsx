import PlayingCard, { type Card } from './PlayingCard';

export interface SeatedPlayer {
    user_id: number;
    name: string;
    seat: number;
    stack: number;
    sat_out: boolean;
    folded: boolean;
    has_cards: boolean;
    showdown_cards: Card[];
}

interface Props {
    players: SeatedPlayer[];
    mySeat: number | null;
    myCards: Card[];
    currentSeat: number | null;
    pot: number;
    communityCards: Card[] | null;
    winningCards: Card[] | null;
}

// Clockwise from the bottom, which is where the viewer sits.
const POSITIONS = [
    'left-1/2 bottom-[3%]',
    'left-[11%] top-[68%] -translate-y-1/2',
    'left-[11%] top-[24%] -translate-y-1/2',
    'left-1/2 top-[2%]',
    'left-[89%] top-[24%] -translate-y-1/2',
    'left-[89%] top-[68%] -translate-y-1/2',
];

export const MAX_SEATS = POSITIONS.length;

export default function PokerTable({
    players,
    mySeat,
    myCards,
    currentSeat,
    pot,
    communityCards,
    winningCards,
}: Props) {
    return (
        <div className="overflow-x-auto">
            <div className="relative mx-auto h-[720px] w-[1024px]">
                <div className="absolute inset-x-[8%] inset-y-[8%] rounded-full border-8 border-amber-900 bg-green-800" />

                <div className="absolute left-1/2 top-[40%] flex -translate-x-1/2 -translate-y-1/2 flex-col items-center gap-2">
                    <p className="font-semibold text-white">Pot: {pot}</p>
                    <CardRow cards={communityCards ?? []} winningCards={winningCards ?? []} />
                </div>

                {POSITIONS.map((position, offset) => {
                    const seat = ((mySeat ?? 0) + offset) % MAX_SEATS;
                    const seated = players.find((player) => player.seat === seat);

                    return (
                        <div
                            key={seat}
                            className={`absolute flex -translate-x-1/2 flex-col items-center gap-2 ${position}`}
                        >
                            {seat === mySeat && !seated?.folded && (
                                <CardRow cards={myCards} winningCards={winningCards ?? []} />
                            )}
                            {seated && seat !== mySeat && seated.showdown_cards.length > 0 && (
                                <CardRow cards={seated.showdown_cards} winningCards={winningCards ?? []} scale={1} />
                            )}
                            {seated && seat !== mySeat && seated.has_cards && seated.showdown_cards.length === 0 && (
                                <div className="flex gap-2">
                                    <PlayingCard scale={1} />
                                    <PlayingCard scale={1} />
                                </div>
                            )}
                            {seated ? (
                                <div
                                    aria-current={seat === currentSeat || undefined}
                                    className={`w-36 rounded-lg bg-gray-900 px-3 py-2 text-center text-sm text-white ${seat === currentSeat ? 'ring-4 ring-yellow-400' : ''} ${seated.sat_out || seated.folded ? 'opacity-60' : ''}`}
                                >
                                    <p className="truncate font-semibold">{seated.name}</p>
                                    <p>{seated.stack}</p>
                                    {seated.folded && <p className="font-semibold text-red-400">Folded</p>}
                                    {seated.sat_out && <p>Sat out</p>}
                                </div>
                            ) : (
                                <div className="w-36 rounded-lg border-2 border-dashed border-gray-400 bg-white px-3 py-2 text-center text-sm text-gray-500">
                                    Seat {seat + 1}
                                </div>
                            )}
                        </div>
                    );
                })}
            </div>
        </div>
    );
}

function CardRow({ cards, winningCards, scale }: { cards: Card[]; winningCards: Card[]; scale?: number }) {
    return (
        <ul className="flex gap-2">
            {cards.map((card) => (
                <li key={`${card.value}-${card.suit}`}>
                    <PlayingCard
                        card={card}
                        scale={scale}
                        highlighted={winningCards.some(
                            (winning) => winning.value === card.value && winning.suit === card.suit,
                        )}
                    />
                </li>
            ))}
        </ul>
    );
}
