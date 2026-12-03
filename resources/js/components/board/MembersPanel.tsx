import { router, useForm } from '@inertiajs/react';
import type { Role } from '@/types';
import { Button, Input } from '../ui';
import { colorOf } from './Presence';

export interface People {
    members: { id: number; user_id: number; name: string; email: string; role: Role }[];
    invites: { id: number; email: string; role: Role; expires_at: string }[];
}

const keep = { preserveScroll: true, preserveState: true, only: ['members', 'activity', 'errors'] };

const daysLeft = (iso: string) => Math.max(1, Math.ceil((new Date(iso).getTime() - Date.now()) / 86_400_000));

export default function MembersPanel({ base, people, owner }: { base: string; people: People; owner: boolean }) {
    const form = useForm({ email: '', role: 'editor' });

    const invite = (e: React.FormEvent) => {
        e.preventDefault();
        form.post(`${base}/invites`, { ...keep, onSuccess: () => form.reset('email') });
    };

    return (
        <aside className="w-72 shrink-0 overflow-y-auto border-l border-zinc-200 bg-white/70 dark:border-zinc-800 dark:bg-zinc-950/60">
            <h2 className="px-4 pt-4 pb-2 text-xs font-semibold tracking-wide text-zinc-500 uppercase">Members</h2>
            <ul className="grid gap-2.5 px-4">
                {people.members.map((m) => (
                    <li key={m.id} className="group flex min-w-0 items-center gap-2.5 text-sm">
                        <span
                            className="grid size-6 shrink-0 place-items-center rounded-full text-[11px] font-semibold text-white"
                            style={{ background: colorOf(m.user_id) }}
                        >
                            {m.name.slice(0, 1).toUpperCase()}
                        </span>
                        <span className="min-w-0 flex-1">
                            <span className="block truncate font-medium">{m.name}</span>
                            <span className="block truncate text-xs text-zinc-500">{m.email}</span>
                        </span>
                        <span className="shrink-0 text-xs text-zinc-500 capitalize">{m.role}</span>
                        {owner && m.role !== 'owner' && (
                            <button
                                type="button"
                                className="text-xs text-zinc-400 opacity-0 group-hover:opacity-100 hover:text-red-600 focus:opacity-100"
                                onClick={() =>
                                    confirm(`Remove ${m.name} from this board?`) &&
                                    router.delete(`${base}/members/${m.id}`, keep)
                                }
                                aria-label={`Remove ${m.name}`}
                            >
                                ✕
                            </button>
                        )}
                    </li>
                ))}
            </ul>

            {owner && (
                <>
                    <h2 className="px-4 pt-6 pb-2 text-xs font-semibold tracking-wide text-zinc-500 uppercase">
                        Invite by email
                    </h2>
                    <form onSubmit={invite} className="grid gap-2 px-4">
                        <Input
                            type="email"
                            placeholder="name@example.com"
                            value={form.data.email}
                            onChange={(e) => form.setData('email', e.target.value)}
                            className="h-9"
                            required
                        />
                        <div className="flex gap-2">
                            <select
                                value={form.data.role}
                                onChange={(e) => form.setData('role', e.target.value)}
                                className="h-9 flex-1 rounded-lg border border-zinc-200 bg-white px-2 text-sm dark:border-zinc-800 dark:bg-zinc-900"
                                aria-label="Role"
                            >
                                <option value="editor">Editor</option>
                                <option value="viewer">Viewer</option>
                            </select>
                            <Button type="submit" disabled={form.processing} className="h-9">
                                Invite
                            </Button>
                        </div>
                        {(form.errors.email || form.errors.role) && (
                            <p className="text-sm text-red-600 dark:text-red-400">
                                {form.errors.email ?? form.errors.role}
                            </p>
                        )}
                    </form>

                    {people.invites.length > 0 && (
                        <>
                            <h2 className="px-4 pt-6 pb-2 text-xs font-semibold tracking-wide text-zinc-500 uppercase">
                                Pending
                            </h2>
                            <ul className="grid gap-2 px-4 pb-4">
                                {people.invites.map((i) => (
                                    <li key={i.id} className="flex min-w-0 items-center gap-2 text-sm">
                                        <span className="min-w-0 flex-1">
                                            <span className="block truncate">{i.email}</span>
                                            <span className="block text-xs text-zinc-500">
                                                <span className="capitalize">{i.role}</span> · {daysLeft(i.expires_at)}d
                                                left
                                            </span>
                                        </span>
                                        <button
                                            type="button"
                                            className="text-xs text-zinc-500 hover:text-red-600"
                                            onClick={() => router.delete(`${base}/invites/${i.id}`, keep)}
                                        >
                                            Revoke
                                        </button>
                                    </li>
                                ))}
                            </ul>
                        </>
                    )}
                </>
            )}
        </aside>
    );
}
