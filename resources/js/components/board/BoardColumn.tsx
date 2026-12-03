import { SortableContext, useSortable, verticalListSortingStrategy } from '@dnd-kit/sortable';
import { CSS } from '@dnd-kit/utilities';
import { useState } from 'react';
import { Input, cx } from '@/components/ui';
import type { Card, Column } from '@/types';
import CardItem from './CardItem';
import Composer from './Composer';

interface Props {
    column: Column;
    canEdit: boolean;
    onOpen: (c: Card) => void;
    onAddCard: (columnId: number, title: string, done: () => void) => void;
    onRename: (columnId: number, name: string) => void;
    onDelete: (column: Column) => void;
}

export default function BoardColumn({ column, canEdit, onOpen, onAddCard, onRename, onDelete }: Props) {
    const { setNodeRef, attributes, listeners, transform, transition, isDragging } = useSortable({
        id: `col-${column.id}`,
        data: { type: 'column' },
        disabled: !canEdit,
    });
    const [editing, setEditing] = useState(false);

    return (
        <section
            ref={setNodeRef}
            style={{ transform: CSS.Translate.toString(transform), transition }}
            className={cx(
                'flex max-h-full w-72 shrink-0 flex-col rounded-xl bg-zinc-100/90 dark:bg-zinc-900/70',
                isDragging && 'opacity-50',
            )}
        >
            <header className="group flex items-center gap-2 px-3 pt-3 pb-2" {...attributes} {...listeners}>
                {editing ? (
                    <form
                        className="flex-1"
                        onSubmit={(e) => {
                            e.preventDefault();
                            const name = new FormData(e.currentTarget).get('name') as string;
                            if (name.trim()) onRename(column.id, name.trim());
                            setEditing(false);
                        }}
                    >
                        <Input
                            name="name"
                            defaultValue={column.name}
                            autoFocus
                            onBlur={(e) => e.currentTarget.form?.requestSubmit()}
                            className="h-8"
                        />
                    </form>
                ) : (
                    <h2
                        className={cx(
                            'flex-1 truncate text-sm font-semibold',
                            canEdit && 'cursor-grab active:cursor-grabbing',
                        )}
                        onDoubleClick={() => canEdit && setEditing(true)}
                    >
                        {column.name}
                    </h2>
                )}
                <span className="rounded-full bg-zinc-200/80 px-2 py-0.5 text-xs text-zinc-600 tabular-nums dark:bg-zinc-800 dark:text-zinc-400">
                    {column.cards.length}
                </span>
                {canEdit && !editing && (
                    <button
                        type="button"
                        onClick={() => onDelete(column)}
                        className="rounded p-1 text-zinc-400 opacity-0 transition group-hover:opacity-100 hover:bg-zinc-200 hover:text-zinc-700 dark:hover:bg-zinc-800"
                        aria-label={`Delete ${column.name}`}
                        onPointerDown={(e) => e.stopPropagation()}
                    >
                        <svg className="size-4" viewBox="0 0 16 16" fill="currentColor" aria-hidden>
                            <path d="M5.28 4.22a.75.75 0 0 0-1.06 1.06L6.94 8l-2.72 2.72a.75.75 0 1 0 1.06 1.06L8 9.06l2.72 2.72a.75.75 0 1 0 1.06-1.06L9.06 8l2.72-2.72a.75.75 0 0 0-1.06-1.06L8 6.94 5.28 4.22Z" />
                        </svg>
                    </button>
                )}
            </header>

            <SortableContext items={column.cards.map((c) => `card-${c.id}`)} strategy={verticalListSortingStrategy}>
                <ol className="flex min-h-10 flex-col gap-2 overflow-y-auto px-2 pb-2">
                    {column.cards.map((card) => (
                        <CardItem key={card.id} card={card} disabled={!canEdit} onOpen={onOpen} />
                    ))}
                </ol>
            </SortableContext>

            {canEdit && (
                <div className="px-2 pb-2">
                    <Composer
                        label="Add a card"
                        placeholder="What needs doing?"
                        onSubmit={(title, done) => onAddCard(column.id, title, done)}
                    />
                </div>
            )}
        </section>
    );
}
