import type { ButtonHTMLAttributes, InputHTMLAttributes, ReactNode, TextareaHTMLAttributes } from 'react';

const cx = (...parts: (string | false | null | undefined)[]) => parts.filter(Boolean).join(' ');

type Variant = 'primary' | 'secondary' | 'ghost' | 'danger';

const variants: Record<Variant, string> = {
    primary: 'bg-zinc-900 text-white hover:bg-zinc-700 dark:bg-white dark:text-zinc-900 dark:hover:bg-zinc-200',
    secondary:
        'bg-white text-zinc-900 ring-1 ring-zinc-200 hover:bg-zinc-50 dark:bg-zinc-900 dark:text-zinc-100 dark:ring-zinc-800 dark:hover:bg-zinc-800',
    ghost: 'text-zinc-600 hover:bg-zinc-100 hover:text-zinc-900 dark:text-zinc-400 dark:hover:bg-zinc-800 dark:hover:text-zinc-100',
    danger: 'text-red-600 hover:bg-red-50 dark:text-red-400 dark:hover:bg-red-950',
};

export function Button({
    variant = 'primary',
    className,
    ...props
}: ButtonHTMLAttributes<HTMLButtonElement> & { variant?: Variant }) {
    return (
        <button
            {...props}
            className={cx(
                'inline-flex h-9 items-center justify-center gap-2 rounded-lg px-3.5 text-sm font-medium transition-colors focus-visible:ring-2 focus-visible:ring-brand/40 focus-visible:outline-none disabled:pointer-events-none disabled:opacity-50',
                variants[variant],
                className,
            )}
        />
    );
}

export function Input({ className, ...props }: InputHTMLAttributes<HTMLInputElement>) {
    return (
        <input
            {...props}
            className={cx(
                'h-10 w-full rounded-lg border border-zinc-200 bg-white px-3 text-sm shadow-xs transition outline-none placeholder:text-zinc-400 focus:border-zinc-400 focus:ring-4 focus:ring-zinc-900/5 dark:border-zinc-800 dark:bg-zinc-900 dark:focus:border-zinc-600 dark:focus:ring-white/5',
                className,
            )}
        />
    );
}

export function Textarea({ className, ...props }: TextareaHTMLAttributes<HTMLTextAreaElement>) {
    return (
        <textarea
            {...props}
            className={cx(
                'w-full rounded-lg border border-zinc-200 bg-white px-3 py-2 text-sm shadow-xs transition outline-none placeholder:text-zinc-400 focus:border-zinc-400 focus:ring-4 focus:ring-zinc-900/5 dark:border-zinc-800 dark:bg-zinc-900 dark:focus:border-zinc-600',
                className,
            )}
        />
    );
}

export function Field({ label, error, children }: { label: string; error?: string; children: ReactNode }) {
    return (
        <label className="grid gap-1.5">
            <span className="text-sm font-medium text-zinc-700 dark:text-zinc-300">{label}</span>
            {children}
            {error && <span className="text-sm text-red-600 dark:text-red-400">{error}</span>}
        </label>
    );
}

export function Logo({ className }: { className?: string }) {
    return (
        <span className={cx('inline-flex items-center gap-2 font-semibold tracking-tight', className)}>
            <span className="grid size-6 grid-cols-3 gap-0.5 rounded-md bg-brand p-1" aria-hidden>
                <span className="rounded-[2px] bg-white" />
                <span className="rounded-[2px] bg-white/70" />
                <span className="rounded-[2px] bg-white/40" />
            </span>
            Lanes
        </span>
    );
}

export { cx };
