import { Link, router, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';
import { Button, Logo } from '@/components/ui';
import type { SharedProps } from '@/types';

export default function AppLayout({ children, actions }: { children: ReactNode; actions?: ReactNode }) {
    const { auth } = usePage<SharedProps>().props;

    return (
        <div className="flex min-h-dvh flex-col">
            <header className="sticky top-0 z-20 border-b border-zinc-200/80 bg-white/80 backdrop-blur dark:border-zinc-800 dark:bg-zinc-950/80">
                <div className="flex h-14 items-center gap-4 px-5">
                    <Link href="/boards" className="text-zinc-900 dark:text-white">
                        <Logo />
                    </Link>
                    <div className="flex flex-1 items-center gap-2">{actions}</div>
                    {auth.user && (
                        <div className="flex items-center gap-3">
                            <span className="hidden text-sm text-zinc-500 sm:inline">{auth.user.name}</span>
                            <span
                                className="grid size-8 place-items-center rounded-full bg-zinc-900 text-xs font-semibold text-white dark:bg-white dark:text-zinc-900"
                                aria-hidden
                            >
                                {auth.user.name.slice(0, 1).toUpperCase()}
                            </span>
                            <Button variant="ghost" onClick={() => router.post('/logout')}>
                                Log out
                            </Button>
                        </div>
                    )}
                </div>
            </header>
            <main className="flex flex-1 flex-col">{children}</main>
        </div>
    );
}
