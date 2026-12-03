import { Form, Head, Link } from '@inertiajs/react';
import { Button, Input } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import type { Role } from '@/types';

interface Summary {
    id: number;
    name: string;
    role: Role;
    updated_at: string;
}

const ago = (iso: string) => {
    const s = Math.max(1, Math.round((Date.now() - new Date(iso).getTime()) / 1000));
    const units: [number, Intl.RelativeTimeFormatUnit][] = [
        [86400, 'day'],
        [3600, 'hour'],
        [60, 'minute'],
    ];
    const rtf = new Intl.RelativeTimeFormat(undefined, { numeric: 'auto' });
    for (const [secs, unit] of units) if (s >= secs) return rtf.format(-Math.floor(s / secs), unit);
    return 'just now';
};

export default function Index({ boards }: { boards: Summary[] }) {
    return (
        <AppLayout>
            <Head title="Your boards" />
            <div className="mx-auto w-full max-w-5xl px-6 py-10">
                <div className="mb-8 flex flex-wrap items-end justify-between gap-4">
                    <div>
                        <h1 className="text-2xl font-semibold tracking-tight">Your boards</h1>
                        <p className="mt-1 text-sm text-zinc-500">
                            {boards.length} {boards.length === 1 ? 'board' : 'boards'}
                        </p>
                    </div>
                    <Form action="/boards" method="post" className="flex gap-2" resetOnSuccess>
                        {({ errors, processing }) => (
                            <div className="grid gap-1">
                                <div className="flex gap-2">
                                    <Input
                                        name="name"
                                        placeholder="New board name"
                                        className="w-60"
                                        required
                                        maxLength={80}
                                    />
                                    <Button type="submit" disabled={processing}>
                                        Create
                                    </Button>
                                </div>
                                {errors.name && <span className="text-sm text-red-600">{errors.name}</span>}
                            </div>
                        )}
                    </Form>
                </div>

                {boards.length === 0 ? (
                    <div className="rounded-2xl border border-dashed border-zinc-300 p-12 text-center text-sm text-zinc-500 dark:border-zinc-700">
                        No boards yet. Create one to get started.
                    </div>
                ) : (
                    <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
                        {boards.map((b) => (
                            <Link
                                key={b.id}
                                href={`/boards/${b.id}`}
                                className="group rounded-2xl border border-zinc-200 bg-white p-5 shadow-xs transition hover:-translate-y-0.5 hover:border-zinc-300 hover:shadow-md dark:border-zinc-800 dark:bg-zinc-900 dark:hover:border-zinc-700"
                            >
                                <div className="mb-8 flex gap-1" aria-hidden>
                                    {[0, 1, 2].map((i) => (
                                        <span
                                            key={i}
                                            className="h-8 flex-1 rounded-md bg-zinc-100 transition group-hover:bg-zinc-200/70 dark:bg-zinc-800"
                                        />
                                    ))}
                                </div>
                                <p className="font-medium">{b.name}</p>
                                <p className="mt-1 flex items-center gap-2 text-xs text-zinc-500">
                                    <span className="rounded bg-zinc-100 px-1.5 py-0.5 capitalize dark:bg-zinc-800">
                                        {b.role}
                                    </span>
                                    updated {ago(b.updated_at)}
                                </p>
                            </Link>
                        ))}
                    </div>
                )}
            </div>
        </AppLayout>
    );
}
