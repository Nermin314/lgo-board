import { router } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import { Button, cx, Field, Input, Textarea } from '@/components/ui';
import type { Card } from '@/types';
import { LABELS, type Label, useLabelsOn } from './labels';

export default function CardDialog({
    card,
    base,
    canEdit,
    onClose,
}: {
    card: Card;
    base: string;
    canEdit: boolean;
    onClose: () => void;
}) {
    const [title, setTitle] = useState(card.title);
    const [body, setBody] = useState(card.body ?? '');
    const [saving, setSaving] = useState(false);
    const labelsOn = useLabelsOn();
    const [labels, setLabels] = useState<string[]>(card.labels ?? []);

    const toggleLabel = (l: Label) => {
        const next = labels.includes(l) ? labels.filter((x) => x !== l) : [...labels, l];
        setLabels(next);
        router.patch(
            `${base}/cards/${card.id}/labels`,
            { labels: next },
            { preserveScroll: true, preserveState: true, only: ['columns', 'activity', 'errors'] },
        );
    };

    useEffect(() => {
        const onKey = (e: KeyboardEvent) => e.key === 'Escape' && onClose();
        window.addEventListener('keydown', onKey);
        return () => window.removeEventListener('keydown', onKey);
    }, [onClose]);

    const save = () => {
        setSaving(true);
        router.patch(
            `${base}/cards/${card.id}`,
            { title, body: body.trim() === '' ? null : body, version: card.version },
            {
                preserveScroll: true,
                preserveState: true,
                only: ['columns', 'activity', 'errors'],
                onFinish: () => setSaving(false),
                onSuccess: onClose,
                onError: onClose,
            },
        );
    };
    const remove = () => {
        if (!confirm(`Delete “${card.title}”?`)) return;
        router.delete(`${base}/cards/${card.id}`, {
            preserveScroll: true,
            preserveState: true,
            only: ['columns', 'activity', 'errors'],
            onSuccess: onClose,
        });
    };

    return (
        <div
            className="fixed inset-0 z-40 grid place-items-center bg-zinc-950/40 p-4 backdrop-blur-[2px]"
            onMouseDown={onClose}
        >
            <div
                role="dialog"
                aria-modal
                aria-label="Edit card"
                className="w-full max-w-lg rounded-2xl border border-zinc-200 bg-white p-6 shadow-xl dark:border-zinc-800 dark:bg-zinc-900"
                onMouseDown={(e) => e.stopPropagation()}
            >
                <div className="grid gap-4">
                    <Field label="Title">
                        <Input
                            value={title}
                            onChange={(e) => setTitle(e.target.value)}
                            disabled={!canEdit}
                            maxLength={200}
                        />
                    </Field>
                    {labelsOn && (
                        <div className="grid gap-1.5">
                            <span className="text-sm font-medium text-zinc-700 dark:text-zinc-300">Labels</span>
                            <div className="flex gap-2">
                                {(Object.keys(LABELS) as Label[]).map((l) => (
                                    <button
                                        key={l}
                                        type="button"
                                        disabled={!canEdit}
                                        onClick={() => toggleLabel(l)}
                                        aria-pressed={labels.includes(l)}
                                        aria-label={l}
                                        title={l}
                                        className={cx(
                                            'h-6 w-10 rounded-md transition',
                                            LABELS[l],
                                            labels.includes(l)
                                                ? 'ring-2 ring-zinc-900 ring-offset-2 dark:ring-white dark:ring-offset-zinc-900'
                                                : 'opacity-35 hover:opacity-70',
                                        )}
                                    />
                                ))}
                            </div>
                        </div>
                    )}
                    <Field label="Notes">
                        <Textarea
                            rows={6}
                            value={body}
                            onChange={(e) => setBody(e.target.value)}
                            disabled={!canEdit}
                            placeholder="Add details…"
                        />
                    </Field>
                </div>
                <div className="mt-6 flex items-center justify-between">
                    {canEdit ? (
                        <Button variant="danger" onClick={remove}>
                            Delete
                        </Button>
                    ) : (
                        <span />
                    )}
                    <div className="flex gap-2">
                        <Button variant="secondary" onClick={onClose}>
                            {canEdit ? 'Cancel' : 'Close'}
                        </Button>
                        {canEdit && (
                            <Button onClick={save} disabled={saving || title.trim() === ''}>
                                Save
                            </Button>
                        )}
                    </div>
                </div>
            </div>
        </div>
    );
}
