import { Form, Link } from '@inertiajs/react';
import { Button, Field, Input } from '@/components/ui';
import AuthLayout from '@/layouts/AuthLayout';

export default function Register() {
    return (
        <AuthLayout
            title="Create your account"
            subtitle={
                <>
                    Already have one?{' '}
                    <Link
                        href="/login"
                        className="font-medium text-zinc-900 underline-offset-4 hover:underline dark:text-white"
                    >
                        Log in
                    </Link>
                </>
            }
        >
            <Form
                action="/register"
                method="post"
                resetOnError={['password', 'password_confirmation']}
                className="grid gap-4"
            >
                {({ errors, processing }) => (
                    <>
                        <Field label="Name" error={errors.name}>
                            <Input name="name" autoComplete="name" autoFocus required />
                        </Field>
                        <Field label="Email" error={errors.email}>
                            <Input name="email" type="email" autoComplete="email" required />
                        </Field>
                        <Field label="Password" error={errors.password}>
                            <Input name="password" type="password" autoComplete="new-password" required />
                        </Field>
                        <Field label="Confirm password" error={errors.password_confirmation}>
                            <Input name="password_confirmation" type="password" autoComplete="new-password" required />
                        </Field>
                        <Button type="submit" disabled={processing} className="mt-2 h-10">
                            Create account
                        </Button>
                    </>
                )}
            </Form>
        </AuthLayout>
    );
}
