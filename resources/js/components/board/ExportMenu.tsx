import { router } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';
import { Button } from '../ui';

export interface Export {
    id: number;
    status: 'pending' | 'ready' | 'failed';
    cards: number;
    created_at: string;
    files?: { json: string; csv: string };
}

const time = (iso: string) => new Date(iso).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });

export default function ExportMenu({ base, exports }: { base: string; exports: Export[] }) {
    const [open, setOpen] = useState(false);
    const box = useRef<HTMLDivElement>(null);
    const busy = exports.some((e) => e.status === 'pending');

    useEffect(() => {
        if (!open) return;
        const close = (e: MouseEvent) => box.current?.contains(e.target as Node) || setOpen(false);
        document.addEventListener('mousedown', close);
        return () => document.removeEventListener('mousedown', close);
    }, [open]);

    const start = () =>
        router.post(`${base}/exports`, {}, { preserveScroll: true, preserveState: true, only: ['exports', 'errors'] });

    return (
        <div ref={box} className="relative">
            <Button
                variant="ghost"
                className={`h-8 ${open ? 'text-zinc-900 dark:text-white' : 'text-zinc-500'}`}
                onClick={() => setOpen((v) => !v)}
                aria-expanded={open}
            >
                Export
            </Button>
            {open && (
                <div className="absolute right-0 z-20 mt-1 w-72 rounded-xl border border-zinc-200 bg-white p-3 shadow-lg dark:border-zinc-800 dark:bg-zinc-900">
                    <p className="mb-3 text-sm text-zinc-600 dark:text-zinc-400">
                        A snapshot of every column and card, as JSON and CSV. Links work for an hour.
                    </p>
                    <Button onClick={start} disabled={busy} className="h-8 w-full">
                        {busy ? 'Preparing…' : 'Export now'}
                    </Button>
                    {exports.length > 0 && (
                        <ul className="mt-3 grid gap-2 border-t border-zinc-100 pt-3 text-sm dark:border-zinc-800">
                            {exports.map((e) => (
                                <li key={e.id} className="flex items-center gap-2">
                                    <span className="flex-1 text-zinc-500 tabular-nums">
                                        {time(e.created_at)} · {e.status === 'ready' ? `${e.cards} cards` : e.status}
                                    </span>
                                    {e.files && (
                                        <>
                                            <a className="font-medium hover:underline" href={e.files.csv}>
                                                CSV
                                            </a>
                                            <a className="font-medium hover:underline" href={e.files.json}>
                                                JSON
                                            </a>
                                        </>
                                    )}
                                </li>
                            ))}
                        </ul>
                    )}
                </div>
            )}
        </div>
    );
}
