import { Head, Link } from '@inertiajs/react';
import { Logo } from '@/components/ui';

const preview = [
    { name: 'To do', cards: ['Write the launch post', 'Record the demo'] },
    { name: 'Doing', cards: ['Live cursors'] },
    { name: 'Done', cards: ['Single-binary deploy', 'Drag and drop'] },
];

export default function Welcome() {
    return (
        <>
            <Head title="Plan together, in real time" />
            <div className="flex min-h-dvh flex-col">
                <header className="flex h-16 items-center justify-between px-6">
                    <Logo />
                    <nav className="flex items-center gap-2 text-sm">
                        <Link
                            href="/login"
                            className="rounded-lg px-3 py-2 text-zinc-600 hover:text-zinc-900 dark:text-zinc-400"
                        >
                            Log in
                        </Link>
                        <Link
                            href="/register"
                            className="rounded-lg bg-zinc-900 px-3.5 py-2 font-medium text-white hover:bg-zinc-700 dark:bg-white dark:text-zinc-900"
                        >
                            Sign up
                        </Link>
                    </nav>
                </header>

                <main className="mx-auto flex w-full max-w-5xl flex-1 flex-col items-center px-6 pt-16 pb-24 text-center">
                    <p className="mb-5 rounded-full border border-zinc-200 bg-white px-3 py-1 text-xs font-medium text-zinc-600 dark:border-zinc-800 dark:bg-zinc-900 dark:text-zinc-400">
                        Built on Laravel Go · one binary, one command
                    </p>
                    <h1 className="max-w-2xl text-5xl font-semibold tracking-tight text-balance sm:text-6xl">
                        Plan together, <span className="font-serif font-normal italic">in real time.</span>
                    </h1>
                    <p className="mt-5 max-w-xl text-lg text-pretty text-zinc-600 dark:text-zinc-400">
                        Boards, columns and cards that everyone on your team sees move the moment they change.
                    </p>
                    <div className="mt-8 flex gap-3">
                        <Link
                            href="/register"
                            className="rounded-lg bg-brand px-5 py-2.5 text-sm font-semibold text-white shadow-sm hover:bg-brand-dark"
                        >
                            Start a board — it's free
                        </Link>
                    </div>

                    <div className="mt-16 grid w-full grid-cols-1 gap-4 rounded-2xl border border-zinc-200 bg-white/60 p-4 text-left shadow-sm sm:grid-cols-3 dark:border-zinc-800 dark:bg-zinc-900/60">
                        {preview.map((col) => (
                            <div key={col.name} className="rounded-xl bg-zinc-100/80 p-3 dark:bg-zinc-800/60">
                                <p className="mb-3 flex items-center justify-between text-xs font-semibold tracking-wide text-zinc-500 uppercase">
                                    {col.name}
                                    <span className="font-normal">{col.cards.length}</span>
                                </p>
                                <div className="grid gap-2">
                                    {col.cards.map((c) => (
                                        <div
                                            key={c}
                                            className="rounded-lg border border-zinc-200 bg-white px-3 py-2.5 text-sm shadow-xs dark:border-zinc-700 dark:bg-zinc-900"
                                        >
                                            {c}
                                        </div>
                                    ))}
                                </div>
                            </div>
                        ))}
                    </div>
                </main>
            </div>
        </>
    );
}
