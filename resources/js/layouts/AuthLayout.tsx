import { Head, Link } from '@inertiajs/react';
import type { ReactNode } from 'react';
import { Logo } from '@/components/ui';

export default function AuthLayout({
    title,
    subtitle,
    children,
}: {
    title: string;
    subtitle: ReactNode;
    children: ReactNode;
}) {
    return (
        <>
            <Head title={title} />
            <div className="flex min-h-dvh flex-col items-center justify-center px-6 py-12">
                <Link href="/" className="mb-8">
                    <Logo className="text-lg" />
                </Link>
                <div className="w-full max-w-sm rounded-2xl border border-zinc-200 bg-white p-8 shadow-sm dark:border-zinc-800 dark:bg-zinc-900">
                    <h1 className="text-xl font-semibold tracking-tight">{title}</h1>
                    <p className="mt-1 mb-6 text-sm text-zinc-500">{subtitle}</p>
                    {children}
                </div>
            </div>
        </>
    );
}
