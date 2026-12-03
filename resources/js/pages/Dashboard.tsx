import { useForm } from '@inertiajs/react';

interface Props {
    user: {
        id: number;
        name: string;
        email: string;
    };
}

export default function Dashboard({ user }: Props) {
    const form = useForm({});

    return (
        <main className="flex min-h-screen items-center justify-center bg-slate-50 px-4">
            <section className="w-full max-w-lg rounded-2xl border border-slate-200 bg-white p-6 shadow-sm sm:p-8">
                <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
                    <div>
                        <p className="text-sm text-slate-500">Signed in as</p>
                        <h1 className="text-2xl font-semibold text-slate-900">{user.name}</h1>
                        <p className="mt-1 text-sm text-slate-600">{user.email}</p>
                    </div>

                    <button
                        type="button"
                        onClick={() => form.post('/logout')}
                        disabled={form.processing}
                        className="rounded-lg border border-slate-300 px-4 py-2 text-sm font-semibold text-slate-700 hover:bg-slate-50 disabled:opacity-60"
                    >
                        Log out
                    </button>
                </div>
            </section>
        </main>
    );
}
