import { colorOf } from './Presence';

export interface Entry {
    id: number;
    who_id: number;
    who: string;
    summary: string;
    at: string;
}

const short = (iso: string) => {
    const s = Math.round((Date.now() - new Date(iso).getTime()) / 1000);
    if (s < 45) return 'now';
    if (s < 3600) return `${Math.round(s / 60)}m`;
    if (s < 86400) return `${Math.round(s / 3600)}h`;
    return `${Math.round(s / 86400)}d`;
};

export default function ActivityPanel({ entries }: { entries: Entry[] }) {
    return (
        <aside className="w-72 shrink-0 border-l border-zinc-200 bg-white/70 dark:border-zinc-800 dark:bg-zinc-950/60">
            <h2 className="px-4 pt-4 pb-2 text-xs font-semibold tracking-wide text-zinc-500 uppercase">Activity</h2>
            {entries.length === 0 ? (
                <p className="px-4 text-sm text-zinc-500">Nothing yet.</p>
            ) : (
                <ol className="grid gap-3 px-4 pb-4">
                    {entries.map((e) => (
                        <li key={e.id} className="flex min-w-0 gap-2.5 text-sm">
                            <span
                                className="mt-0.5 grid size-5 shrink-0 place-items-center rounded-full text-[10px] font-semibold text-white"
                                style={{ background: colorOf(e.who_id) }}
                            >
                                {e.who.slice(0, 1).toUpperCase()}
                            </span>
                            <p className="min-w-0 flex-1 leading-snug break-words text-zinc-600 dark:text-zinc-400">
                                <span className="font-medium text-zinc-900 dark:text-zinc-100">{e.who}</span>{' '}
                                {e.summary}
                            </p>
                            <time className="shrink-0 text-xs text-zinc-400 tabular-nums" dateTime={e.at}>
                                {short(e.at)}
                            </time>
                        </li>
                    ))}
                </ol>
            )}
        </aside>
    );
}
