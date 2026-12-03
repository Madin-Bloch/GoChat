import { Link, usePage } from '@inertiajs/react';

interface PageProps extends Record<string, unknown> {
    auth: {
        user: {
            id: number;
            name: string;
            email: string;
        } | null;
    };
}

export default function Welcome() {
    const { auth } = usePage<PageProps>().props;

    return (
        <main className="flex min-h-screen items-center justify-center bg-slate-50 px-4 py-12">
            <section className="w-full max-w-2xl text-center">
                <div className="mx-auto flex size-14 items-center justify-center rounded-2xl bg-slate-900 text-xl font-bold text-white">
                    C
                </div>

                <h1 className="mt-6 text-4xl font-semibold tracking-tight text-slate-900 sm:text-5xl">ChatGo</h1>
                <p className="mx-auto mt-4 max-w-lg text-base text-slate-600 sm:text-lg">
                    A simple, fast place to connect and chat.
                </p>

                {auth.user ? (
                    <div className="mt-8 flex flex-col justify-center gap-3 sm:flex-row">
                        <Link
                            href="/dashboard"
                            className="rounded-lg bg-slate-900 px-6 py-3 text-sm font-semibold text-white"
                        >
                            Open dashboard
                        </Link>
                    </div>
                ) : (
                    <div className="mt-8 flex flex-col justify-center gap-3 sm:flex-row">
                        <Link
                            href="/login"
                            className="rounded-lg border border-slate-300 bg-white px-6 py-3 text-sm font-semibold text-slate-900"
                        >
                            Login
                        </Link>
                        <Link
                            href="/register"
                            className="rounded-lg bg-slate-900 px-6 py-3 text-sm font-semibold text-white"
                        >
                            Sign up
                        </Link>
                    </div>
                )}
            </section>
        </main>
    );
}
