import { router } from '@inertiajs/react';
import { useConnectionStatus, useEchoPresence } from '@laravel/echo-react';
import { useEffect, useRef, useState, type RefObject } from 'react';
import { cx } from '@/components/ui';
import type { User } from '@/types';

interface Member {
    id: number;
    name: string;
}

interface Cursor extends Member {
    x: number;
    y: number;
    at: number;
}

const colors = ['#f53003', '#2563eb', '#16a34a', '#9333ea', '#d97706', '#0891b2', '#db2777'];
export const colorOf = (id: number) => colors[id % colors.length];

/** Avatars of everyone viewing the board, and their live cursors over `area`. */
export function usePresence(boardId: number, me: User, area: RefObject<HTMLElement | null>) {
    const { channel } = useEchoPresence<Record<string, never>>(`room.${boardId}`);
    const [members, setMembers] = useState<Member[]>([]);
    const [cursors, setCursors] = useState<Record<number, Cursor>>({});

    useEffect(() => {
        channel()
            ?.here((all: Member[]) => setMembers(all))
            .joining((m: Member) => setMembers((all) => [...all.filter((x) => x.id !== m.id), m]))
            .leaving((m: Member) => {
                setMembers((all) => all.filter((x) => x.id !== m.id));
                setCursors(({ [m.id]: _gone, ...rest }) => rest);
            })
            .listenForWhisper('cursor', (c: Omit<Cursor, 'at'>) =>
                setCursors((all) => ({ ...all, [c.id]: { ...c, at: Date.now() } })),
            );
    }, [channel]);

    // Send our pointer at most 20 times a second, in board coordinates so
    // scrolling doesn't skew it.
    useEffect(() => {
        const el = area.current;
        if (!el) return;
        let last = 0;
        const move = (e: PointerEvent) => {
            const now = performance.now();
            if (now - last < 50) return;
            last = now;
            const r = el.getBoundingClientRect();
            channel()?.whisper('cursor', {
                id: me.id,
                name: me.name,
                x: e.clientX - r.left + el.scrollLeft,
                y: e.clientY - r.top + el.scrollTop,
            });
        };
        el.addEventListener('pointermove', move);
        return () => el.removeEventListener('pointermove', move);
    }, [area, channel, me.id, me.name]);

    // Hide cursors that went quiet.
    useEffect(() => {
        const t = setInterval(
            () =>
                setCursors((all) =>
                    Object.fromEntries(Object.entries(all).filter(([, c]) => Date.now() - c.at < 4000)),
                ),
            1000,
        );
        return () => clearInterval(t);
    }, []);

    return { members, cursors: Object.values(cursors).filter((c) => c.id !== me.id) };
}

export function Avatars({ members, me }: { members: Member[]; me: User }) {
    const others = members.filter((m) => m.id !== me.id);
    return (
        <div className="flex items-center">
            <div className="flex -space-x-2">
                {others.slice(0, 5).map((m) => (
                    <span
                        key={m.id}
                        title={`${m.name} is here`}
                        className="grid size-7 place-items-center rounded-full text-[11px] font-semibold text-white ring-2 ring-white dark:ring-zinc-950"
                        style={{ background: colorOf(m.id) }}
                    >
                        {m.name.slice(0, 1).toUpperCase()}
                    </span>
                ))}
            </div>
            {others.length > 0 && (
                <span className="ml-2 text-xs text-zinc-500">
                    {others.length === 1 ? `${others[0].name} is here` : `${others.length} others here`}
                </span>
            )}
        </div>
    );
}

export function Cursors({ cursors }: { cursors: Cursor[] }) {
    return (
        <>
            {cursors.map((c) => (
                <div
                    key={c.id}
                    className="pointer-events-none absolute top-0 left-0 z-30 transition-transform duration-75 ease-linear"
                    style={{ transform: `translate(${c.x}px, ${c.y}px)` }}
                >
                    <svg width="18" height="18" viewBox="0 0 18 18" aria-hidden>
                        <path
                            d="M2 1.5 15.5 8 9 9.5 6.5 16 2 1.5Z"
                            fill={colorOf(c.id)}
                            stroke="white"
                            strokeWidth="1.2"
                        />
                    </svg>
                    <span
                        className="ml-3 rounded-md px-1.5 py-0.5 text-[11px] font-medium whitespace-nowrap text-white shadow"
                        style={{ background: colorOf(c.id) }}
                    >
                        {c.name}
                    </span>
                </div>
            ))}
        </>
    );
}

/** A dot for the WebSocket connection; reloads the board after a reconnect. */
export function Connection() {
    const status = useConnectionStatus();
    // Once we've been connected, any drop means we may have missed
    // broadcasts: reload the board when the connection comes back.
    const seen = useRef(false);
    const lost = useRef(false);
    useEffect(() => {
        if (status === 'connected') {
            if (lost.current) router.reload({ only: ['columns', 'activity'] });
            seen.current = true;
            lost.current = false;
        } else if (seen.current) {
            lost.current = true;
        }
    }, [status]);
    const live = status === 'connected';

    return (
        <span className="flex items-center gap-1.5 text-xs text-zinc-500" title={`Realtime: ${status}`}>
            <span
                className={cx(
                    'size-2 rounded-full',
                    live
                        ? 'bg-emerald-500'
                        : status === 'failed' || status === 'disconnected'
                          ? 'bg-red-500'
                          : 'animate-pulse bg-amber-400',
                )}
            />
            {live ? 'Live' : status}
        </span>
    );
}
