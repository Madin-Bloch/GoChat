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

function CheckIcon() {
    return (
        <svg viewBox="0 0 20 20" fill="none" aria-hidden="true" className="size-5">
            <path d="m5 10 3.2 3.2L15.5 6" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" />
        </svg>
    );
}

function ArrowIcon() {
    return (
        <svg viewBox="0 0 20 20" fill="none" aria-hidden="true" className="size-4">
            <path d="M4 10h12m-5-5 5 5-5 5" stroke="currentColor" strokeWidth="1.7" strokeLinecap="round" strokeLinejoin="round" />
        </svg>
    );
}

function BrandMark() {
    return (
        <span className="flex size-10 items-center justify-center rounded-2xl bg-blue-600 text-white shadow-lg shadow-blue-600/20">
            <svg viewBox="0 0 24 24" fill="none" className="size-6" aria-hidden="true">
                <path d="M5 6.75A2.75 2.75 0 0 1 7.75 4h8.5A2.75 2.75 0 0 1 19 6.75v5.5A2.75 2.75 0 0 1 16.25 15H11l-4.5 4v-4.3A2.75 2.75 0 0 1 5 12.5v-5.75Z" stroke="currentColor" strokeWidth="1.7" strokeLinejoin="round" />
                <path d="M9 8.5h6M9 11.5h3.5" stroke="currentColor" strokeWidth="1.7" strokeLinecap="round" />
            </svg>
        </span>
    );
}

function Avatar({ initials, color }: { initials: string; color: string }) {
    return (
        <span className={`flex size-9 shrink-0 items-center justify-center rounded-full text-xs font-bold text-white ${color}`}>
            {initials}
        </span>
    );
}

function ChatPreview() {
    return (
        <div className="relative mx-auto w-full max-w-[570px]">
            <div className="absolute -inset-5 rounded-[2.5rem] bg-blue-200/40 blur-3xl" />
            <div className="absolute -right-5 top-12 hidden rounded-2xl border border-blue-100 bg-white px-4 py-3 shadow-xl shadow-blue-900/10 sm:block">
                <div className="flex items-center gap-2.5">
                    <span className="flex size-8 items-center justify-center rounded-full bg-emerald-100 text-emerald-700">
                        <CheckIcon />
                    </span>
                    <div>
                        <p className="text-xs font-semibold text-slate-900">Message delivered</p>
                        <p className="text-[11px] text-slate-500">Just now</p>
                    </div>
                </div>
            </div>
            <div className="absolute -left-8 bottom-16 hidden rounded-2xl border border-blue-100 bg-white px-4 py-3 shadow-xl shadow-blue-900/10 sm:block">
                <div className="flex items-center gap-2.5">
                    <span className="flex size-8 items-center justify-center rounded-full bg-blue-50 text-blue-600">
                        <svg viewBox="0 0 20 20" fill="none" className="size-4" aria-hidden="true"><path d="M3 10h14M10 3v14" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" /></svg>
                    </span>
                    <div>
                        <p className="text-xs font-semibold text-slate-900">A new connection</p>
                        <p className="text-[11px] text-slate-500">Always one click away</p>
                    </div>
                </div>
            </div>

            <div className="relative overflow-hidden rounded-[1.8rem] border border-slate-200/80 bg-white shadow-2xl shadow-blue-950/10 sm:rounded-[2rem]">
                <div className="flex items-center justify-between border-b border-slate-100 px-5 py-4 sm:px-6">
                    <div className="flex items-center gap-3">
                        <BrandMark />
                        <div>
                            <p className="text-sm font-bold tracking-tight text-slate-900">ChatGo</p>
                            <p className="text-[11px] text-slate-500">Your conversations</p>
                        </div>
                    </div>
                    <div className="flex items-center gap-1.5">
                        <span className="size-2 rounded-full bg-emerald-500" />
                        <span className="text-xs font-medium text-slate-500">Connected</span>
                    </div>
                </div>

                <div className="grid min-h-[390px] grid-cols-[minmax(112px,0.78fr)_1.5fr] sm:min-h-[430px] sm:grid-cols-[190px_1fr]">
                    <aside className="border-r border-slate-100 bg-slate-50/70 p-3 sm:p-4">
                        <div className="mb-4 flex items-center justify-between">
                            <p className="text-[11px] font-bold uppercase tracking-[0.12em] text-slate-400">Messages</p>
                            <span className="rounded-md bg-blue-100 px-1.5 py-0.5 text-[10px] font-bold text-blue-700">3</span>
                        </div>
                        <div className="space-y-2">
                            <div className="rounded-xl border border-blue-100 bg-blue-50 p-2 sm:p-3">
                                <div className="flex items-center gap-2">
                                    <Avatar initials="AM" color="bg-violet-500" />
                                    <div className="min-w-0">
                                        <p className="truncate text-[11px] font-semibold text-slate-900 sm:text-xs">Alex Morgan</p>
                                        <p className="hidden truncate text-[10px] text-slate-500 sm:block">Sounds good!</p>
                                    </div>
                                </div>
                            </div>
                            <div className="rounded-xl p-2 sm:p-3">
                                <div className="flex items-center gap-2">
                                    <Avatar initials="SJ" color="bg-amber-500" />
                                    <div className="min-w-0">
                                        <p className="truncate text-[11px] font-semibold text-slate-700 sm:text-xs">Sarah Jones</p>
                                        <p className="hidden truncate text-[10px] text-slate-400 sm:block">See you soon</p>
                                    </div>
                                </div>
                            </div>
                            <div className="rounded-xl p-2 sm:p-3">
                                <div className="flex items-center gap-2">
                                    <Avatar initials="DL" color="bg-emerald-500" />
                                    <div className="min-w-0">
                                        <p className="truncate text-[11px] font-semibold text-slate-700 sm:text-xs">David Lee</p>
                                        <p className="hidden truncate text-[10px] text-slate-400 sm:block">Photo looks great</p>
                                    </div>
                                </div>
                            </div>
                        </div>
                    </aside>

                    <section className="flex min-w-0 flex-col bg-white">
                        <div className="flex items-center gap-3 border-b border-slate-100 px-3 py-3 sm:px-5">
                            <Avatar initials="AM" color="bg-violet-500" />
                            <div className="min-w-0">
                                <p className="text-xs font-bold text-slate-900 sm:text-sm">Alex Morgan</p>
                                <p className="flex items-center gap-1 text-[10px] text-emerald-600 sm:text-[11px]"><span className="size-1.5 rounded-full bg-emerald-500" /> Online</p>
                            </div>
                            <div className="ml-auto flex gap-1.5 text-slate-400">
                                <span className="flex size-8 items-center justify-center rounded-full bg-slate-50"><svg viewBox="0 0 20 20" fill="none" className="size-4" aria-hidden="true"><path d="M6 3.5h2l1.2 3-1.5 1.2a11 11 0 0 0 4.6 4.6l1.2-1.5 3 1.2v2A1.5 1.5 0 0 1 15 15.5 11.5 11.5 0 0 1 4.5 5 1.5 1.5 0 0 1 6 3.5Z" stroke="currentColor" strokeWidth="1.3" strokeLinejoin="round" /></svg></span>
                                <span className="flex size-8 items-center justify-center rounded-full bg-slate-50"><svg viewBox="0 0 20 20" fill="currentColor" className="size-4" aria-hidden="true"><circle cx="4" cy="10" r="1.2"/><circle cx="10" cy="10" r="1.2"/><circle cx="16" cy="10" r="1.2"/></svg></span>
                            </div>
                        </div>

                        <div className="flex flex-1 flex-col justify-end gap-3 bg-[radial-gradient(circle_at_top_right,rgba(219,234,254,0.45),transparent_45%)] px-3 py-4 sm:px-5 sm:py-5">
                            <p className="self-center rounded-full bg-slate-100 px-3 py-1 text-[9px] font-medium text-slate-400 sm:text-[10px]">Today · 10:42 AM</p>
                            <div className="flex items-end gap-2">
                                <Avatar initials="AM" color="bg-violet-500" />
                                <div className="max-w-[82%] rounded-2xl rounded-bl-md bg-slate-100 px-3 py-2.5 sm:px-4">
                                    <p className="text-[11px] leading-relaxed text-slate-700 sm:text-xs">Hey! Are we still on for the project review?</p>
                                    <p className="mt-1 text-right text-[9px] text-slate-400">10:42 AM</p>
                                </div>
                            </div>
                            <div className="max-w-[84%] self-end rounded-2xl rounded-br-md bg-blue-600 px-3 py-2.5 text-white shadow-md shadow-blue-600/15 sm:px-4">
                                <p className="text-[11px] leading-relaxed sm:text-xs">Absolutely! I have everything ready. See you there.</p>
                                <div className="mt-1 flex items-center justify-end gap-1 text-[9px] text-blue-100">10:43 AM <CheckIcon /></div>
                            </div>
                            <div className="flex items-end gap-2">
                                <Avatar initials="AM" color="bg-violet-500" />
                                <div className="rounded-2xl rounded-bl-md bg-slate-100 px-3 py-2.5 sm:px-4">
                                    <p className="text-[11px] leading-relaxed text-slate-700 sm:text-xs">Perfect. Talk soon 👋</p>
                                    <p className="mt-1 text-right text-[9px] text-slate-400">10:43 AM</p>
                                </div>
                            </div>
                        </div>

                        <div className="border-t border-slate-100 p-3 sm:p-4">
                            <div className="flex items-center gap-2 rounded-xl border border-slate-200 bg-slate-50 px-3 py-2.5">
                                <span className="text-lg leading-none text-slate-400">＋</span>
                                <span className="flex-1 text-[11px] text-slate-400 sm:text-xs">Write a message...</span>
                                <span className="flex size-7 items-center justify-center rounded-lg bg-blue-600 text-white"><ArrowIcon /></span>
                            </div>
                        </div>
                    </section>
                </div>
            </div>
            <p className="mt-4 text-center text-[11px] font-medium text-slate-400">A simple preview of the ChatGo experience</p>
        </div>
    );
}

export default function Welcome() {
    const { auth } = usePage<PageProps>().props;

    const primaryHref = auth.user ? '/dashboard' : '/register';
    const primaryLabel = auth.user ? 'Open your chats' : 'Get started — it’s free';

    return (
        <main className="min-h-screen overflow-hidden bg-white text-slate-900">
            <div className="pointer-events-none absolute inset-x-0 top-0 -z-0 h-[760px] bg-[radial-gradient(ellipse_at_top,rgba(219,234,254,0.72),transparent_68%)]" />
            <header className="relative z-10 mx-auto flex w-full max-w-7xl items-center justify-between px-5 py-5 sm:px-8 lg:px-10">
                <Link href="/" className="flex items-center gap-2.5">
                    <BrandMark />
                    <span className="text-xl font-extrabold tracking-tight text-slate-950">ChatGo<span className="text-blue-600">.</span></span>
                </Link>

                <nav className="hidden items-center gap-1 rounded-full border border-white/80 bg-white/80 p-1.5 shadow-lg shadow-blue-900/5 backdrop-blur-xl md:flex">
                    <a href="#features" className="rounded-full px-5 py-2 text-sm font-medium text-slate-600 transition hover:bg-blue-50 hover:text-blue-700">Features</a>
                    <a href="#how-it-works" className="rounded-full px-5 py-2 text-sm font-medium text-slate-600 transition hover:bg-blue-50 hover:text-blue-700">How it works</a>
                    <a href="#privacy" className="rounded-full px-5 py-2 text-sm font-medium text-slate-600 transition hover:bg-blue-50 hover:text-blue-700">Privacy</a>
                </nav>

                <div className="flex items-center gap-2">
                    {!auth.user && <Link href="/login" className="hidden rounded-full px-4 py-2.5 text-sm font-semibold text-slate-600 transition hover:bg-white hover:text-blue-700 sm:inline-flex">Log in</Link>}
                    <Link href={primaryHref} className="inline-flex items-center gap-2 rounded-full bg-blue-600 px-5 py-2.5 text-sm font-semibold text-white shadow-lg shadow-blue-600/20 transition hover:-translate-y-0.5 hover:bg-blue-700">
                        {auth.user ? 'Dashboard' : 'Create account'} <ArrowIcon />
                    </Link>
                </div>
            </header>

            <section className="relative z-10 mx-auto grid max-w-7xl items-center gap-14 px-5 pb-20 pt-12 sm:px-8 sm:pt-16 lg:grid-cols-[0.92fr_1.08fr] lg:gap-10 lg:px-10 lg:pb-28 lg:pt-20">
                <div className="max-w-2xl">
                    <div className="inline-flex items-center gap-2 rounded-full border border-blue-100 bg-white/80 px-3.5 py-2 text-xs font-semibold text-blue-700 shadow-sm shadow-blue-900/5">
                        <span className="size-2 rounded-full bg-emerald-500 ring-4 ring-emerald-100" />
                        A calmer way to stay connected
                    </div>
                    <h1 className="mt-7 text-[2.85rem] leading-[1.08] font-extrabold tracking-[-0.055em] text-slate-950 sm:text-6xl lg:text-[4.35rem]">
                        Good conversations. <span className="text-blue-600">No noise.</span>
                    </h1>
                    <p className="mt-6 max-w-xl text-base leading-8 text-slate-600 sm:text-lg">
                        ChatGo keeps your one-to-one conversations simple. Find people, send a message, and pick up right where you left off.
                    </p>
                    <div className="mt-8 flex flex-col gap-3 sm:flex-row">
                        <Link href={primaryHref} className="inline-flex items-center justify-center gap-2 rounded-full bg-blue-600 px-7 py-4 text-sm font-bold text-white shadow-xl shadow-blue-600/20 transition hover:-translate-y-0.5 hover:bg-blue-700">
                            {primaryLabel} <ArrowIcon />
                        </Link>
                        <a href="#features" className="inline-flex items-center justify-center rounded-full border border-slate-200 bg-white px-7 py-4 text-sm font-bold text-slate-700 transition hover:border-blue-200 hover:bg-blue-50">
                            Explore features
                        </a>
                    </div>
                    <div className="mt-9 flex flex-wrap items-center gap-x-6 gap-y-3 text-xs font-medium text-slate-500">
                        <span className="flex items-center gap-2"><CheckIcon /> Private one-to-one chats</span>
                        <span className="flex items-center gap-2"><CheckIcon /> Real-time messages</span>
                    </div>
                </div>

                <div className="relative px-1 sm:px-5 lg:px-0">
                    <ChatPreview />
                </div>
            </section>

            <section id="features" className="relative z-10 border-y border-slate-100 bg-slate-50/70 px-5 py-20 sm:px-8 lg:px-10 lg:py-24">
                <div className="mx-auto max-w-7xl">
                    <div className="mx-auto max-w-2xl text-center">
                        <p className="text-xs font-bold tracking-[0.2em] text-blue-600 uppercase">Made for real conversations</p>
                        <h2 className="mt-4 text-3xl font-extrabold tracking-tight text-slate-950 sm:text-4xl">Everything you need. Nothing in the way.</h2>
                        <p className="mt-4 text-base leading-7 text-slate-600">The essentials are right where you expect them, so you can focus on the people you talk to.</p>
                    </div>

                    <div className="mt-12 grid gap-5 md:grid-cols-3">
                        <article className="rounded-3xl border border-slate-200/80 bg-white p-7 shadow-sm shadow-slate-900/[0.02] transition hover:-translate-y-1 hover:shadow-xl hover:shadow-blue-900/5">
                            <span className="flex size-12 items-center justify-center rounded-2xl bg-blue-50 text-blue-600">
                                <svg viewBox="0 0 24 24" fill="none" className="size-6" aria-hidden="true"><path d="M5 6.75A2.75 2.75 0 0 1 7.75 4h8.5A2.75 2.75 0 0 1 19 6.75v5.5A2.75 2.75 0 0 1 16.25 15H11l-4.5 4v-4.3A2.75 2.75 0 0 1 5 12.5V6.75Z" stroke="currentColor" strokeWidth="1.7" strokeLinejoin="round"/><path d="M9 8.5h6M9 11.5h3.5" stroke="currentColor" strokeWidth="1.7" strokeLinecap="round"/></svg>
                            </span>
                            <h3 className="mt-6 text-lg font-bold text-slate-900">Private conversations</h3>
                            <p className="mt-3 text-sm leading-7 text-slate-600">Start a direct conversation with another person. Your chat stays between its two participants.</p>
                        </article>
                        <article className="rounded-3xl border border-slate-200/80 bg-white p-7 shadow-sm shadow-slate-900/[0.02] transition hover:-translate-y-1 hover:shadow-xl hover:shadow-blue-900/5">
                            <span className="flex size-12 items-center justify-center rounded-2xl bg-sky-50 text-sky-600">
                                <svg viewBox="0 0 24 24" fill="none" className="size-6" aria-hidden="true"><path d="M4 12a8 8 0 1 1 2.35 5.65M4 17v-5h5M12 7v5l3 2" stroke="currentColor" strokeWidth="1.7" strokeLinecap="round" strokeLinejoin="round"/></svg>
                            </span>
                            <h3 className="mt-6 text-lg font-bold text-slate-900">Messages in real time</h3>
                            <p className="mt-3 text-sm leading-7 text-slate-600">New messages appear as the conversation happens. No need to keep refreshing the page.</p>
                        </article>
                        <article id="privacy" className="rounded-3xl border border-slate-200/80 bg-white p-7 shadow-sm shadow-slate-900/[0.02] transition hover:-translate-y-1 hover:shadow-xl hover:shadow-blue-900/5">
                            <span className="flex size-12 items-center justify-center rounded-2xl bg-indigo-50 text-indigo-600">
                                <svg viewBox="0 0 24 24" fill="none" className="size-6" aria-hidden="true"><path d="M12 3.5 19 6v5.5c0 4.3-2.9 7.4-7 9-4.1-1.6-7-4.7-7-9V6l7-2.5Z" stroke="currentColor" strokeWidth="1.7" strokeLinejoin="round"/><path d="m9 12 2 2 4-4" stroke="currentColor" strokeWidth="1.7" strokeLinecap="round" strokeLinejoin="round"/></svg>
                            </span>
                            <h3 className="mt-6 text-lg font-bold text-slate-900">Built around privacy</h3>
                            <p className="mt-3 text-sm leading-7 text-slate-600">Only conversation participants can access their private chat channel. Sign in to keep your chats tied to your account.</p>
                        </article>
                    </div>
                </div>
            </section>

            <section id="how-it-works" className="relative z-10 mx-auto max-w-7xl px-5 py-20 sm:px-8 lg:px-10 lg:py-24">
                <div className="grid items-center gap-12 lg:grid-cols-2 lg:gap-20">
                    <div>
                        <p className="text-xs font-bold tracking-[0.2em] text-blue-600 uppercase">Get going in minutes</p>
                        <h2 className="mt-4 text-3xl font-extrabold tracking-tight text-slate-950 sm:text-4xl">A few steps to a better conversation.</h2>
                        <p className="mt-5 max-w-lg text-base leading-8 text-slate-600">No complicated setup. Create your account, find someone, and start talking.</p>
                        <Link href={primaryHref} className="mt-8 inline-flex items-center gap-2 rounded-full bg-slate-950 px-6 py-3.5 text-sm font-bold text-white transition hover:bg-blue-700">{primaryLabel} <ArrowIcon /></Link>
                    </div>
                    <div className="space-y-4">
                        {[
                            { number: '01', title: 'Create your account', detail: 'Sign up with your name, email, and password.' },
                            { number: '02', title: 'Find a person', detail: 'Search for someone and open a private conversation.' },
                            { number: '03', title: 'Start chatting', detail: 'Send a message and continue the conversation in real time.' },
                        ].map((step) => (
                            <div key={step.number} className="flex gap-5 rounded-2xl border border-slate-200 bg-white p-5 sm:p-6">
                                <span className="flex size-11 shrink-0 items-center justify-center rounded-xl bg-blue-50 text-sm font-extrabold text-blue-700">{step.number}</span>
                                <div>
                                    <h3 className="font-bold text-slate-900">{step.title}</h3>
                                    <p className="mt-1.5 text-sm leading-6 text-slate-600">{step.detail}</p>
                                </div>
                            </div>
                        ))}
                    </div>
                </div>
            </section>

            <section className="relative z-10 px-5 pb-20 sm:px-8 lg:px-10 lg:pb-24">
                <div className="mx-auto max-w-7xl overflow-hidden rounded-[2rem] bg-blue-600 px-7 py-14 text-center text-white shadow-2xl shadow-blue-900/15 sm:px-12 sm:py-16">
                    <div className="pointer-events-none absolute" />
                    <p className="text-xs font-bold tracking-[0.2em] text-blue-100 uppercase">Your next conversation starts here</p>
                    <h2 className="mx-auto mt-4 max-w-2xl text-3xl font-extrabold tracking-tight sm:text-4xl">Stay close to the people who matter.</h2>
                    <p className="mx-auto mt-4 max-w-xl text-sm leading-7 text-blue-100 sm:text-base">Join ChatGo and keep your conversations simple, clear, and easy to reach.</p>
                    <Link href={primaryHref} className="mt-8 inline-flex items-center gap-2 rounded-full bg-white px-7 py-3.5 text-sm font-bold text-blue-700 shadow-lg transition hover:-translate-y-0.5 hover:bg-blue-50">{primaryLabel} <ArrowIcon /></Link>
                </div>
            </section>

            <footer className="relative z-10 border-t border-slate-100 bg-white px-5 py-8 sm:px-8 lg:px-10">
                <div className="mx-auto flex max-w-7xl flex-col items-center justify-between gap-4 sm:flex-row">
                    <Link href="/" className="flex items-center gap-2.5"><BrandMark /><span className="font-extrabold tracking-tight text-slate-900">ChatGo<span className="text-blue-600">.</span></span></Link>
                    <p className="text-xs text-slate-500">Simple conversations, made easier.</p>
                    <div className="flex items-center gap-5 text-xs font-medium text-slate-500">
                        <Link href="/login" className="transition hover:text-blue-700">Log in</Link>
                        <Link href="/register" className="transition hover:text-blue-700">Create account</Link>
                    </div>
                </div>
            </footer>
        </main>
    );
}
