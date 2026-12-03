import { useState, type FormEvent } from 'react';
import { Button, Input } from '@/components/ui';

// Composer is a "+ Add …" button that turns into a one-line form.
export default function Composer({
    label,
    placeholder,
    onSubmit,
}: {
    label: string;
    placeholder: string;
    onSubmit: (value: string, done: () => void) => void;
}) {
    const [open, setOpen] = useState(false);
    const [value, setValue] = useState('');

    if (!open) {
        return (
            <button
                type="button"
                onClick={() => setOpen(true)}
                className="flex w-full items-center gap-1.5 rounded-lg px-2 py-1.5 text-sm text-zinc-500 hover:bg-zinc-200/60 hover:text-zinc-800 dark:hover:bg-zinc-800 dark:hover:text-zinc-200"
            >
                <span aria-hidden className="text-base leading-none">
                    +
                </span>{' '}
                {label}
            </button>
        );
    }
    const submit = (e: FormEvent) => {
        e.preventDefault();
        if (!value.trim()) return;
        onSubmit(value.trim(), () => setValue(''));
    };

    return (
        <form onSubmit={submit} className="grid gap-2">
            <Input
                autoFocus
                value={value}
                onChange={(e) => setValue(e.target.value)}
                placeholder={placeholder}
                onKeyDown={(e) => e.key === 'Escape' && setOpen(false)}
            />
            <div className="flex gap-2">
                <Button type="submit" className="h-8">
                    Add
                </Button>
                <Button type="button" variant="ghost" className="h-8" onClick={() => setOpen(false)}>
                    Cancel
                </Button>
            </div>
        </form>
    );
}
