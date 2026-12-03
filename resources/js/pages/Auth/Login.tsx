import { Form, Link } from '@inertiajs/react';
import { Button, Field, Input } from '@/components/ui';
import AuthLayout from '@/layouts/AuthLayout';

export default function Login() {
    return (
        <AuthLayout
            title="Welcome back"
            subtitle={
                <>
                    New here?{' '}
                    <Link
                        href="/register"
                        className="font-medium text-zinc-900 underline-offset-4 hover:underline dark:text-white"
                    >
                        Create an account
                    </Link>
                </>
            }
        >
            <Form action="/login" method="post" resetOnError={['password']} className="grid gap-4">
                {({ errors, processing }) => (
                    <>
                        <Field label="Email" error={errors.email}>
                            <Input name="email" type="email" autoComplete="email" autoFocus required />
                        </Field>
                        <Field label="Password" error={errors.password}>
                            <Input name="password" type="password" autoComplete="current-password" required />
                        </Field>
                        <label className="flex items-center gap-2 text-sm text-zinc-600 dark:text-zinc-400">
                            <input type="checkbox" name="remember" value="1" className="rounded border-zinc-300" />
                            Remember me
                        </label>
                        <Button type="submit" disabled={processing} className="mt-2 h-10">
                            Log in
                        </Button>
                    </>
                )}
            </Form>
        </AuthLayout>
    );
}
