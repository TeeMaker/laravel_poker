import { Link } from '@inertiajs/react';

interface Props {
    auth: { user: { name: string } | null };
}

export default function Welcome({ auth }: Props) {
    return (
        <main>
            <HelloWorld />

            {auth.user ? (
                <>
                    <p>Logged in as {auth.user.name}</p>
                    <Link href="/logout" method="post" as="button">
                        Log out
                    </Link>
                </>
            ) : (
                <nav>
                    <Link href="/login">Log in</Link> <Link href="/register">Register</Link>
                </nav>
            )}
        </main>
    );
}

function HelloWorld() {
    return (
        <div>
            <b>Hello, World!</b>
        </div>
    );
}
