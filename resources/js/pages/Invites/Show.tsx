import { Link, router, usePage } from '@inertiajs/react';
import { useState } from 'react';
import { Button } from '@/components/ui';
import AuthLayout from '@/layouts/AuthLayout';
import type { Role, SharedProps } from '@/types';

interface Props {
    invite: {
        board_id: number;
        board: string;
        inviter: string;
        email: string;
        role: Exclude<Role, 'owner'>;
        state: 'pending' | 'accepted' | 'expired' | 'revoked';
    };
    member: boolean;
}

const closed = {
    accepted: 'This invite has already been used.',
    expired: 'This invite has expired. Ask for a new one.',
    revoked: 'This invite was withdrawn.',
};

export default function Show({ invite, member }: Props) {
    const { errors, auth } = usePage<SharedProps>().props;
    const [processing, setProcessing] = useState(false);
    const board = `/boards/${invite.board_id}`;
    const article = invite.role === 'viewer' ? 'a viewer' : 'an editor';

    const accept = () =>
        router.post(
            window.location.href,
            {},
            { onStart: () => setProcessing(true), onFinish: () => setProcessing(false) },
        );

    return (
        <AuthLayout
            title={`Join “${invite.board}”`}
            subtitle={
                <>
                    {invite.inviter} invited <span className="font-medium">{invite.email}</span> to work on this board
                    as {article}.
                </>
            }
        >
            {errors.invite && <p className="mb-4 text-sm text-red-600 dark:text-red-400">{errors.invite}</p>}
            {member ? (
                <div className="grid gap-4">
                    <p className="text-sm text-zinc-600 dark:text-zinc-400">You're already on this board.</p>
                    <Button onClick={() => router.visit(board)}>Open the board</Button>
                </div>
            ) : invite.state === 'pending' ? (
                <div className="grid gap-3">
                    <Button onClick={accept} disabled={processing} className="h-10">
                        Accept and open the board
                    </Button>
                    <p className="text-xs text-zinc-500">
                        Signed in as {auth.user?.email}.{' '}
                        <Link href="/logout" method="post" as="button" className="underline underline-offset-2">
                            Not you?
                        </Link>
                    </p>
                </div>
            ) : (
                <div className="grid gap-4">
                    <p className="text-sm text-zinc-600 dark:text-zinc-400">{closed[invite.state]}</p>
                    <Button variant="secondary" onClick={() => router.visit('/boards')}>
                        Go to your boards
                    </Button>
                </div>
            )}
        </AuthLayout>
    );
}
