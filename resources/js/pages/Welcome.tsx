import { Head, Link } from '@inertiajs/react';

const steps = [
    {
        number: '01',
        title: 'Collect',
        availability: 'Available now',
        description:
            'Bring your leads in with a mapped CSV import and a clear record of what was added, updated, or skipped.',
    },
    {
        number: '02',
        title: 'Engage',
        availability: 'On the roadmap',
        description:
            'Create focused campaigns and understand delivery, clicks, replies, and other meaningful interactions.',
    },
    {
        number: '03',
        title: 'Qualify',
        availability: 'On the roadmap',
        description: 'See who is showing intent, why their score changed, and what your team should do next.',
    },
];

const principles = [
    {
        title: 'Intent over noise',
        description: 'Clicks, replies, and explicit requests matter more than an automatically loaded tracking pixel.',
    },
    {
        title: 'A clear reason',
        description:
            'Every qualification should point to the activity behind it, not hide behind an unexplained score.',
    },
    {
        title: 'The next useful action',
        description: 'Keep the focus on who to follow up with, why now, and what to do next.',
    },
];

export default function Welcome() {
    return (
        <>
            <Head title="LeadPulse - Find interest. Identify opportunities. Convert leads.">
                <meta
                    name="description"
                    content="LeadPulse helps teams import leads, understand meaningful engagement, and identify who to follow up with."
                />
            </Head>
            <div className="min-h-screen bg-[#f7f8fa] text-slate-950">
                <header className="sticky top-0 z-20 border-b border-slate-200/80 bg-white/90 backdrop-blur">
                    <div className="mx-auto flex max-w-7xl items-center justify-between px-5 py-4 sm:px-8">
                        <Link href="/" className="flex items-center gap-2.5" aria-label="LeadPulse home">
                            <span className="grid size-9 place-items-center rounded-xl bg-indigo-600 text-sm font-bold text-white">
                                LP
                            </span>
                            <span className="text-lg font-semibold tracking-tight">LeadPulse</span>
                        </Link>
                        <nav aria-label="Main navigation" className="flex items-center gap-3 sm:gap-6">
                            <a
                                href="#how-it-works"
                                className="hidden text-sm font-medium text-slate-600 transition hover:text-slate-950 sm:inline"
                            >
                                How it works
                            </a>
                            <a
                                href="#principles"
                                className="hidden text-sm font-medium text-slate-600 transition hover:text-slate-950 sm:inline"
                            >
                                Our approach
                            </a>
                            <Link
                                href="/login"
                                className="text-sm font-semibold text-slate-700 transition hover:text-indigo-700"
                            >
                                Sign in
                            </Link>
                            <Link
                                href="/register"
                                className="inline-flex min-h-10 items-center rounded-lg bg-indigo-600 px-4 text-sm font-semibold text-white shadow-sm transition hover:bg-indigo-700 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-indigo-600"
                            >
                                Get started
                            </Link>
                        </nav>
                    </div>
                </header>

                <main>
                    <section className="relative isolate overflow-hidden border-b border-slate-200 bg-white">
                        <div
                            aria-hidden="true"
                            className="absolute -right-36 -top-40 -z-10 size-[34rem] rounded-full bg-indigo-100/70 blur-3xl"
                        />
                        <div className="mx-auto grid max-w-7xl items-center gap-14 px-5 py-20 sm:px-8 sm:py-28 lg:grid-cols-[1.05fr_0.95fr] lg:gap-20">
                            <div>
                                <p className="inline-flex items-center gap-2 rounded-full border border-indigo-100 bg-indigo-50 px-3 py-1.5 text-xs font-semibold tracking-wide text-indigo-800">
                                    <span className="size-1.5 rounded-full bg-indigo-600" />
                                    FIND INTEREST. IDENTIFY OPPORTUNITIES. CONVERT LEADS.
                                </p>
                                <h1 className="mt-7 max-w-2xl text-4xl font-semibold leading-tight tracking-tight text-slate-950 sm:text-5xl lg:text-6xl">
                                    Know which leads are ready for a real conversation.
                                </h1>
                                <p className="mt-6 max-w-xl text-lg leading-8 text-slate-600">
                                    LeadPulse is being built to turn lead and campaign activity into clear, explainable
                                    next steps - without the weight of a full CRM.
                                </p>
                                <div className="mt-8 flex flex-col gap-3 sm:flex-row">
                                    <Link
                                        href="/register"
                                        className="inline-flex min-h-12 items-center justify-center rounded-xl bg-indigo-600 px-6 text-sm font-semibold text-white shadow-sm transition hover:bg-indigo-700 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-indigo-600"
                                    >
                                        Create your account
                                    </Link>
                                    <a
                                        href="#how-it-works"
                                        className="inline-flex min-h-12 items-center justify-center rounded-xl border border-slate-300 bg-white px-6 text-sm font-semibold text-slate-700 transition hover:border-slate-400 hover:bg-slate-50"
                                    >
                                        Explore the workflow
                                    </a>
                                </div>
                                <p className="mt-5 text-sm text-slate-500">
                                    Start with lead imports. Campaigns and qualification are on the roadmap.
                                </p>
                            </div>

                            <div className="mx-auto w-full max-w-lg">
                                <div className="rounded-3xl border border-slate-200 bg-white p-5 shadow-[0_24px_70px_rgba(15,23,42,0.12)] sm:p-7">
                                    <div className="flex items-start justify-between gap-4">
                                        <div>
                                            <p className="text-xs font-semibold uppercase tracking-[0.16em] text-slate-500">
                                                Illustrative preview
                                            </p>
                                            <h2 className="mt-2 text-lg font-semibold">A lead with intent</h2>
                                        </div>
                                        <span className="rounded-full bg-amber-50 px-3 py-1 text-xs font-semibold text-amber-800 ring-1 ring-amber-200">
                                            Example only
                                        </span>
                                    </div>

                                    <div className="mt-7 flex items-end justify-between border-b border-slate-100 pb-6">
                                        <div>
                                            <p className="text-sm font-medium text-slate-500">Engagement score</p>
                                            <p className="mt-1 text-sm text-slate-500">Based on meaningful activity</p>
                                        </div>
                                        <div className="text-right">
                                            <p className="text-4xl font-semibold tracking-tight text-indigo-700">
                                                85<span className="text-lg text-slate-400">/100</span>
                                            </p>
                                            <p className="mt-1 text-sm font-semibold text-emerald-700">Hot lead</p>
                                        </div>
                                    </div>

                                    <div className="mt-6">
                                        <p className="text-sm font-semibold text-slate-800">
                                            Why this lead is interesting
                                        </p>
                                        <ul className="mt-4 space-y-3">
                                            {[
                                                'Replied to a campaign email',
                                                'Clicked the pricing page link',
                                                'Returned to the website',
                                            ].map((activity) => (
                                                <li
                                                    key={activity}
                                                    className="flex items-center gap-3 text-sm text-slate-600"
                                                >
                                                    <span className="grid size-6 shrink-0 place-items-center rounded-full bg-emerald-50 text-xs font-bold text-emerald-700">
                                                        +
                                                    </span>
                                                    {activity}
                                                </li>
                                            ))}
                                        </ul>
                                    </div>

                                    <div className="mt-6 rounded-xl bg-indigo-50 px-4 py-3.5">
                                        <p className="text-xs font-semibold uppercase tracking-wide text-indigo-800">
                                            Suggested next step
                                        </p>
                                        <p className="mt-1 text-sm font-medium text-indigo-950">
                                            Assign a teammate to follow up personally.
                                        </p>
                                    </div>
                                    <p className="mt-4 text-xs leading-5 text-slate-500">
                                        Example only. Opens are a low-confidence signal and should not qualify a lead by
                                        themselves.
                                    </p>
                                </div>
                            </div>
                        </div>
                    </section>

                    <section id="how-it-works" className="mx-auto max-w-7xl px-5 py-20 sm:px-8 sm:py-24">
                        <div className="max-w-2xl">
                            <p className="text-sm font-semibold uppercase tracking-[0.16em] text-indigo-700">
                                A simpler path to opportunity
                            </p>
                            <h2 className="mt-3 text-3xl font-semibold tracking-tight sm:text-4xl">
                                From a list of names to a confident next step.
                            </h2>
                            <p className="mt-4 text-base leading-7 text-slate-600">
                                Keep collection, engagement, and qualification connected - without taking on a
                                heavyweight CRM.
                            </p>
                        </div>
                        <div className="mt-10 grid gap-5 md:grid-cols-3">
                            {steps.map((step) => (
                                <article
                                    key={step.number}
                                    className="rounded-2xl border border-slate-200 bg-white p-6 shadow-sm"
                                >
                                    <div className="flex items-center justify-between gap-3">
                                        <span className="text-sm font-semibold text-indigo-700">{step.number}</span>
                                        <span className="rounded-full bg-slate-100 px-2.5 py-1 text-[11px] font-semibold text-slate-600">
                                            {step.availability}
                                        </span>
                                    </div>
                                    <h3 className="mt-5 text-xl font-semibold">{step.title}</h3>
                                    <p className="mt-3 text-sm leading-6 text-slate-600">{step.description}</p>
                                </article>
                            ))}
                        </div>
                    </section>

                    <section id="principles" className="border-y border-slate-200 bg-white">
                        <div className="mx-auto grid max-w-7xl gap-12 px-5 py-20 sm:px-8 sm:py-24 lg:grid-cols-[0.8fr_1.2fr]">
                            <div>
                                <p className="text-sm font-semibold uppercase tracking-[0.16em] text-indigo-700">
                                    Built for useful signals
                                </p>
                                <h2 className="mt-3 text-3xl font-semibold tracking-tight sm:text-4xl">
                                    Know who is interested - and why.
                                </h2>
                                <p className="mt-4 text-base leading-7 text-slate-600">
                                    A score should be a transparent summary of activity, not a mysterious verdict.
                                    LeadPulse will favor explicit intent and show the evidence behind every suggestion.
                                </p>
                            </div>
                            <div className="grid gap-4 sm:grid-cols-3">
                                {principles.map((principle) => (
                                    <article key={principle.title} className="rounded-2xl bg-slate-50 p-5">
                                        <h3 className="font-semibold">{principle.title}</h3>
                                        <p className="mt-2 text-sm leading-6 text-slate-600">{principle.description}</p>
                                    </article>
                                ))}
                            </div>
                        </div>
                    </section>

                    <section className="mx-auto max-w-7xl px-5 py-20 sm:px-8 sm:py-24">
                        <div className="grid gap-8 rounded-3xl bg-slate-950 px-6 py-10 text-white sm:px-10 lg:grid-cols-[1fr_auto] lg:items-center lg:px-14">
                            <div className="max-w-2xl">
                                <p className="text-sm font-semibold uppercase tracking-[0.16em] text-indigo-300">
                                    Trust comes first
                                </p>
                                <h2 className="mt-3 text-2xl font-semibold tracking-tight sm:text-3xl">
                                    Respect the people behind every lead.
                                </h2>
                                <p className="mt-3 text-sm leading-6 text-slate-300">
                                    Consent, suppression, unsubscribe handling, bounce management, and verified sending
                                    domains are part of the product plan - not afterthoughts.
                                </p>
                            </div>
                            <Link
                                href="/register"
                                className="inline-flex min-h-12 items-center justify-center rounded-xl bg-white px-5 text-sm font-semibold text-slate-950 transition hover:bg-indigo-50 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-white"
                            >
                                Get started
                            </Link>
                        </div>
                    </section>
                </main>

                <footer className="border-t border-slate-200 bg-white">
                    <div className="mx-auto flex max-w-7xl flex-col gap-3 px-5 py-6 text-sm text-slate-500 sm:flex-row sm:items-center sm:justify-between sm:px-8">
                        <p>&copy; LeadPulse</p>
                        <p>Find interest. Identify opportunities. Convert leads.</p>
                    </div>
                </footer>
            </div>
        </>
    );
}
