import {
    DndContext,
    DragOverlay,
    KeyboardSensor,
    PointerSensor,
    closestCorners,
    useSensor,
    useSensors,
    type DragEndEvent,
    type DragOverEvent,
    type DragStartEvent,
} from '@dnd-kit/core';
import {
    SortableContext,
    arrayMove,
    horizontalListSortingStrategy,
    sortableKeyboardCoordinates,
} from '@dnd-kit/sortable';
import { Head, Link, router, usePage } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';
import ActivityPanel, { type Entry } from '@/components/board/ActivityPanel';
import BoardColumn from '@/components/board/BoardColumn';
import CardDialog from '@/components/board/CardDialog';
import { CardBody } from '@/components/board/CardItem';
import Composer from '@/components/board/Composer';
import ExportMenu, { type Export } from '@/components/board/ExportMenu';
import { LabelsOn } from '@/components/board/labels';
import MembersPanel, { type People } from '@/components/board/MembersPanel';
import { Avatars, Connection, Cursors, usePresence } from '@/components/board/Presence';
import { Button, Input } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import type { Card, Column, Role, SharedProps } from '@/types';

interface Props {
    board: { id: number; name: string; archived_at: string | null };
    role: Role;
    columns: Column[];
    activity: Entry[];
    members: People;
    exports: Export[];
    labels: boolean;
}

const cardId = (id: string | number) => Number(String(id).replace('card-', ''));
const columnId = (id: string | number) => Number(String(id).replace('col-', ''));
const isCard = (id: string | number) => String(id).startsWith('card-');

// reload keeps the page in place and only refetches what a change affects.
const reload = { preserveScroll: true, preserveState: true, only: ['columns', 'activity', 'errors'] };

export default function Show({
    board,
    role,
    columns: serverColumns,
    activity,
    members: people,
    exports,
    labels,
}: Props) {
    const { errors, auth } = usePage<SharedProps>().props;
    const me = auth.user!;
    const area = useRef<HTMLDivElement>(null);
    const { members, cursors } = usePresence(board.id, me, area);
    const [panel, setPanel] = useState<'activity' | 'members' | null>('activity');
    const toggle = (p: 'activity' | 'members') => setPanel((v) => (v === p ? null : p));
    const dragging = useRef(false);
    const [columns, setColumns] = useState(serverColumns);
    const [active, setActive] = useState<Card | null>(null);
    const [open, setOpen] = useState<Card | null>(null);
    const [renaming, setRenaming] = useState(false);
    const origin = useRef<number | null>(null);
    const base = `/boards/${board.id}`;
    const canEdit = role !== 'viewer';
    const notice = errors.card ?? errors.column;

    // The server is the source of truth: every response, and every live update
    // from someone else, replaces local state. A drag in progress keeps its
    // local state until the drop; the drop's own response brings the rest.
    useEffect(() => {
        if (!dragging.current) setColumns(serverColumns);
    }, [serverColumns]);

    const sensors = useSensors(
        useSensor(PointerSensor, { activationConstraint: { distance: 5 } }),
        useSensor(KeyboardSensor, { coordinateGetter: sortableKeyboardCoordinates }),
    );

    const columnOf = (id: string | number, cols = columns) =>
        isCard(id)
            ? cols.find((c) => c.cards.some((card) => card.id === cardId(id)))
            : cols.find((c) => c.id === columnId(id));

    const onDragStart = ({ active }: DragStartEvent) => {
        dragging.current = true;
        if (!isCard(active.id)) return;
        const col = columnOf(active.id);
        origin.current = col?.id ?? null;
        setActive(col?.cards.find((c) => c.id === cardId(active.id)) ?? null);
    };

    // Cards move between columns while dragging, so the target column opens a gap.
    const onDragOver = ({ active, over }: DragOverEvent) => {
        if (!over || !isCard(active.id)) return;
        setColumns((cols) => {
            const from = columnOf(active.id, cols);
            const to = columnOf(over.id, cols);
            if (!from || !to || from.id === to.id) return cols;
            const moving = from.cards.find((c) => c.id === cardId(active.id))!;
            const overIndex = isCard(over.id) ? to.cards.findIndex((c) => c.id === cardId(over.id)) : to.cards.length;
            return cols.map((c) => {
                if (c.id === from.id) return { ...c, cards: c.cards.filter((x) => x.id !== moving.id) };
                if (c.id === to.id) {
                    const cards = [...c.cards];
                    cards.splice(overIndex < 0 ? cards.length : overIndex, 0, { ...moving, column_id: to.id });
                    return { ...c, cards };
                }
                return c;
            });
        });
    };

    const onDragEnd = ({ active, over }: DragEndEvent) => {
        dragging.current = false;
        setActive(null);
        if (!over) return setColumns(serverColumns);

        if (!isCard(active.id)) {
            const from = columns.findIndex((c) => c.id === columnId(active.id));
            const to = columns.findIndex((c) => c.id === columnId(isCard(over.id) ? columnOf(over.id)!.id : over.id));
            if (from === to || to < 0) return;
            const next = arrayMove(columns, from, to);
            setColumns(next);
            router.patch(
                `${base}/columns/${columnId(active.id)}/position`,
                { prev_id: next[to - 1]?.id ?? null, next_id: next[to + 1]?.id ?? null },
                reload,
            );
            return;
        }

        const col = columnOf(active.id);
        if (!col) return;
        let cards = col.cards;
        const from = cards.findIndex((c) => c.id === cardId(active.id));
        const to =
            isCard(over.id) && columnOf(over.id)?.id === col.id
                ? cards.findIndex((c) => c.id === cardId(over.id))
                : from;
        if (from !== to) {
            cards = arrayMove(cards, from, to);
            setColumns((cols) => cols.map((c) => (c.id === col.id ? { ...c, cards } : c)));
        }
        const index = cards.findIndex((c) => c.id === cardId(active.id));
        const original = serverColumns
            .find((c) => c.id === origin.current)
            ?.cards.findIndex((c) => c.id === cardId(active.id));
        if (col.id === origin.current && index === original) return;
        router.patch(
            `${base}/cards/${cardId(active.id)}/position`,
            { column_id: col.id, prev_id: cards[index - 1]?.id ?? null, next_id: cards[index + 1]?.id ?? null },
            reload,
        );
    };

    const addCard = (columnId: number, title: string, done: () => void) =>
        router.post(`${base}/cards`, { column_id: columnId, title }, { ...reload, onSuccess: done });

    return (
        <LabelsOn value={labels}>
            <AppLayout
                actions={
                    <div className="flex min-w-0 flex-1 items-center gap-2">
                        <span className="text-zinc-300 dark:text-zinc-700">/</span>
                        {renaming ? (
                            <form
                                onSubmit={(e) => {
                                    e.preventDefault();
                                    const name = new FormData(e.currentTarget).get('name') as string;
                                    router.patch(
                                        base,
                                        { name },
                                        { ...reload, only: ['board', 'errors'], onFinish: () => setRenaming(false) },
                                    );
                                }}
                            >
                                <Input
                                    name="name"
                                    defaultValue={board.name}
                                    autoFocus
                                    className="h-8 w-56"
                                    onBlur={(e) => e.currentTarget.form?.requestSubmit()}
                                />
                            </form>
                        ) : (
                            <button
                                type="button"
                                className="truncate rounded-md px-1.5 py-1 text-sm font-semibold hover:bg-zinc-100 disabled:hover:bg-transparent dark:hover:bg-zinc-800"
                                disabled={role !== 'owner'}
                                onClick={() => setRenaming(true)}
                                title={role === 'owner' ? 'Rename board' : undefined}
                            >
                                {board.name}
                            </button>
                        )}
                        <span className="rounded bg-zinc-100 px-1.5 py-0.5 text-xs text-zinc-500 capitalize dark:bg-zinc-800">
                            {role}
                        </span>
                        <div className="ml-4 flex items-center gap-4">
                            <Avatars members={members} me={me} />
                            <Connection />
                        </div>
                        <Button
                            variant="ghost"
                            className={`ml-auto h-8 ${panel === 'members' ? 'text-zinc-900 dark:text-white' : 'text-zinc-500'}`}
                            onClick={() => toggle('members')}
                            aria-pressed={panel === 'members'}
                        >
                            {role === 'owner' ? 'Share' : 'Members'} · {people.members.length}
                        </Button>
                        <ExportMenu base={base} exports={exports} />
                        <Button
                            variant="ghost"
                            className={`h-8 ${panel === 'activity' ? 'text-zinc-900 dark:text-white' : 'text-zinc-500'}`}
                            onClick={() => toggle('activity')}
                            aria-pressed={panel === 'activity'}
                        >
                            Activity
                        </Button>
                        {role === 'owner' && (
                            <Button
                                variant="ghost"
                                className="h-8 text-zinc-500"
                                title="Card labels are in beta"
                                onClick={() =>
                                    labels
                                        ? router.delete(`${base}/labels`, { preserveScroll: true })
                                        : router.post(`${base}/labels`, {}, { preserveScroll: true })
                                }
                            >
                                {labels ? 'Labels on' : 'Try labels'}
                            </Button>
                        )}
                        {role === 'owner' && !board.archived_at && (
                            <Button
                                variant="ghost"
                                className="h-8 text-zinc-500"
                                onClick={() => router.post(`${base}/archive`, {}, { preserveScroll: true })}
                            >
                                Archive
                            </Button>
                        )}
                        {role === 'owner' && (
                            <Button
                                variant="ghost"
                                className="h-8 text-zinc-500"
                                onClick={() =>
                                    confirm(`Delete “${board.name}” and all its cards?`) && router.delete(base)
                                }
                            >
                                Delete board
                            </Button>
                        )}
                    </div>
                }
            >
                <Head title={board.name} />
                {board.archived_at && (
                    <div className="mx-5 mt-4 flex items-center gap-3 rounded-lg border border-zinc-200 bg-zinc-50 px-4 py-2.5 text-sm text-zinc-600 dark:border-zinc-800 dark:bg-zinc-900 dark:text-zinc-400">
                        <span className="flex-1">
                            This board is archived, so it's hidden from the dashboard. Any change brings it back.
                        </span>
                        {role === 'owner' && (
                            <Button
                                variant="secondary"
                                className="h-8"
                                onClick={() => router.delete(`${base}/archive`, { preserveScroll: true })}
                            >
                                Restore
                            </Button>
                        )}
                    </div>
                )}
                {notice && (
                    <div className="mx-5 mt-4 rounded-lg border border-amber-200 bg-amber-50 px-4 py-2.5 text-sm text-amber-900 dark:border-amber-900/60 dark:bg-amber-950/40 dark:text-amber-200">
                        {notice}
                    </div>
                )}
                <div className="flex min-h-0 flex-1">
                    <div ref={area} className="relative flex flex-1 items-start gap-4 overflow-x-auto p-5">
                        <Cursors cursors={cursors} />
                        <DndContext
                            sensors={sensors}
                            collisionDetection={closestCorners}
                            onDragStart={onDragStart}
                            onDragOver={onDragOver}
                            onDragEnd={onDragEnd}
                        >
                            <SortableContext
                                items={columns.map((c) => `col-${c.id}`)}
                                strategy={horizontalListSortingStrategy}
                            >
                                {columns.map((column) => (
                                    <BoardColumn
                                        key={column.id}
                                        column={column}
                                        canEdit={canEdit}
                                        onOpen={setOpen}
                                        onAddCard={addCard}
                                        onRename={(id, name) => router.patch(`${base}/columns/${id}`, { name }, reload)}
                                        onDelete={(c) =>
                                            confirm(`Delete “${c.name}” and its ${c.cards.length} cards?`) &&
                                            router.delete(`${base}/columns/${c.id}`, reload)
                                        }
                                    />
                                ))}
                            </SortableContext>
                            <DragOverlay>{active && <CardBody card={active} lifted />}</DragOverlay>
                        </DndContext>

                        {canEdit && (
                            <div className="w-72 shrink-0 rounded-xl border border-dashed border-zinc-300 p-2 dark:border-zinc-700">
                                <Composer
                                    label="Add a column"
                                    placeholder="Column name"
                                    onSubmit={(name, done) =>
                                        router.post(`${base}/columns`, { name }, { ...reload, onSuccess: done })
                                    }
                                />
                            </div>
                        )}
                        {columns.length === 0 && !canEdit && (
                            <p className="text-sm text-zinc-500">This board is empty.</p>
                        )}
                    </div>
                    {panel === 'activity' && <ActivityPanel entries={activity} />}
                    {panel === 'members' && <MembersPanel base={base} people={people} owner={role === 'owner'} />}
                </div>
                {open && <CardDialog card={open} base={base} canEdit={canEdit} onClose={() => setOpen(null)} />}
                <Link href="/boards" className="sr-only">
                    Back to boards
                </Link>
            </AppLayout>
        </LabelsOn>
    );
}
