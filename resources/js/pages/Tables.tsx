import { type FormEvent } from 'react';
import { router, useForm } from '@inertiajs/react';
import { useEchoPresence } from '@laravel/echo-react';
import Button from '../components/Button';
import { type Card } from '../components/PlayingCard';
import PokerTable, { MAX_SEATS, type SeatedPlayer } from '../components/PokerTable';

interface Player {
    user_id: number;
    seat: number;
    stack: number;
    committed: number;
    folded: boolean;
    cards: Card[];
    sat_out: boolean;
}

interface Props {
    id: number;
    player: Player | null;
    players: SeatedPlayer[];
    pot: number;
    currentSeat: number | null;
    currentBet: number | null;
    communityCards: Card[];
    winningCards: Card[] | null;
    bbSeat: number | null;
    sbSeat: number | null;
    buttonSeat: number | null;
}

export default function Tables({
    id,
    player,
    players,
    pot,
    currentSeat,
    currentBet,
    communityCards,
    winningCards,
    bbSeat,
    sbSeat,
    buttonSeat,
}: Props) {
    const { data, setData, post, processing, errors, reset } = useForm({ amount: '' });

    const isMyTurn = player !== null && player.seat === currentSeat;
    const toCall = Math.max(0, (currentBet ?? 0) - (player?.committed ?? 0));
    const canCheck = isMyTurn && toCall === 0;
    // The server has no all-in for less yet, so a call needs the full amount.
    const canCall = isMyTurn && toCall > 0 && player.stack >= toCall;

    useEchoPresence(`tables.${id}`, 'PlayerSat', () => {
        reload();
    });

    useEchoPresence(`tables.${id}`, 'PlayerBet', () => {
        reload();
    });

    useEchoPresence(`tables.${id}`, 'PlayerFold', () => {
        reload();
    });

    useEchoPresence(`tables.${id}`, 'PlayerCheck', () => {
        reload();
    });

    useEchoPresence(`tables.${id}`, 'PlayerSatOut', () => {
        reload();
    });

    useEchoPresence(`tables.${id}`, 'HandStarted', () => {
        reload();
    });

    function reload() {
        router.reload({
            only: [
                'player',
                'players',
                'pot',
                'currentSeat',
                'currentBet',
                'communityCards',
                'winningCards',
                'bbSeat',
                'sbSeat',
                'buttonSeat',
            ],
        });
    }

    function placeBet(event: FormEvent) {
        event.preventDefault();
        post(`/tables/${id}/bet`, { onSuccess: () => reset() });
    }

    function sit(event: FormEvent) {
        event.preventDefault();
        post(`/tables/${id}/sit`, { onSuccess: () => reset() });
    }

    function fold(event: FormEvent) {
        event.preventDefault();
        post(`/tables/${id}/fold`, { onSuccess: () => reset() });
    }

    function check(event: FormEvent) {
        event.preventDefault();
        post(`/tables/${id}/check`, { onSuccess: () => reset() });
    }

    function call(event: FormEvent) {
        event.preventDefault();
        post(`/tables/${id}/call`, { onSuccess: () => reset() });
    }

    function sitOut(event: FormEvent) {
        event.preventDefault();
        post(`/tables/${id}/sitout`, { onSuccess: () => reset() });
    }

    function comeBack(event: FormEvent) {
        event.preventDefault();
        post(`/tables/${id}/comeback`, { onSuccess: () => reset() });
    }

    function leave(event: FormEvent) {
        event.preventDefault();
        post(`/tables/${id}/leave`, { onSuccess: () => reset() });
    }

    return (
        <main>
            <h1>Table {id} - No limit hold'em</h1>

            <PokerTable
                players={players}
                mySeat={player?.seat ?? null}
                myCards={player?.cards ?? []}
                currentSeat={currentSeat}
                pot={pot}
                currentBet={currentBet}
                communityCards={communityCards}
                winningCards={winningCards}
                bbSeat={bbSeat}
                sbSeat={sbSeat}
                buttonSeat={buttonSeat}
            />

            <div className="mx-auto flex max-w-5xl flex-wrap items-start justify-center gap-3 p-4">
                <form onSubmit={fold}>
                    <Button variant="danger" disabled={processing || !isMyTurn}>
                        Fold
                    </Button>
                </form>
                <form onSubmit={check}>
                    <Button variant="neutral" disabled={processing || !canCheck}>
                        Check
                    </Button>
                </form>
                <form onSubmit={call}>
                    <Button variant="neutral" disabled={processing || !canCall}>
                        Call
                    </Button>
                </form>
                <form onSubmit={placeBet}>
                    <div className="flex gap-2">
                        <input
                            type="number"
                            min={1}
                            placeholder="Amount"
                            aria-label="Bet amount"
                            className="h-11 w-28 rounded-lg border border-gray-300 px-3 text-sm focus-visible:outline-2 focus-visible:outline-emerald-600"
                            value={data.amount}
                            onChange={(event) => setData('amount', event.target.value)}
                        />
                        <Button disabled={processing || !isMyTurn}>Place Bet</Button>
                    </div>
                    {errors.amount && <p className="mt-1 text-sm text-red-700">{errors.amount}</p>}
                </form>
            </div>

            <div className="mx-auto flex max-w-5xl flex-wrap justify-center gap-3 px-4 pb-4">
                {player && !player.sat_out && (
                    <form onSubmit={sitOut}>
                        <Button variant="outline" disabled={processing}>
                            Sit out
                        </Button>
                    </form>
                )}
                {player && player.sat_out && (
                    <form onSubmit={comeBack}>
                        <Button variant="primary" disabled={processing}>
                            Come back
                        </Button>
                    </form>
                )}
                {!player && players.length < MAX_SEATS && (
                    <form onSubmit={sit}>
                        <Button variant="primary" disabled={processing}>
                            Sit Down
                        </Button>
                    </form>
                )}
                {player && (
                    <form onSubmit={leave}>
                        <Button variant="outline" disabled={processing}>
                            Leave
                        </Button>
                    </form>
                )}
            </div>
        </main>
    );
}
