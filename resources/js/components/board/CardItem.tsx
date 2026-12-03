import { useSortable } from '@dnd-kit/sortable';
import { CSS } from '@dnd-kit/utilities';
import { cx } from '@/components/ui';
import type { Card } from '@/types';
import { LABELS, type Label, useLabelsOn } from './labels';

export function CardBody({ card, lifted }: { card: Card; lifted?: boolean }) {
    const labelsOn = useLabelsOn();
    const labels = labelsOn ? (card.labels ?? []) : [];

    return (
        <div
            className={cx(
                'rounded-lg border border-zinc-200 bg-white px-3 py-2.5 text-sm shadow-xs dark:border-zinc-700/80 dark:bg-zinc-900',
                lifted && 'rotate-2 shadow-lg ring-1 ring-zinc-900/5',
            )}
        >
            {labels.length > 0 && (
                <div className="mb-1.5 flex gap-1" aria-label={`Labels: ${labels.join(', ')}`}>
                    {labels.map((l) => (
                        <span key={l} className={cx('h-1.5 w-8 rounded-full', LABELS[l as Label])} />
                    ))}
                </div>
            )}
            <p className="leading-snug break-words">{card.title}</p>
            {card.body && (
                <p className="mt-1.5 flex items-center gap-1 text-xs text-zinc-500">
                    <svg className="size-3.5" viewBox="0 0 16 16" fill="currentColor" aria-hidden>
                        <path d="M2 3.75A.75.75 0 0 1 2.75 3h10.5a.75.75 0 0 1 0 1.5H2.75A.75.75 0 0 1 2 3.75Zm0 4A.75.75 0 0 1 2.75 7h10.5a.75.75 0 0 1 0 1.5H2.75A.75.75 0 0 1 2 7.75Zm0 4a.75.75 0 0 1 .75-.75h6.5a.75.75 0 0 1 0 1.5h-6.5a.75.75 0 0 1-.75-.75Z" />
                    </svg>
                    Notes
                </p>
            )}
        </div>
    );
}

export default function CardItem({
    card,
    disabled,
    onOpen,
}: {
    card: Card;
    disabled: boolean;
    onOpen: (c: Card) => void;
}) {
    const { setNodeRef, attributes, listeners, transform, transition, isDragging } = useSortable({
        id: `card-${card.id}`,
        data: { type: 'card', card },
        disabled,
    });

    return (
        <li
            ref={setNodeRef}
            style={{ transform: CSS.Translate.toString(transform), transition }}
            className={cx(
                'list-none',
                isDragging && 'rounded-lg border-2 border-dashed border-zinc-300 dark:border-zinc-700 [&>*]:invisible',
            )}
            {...attributes}
            {...listeners}
        >
            <button
                type="button"
                onClick={() => onOpen(card)}
                className="block w-full cursor-pointer text-left focus-visible:outline-none"
            >
                <CardBody card={card} />
            </button>
        </li>
    );
}
