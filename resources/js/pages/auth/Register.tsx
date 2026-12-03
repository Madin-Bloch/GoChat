import { Link, useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';

export default function Register() {
    const form = useForm({
        name: '',
        email: '',
        password: '',
        password_confirmation: '',
    });

    function submit(event: FormEvent) {
        event.preventDefault();
        form.post('/register');
    }

    return (
        <main className="flex min-h-screen items-center justify-center bg-slate-50 px-4 py-10">
            <section className="w-full max-w-md rounded-2xl border border-slate-200 bg-white p-6 shadow-sm sm:p-8">
                <h1 className="text-2xl font-semibold text-slate-900">Create your ChatGo account</h1>
                <p className="mt-2 text-sm text-slate-500">Start with a simple account.</p>

                <form onSubmit={submit} className="mt-6 space-y-4">
                    <label className="block text-sm font-medium text-slate-700">
                        Name
                        <input
                            name="name"
                            value={form.data.name}
                            onChange={(event) => form.setData('name', event.target.value)}
                            autoComplete="name"
                            className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2.5 outline-none focus:border-slate-900"
                        />
                        {form.errors.name && (
                            <span className="mt-1 block text-xs text-red-600">{form.errors.name}</span>
                        )}
                    </label>

                    <label className="block text-sm font-medium text-slate-700">
                        Email
                        <input
                            type="email"
                            name="email"
                            value={form.data.email}
                            onChange={(event) => form.setData('email', event.target.value)}
                            autoComplete="email"
                            className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2.5 outline-none focus:border-slate-900"
                        />
                        {form.errors.email && (
                            <span className="mt-1 block text-xs text-red-600">{form.errors.email}</span>
                        )}
                    </label>

                    <label className="block text-sm font-medium text-slate-700">
                        Password
                        <input
                            type="password"
                            name="password"
                            value={form.data.password}
                            onChange={(event) => form.setData('password', event.target.value)}
                            autoComplete="new-password"
                            className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2.5 outline-none focus:border-slate-900"
                        />
                        {form.errors.password && (
                            <span className="mt-1 block text-xs text-red-600">{form.errors.password}</span>
                        )}
                    </label>

                    <label className="block text-sm font-medium text-slate-700">
                        Confirm password
                        <input
                            type="password"
                            name="password_confirmation"
                            value={form.data.password_confirmation}
                            onChange={(event) => form.setData('password_confirmation', event.target.value)}
                            autoComplete="new-password"
                            className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2.5 outline-none focus:border-slate-900"
                        />
                    </label>

                    <button
                        type="submit"
                        disabled={form.processing}
                        className="w-full rounded-lg bg-slate-900 px-4 py-2.5 text-sm font-semibold text-white disabled:opacity-60"
                    >
                        {form.processing ? 'Creating account...' : 'Create account'}
                    </button>
                </form>

                <p className="mt-6 text-center text-sm text-slate-600">
                    Already have an account?{' '}
                    <Link href="/login" className="font-semibold text-slate-900 underline underline-offset-4">
                        Log in
                    </Link>
                </p>
            </section>
        </main>
    );
}
