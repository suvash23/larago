import { FormEvent, useEffect, useState } from 'react';
import { Link, router } from '@inertiajs/react';
import FlashMessage from '../../components/FlashMessage';
import { appLayout } from '../../layouts/AppLayout';

interface LeadRow {
    id: number;
    first_name: string;
    last_name: string;
    email: string | null;
    company: string | null;
    source: string | null;
    lifecycle_stage: string;
    engagement_score: number;
    campaign_eligible: boolean;
    created_at: string;
}

interface Props {
    leads: LeadRow[];
    search: string;
    page: number;
    lastPage: number;
    total: number;
}

const stageStyles: Record<string, string> = {
    new: 'bg-zinc-100 text-zinc-700',
    engaged: 'bg-blue-50 text-blue-700',
    qualified: 'bg-violet-50 text-violet-700',
    sales_ready: 'bg-emerald-50 text-emerald-700',
    converted: 'bg-emerald-100 text-emerald-800',
    disqualified: 'bg-red-50 text-red-700',
};

const stageLabel = (stage: string) => stage.replaceAll('_', ' ');
const formatDate = (value: string) => new Intl.DateTimeFormat('en', { dateStyle: 'medium' }).format(new Date(value));

function Index({ leads, search, page, lastPage, total }: Props) {
    const [query, setQuery] = useState(search);
    const [searching, setSearching] = useState(false);

    useEffect(() => {
        setQuery(search);
    }, [search]);

    useEffect(() => {
        if (query === search) return;
        const timer = window.setTimeout(() => {
            router.get(
                '/leads',
                { q: query, page: 1 },
                {
                    preserveState: true,
                    replace: true,
                    onStart: () => setSearching(true),
                    onFinish: () => setSearching(false),
                },
            );
        }, 300);
        return () => window.clearTimeout(timer);
    }, [query, search]);

    const submitSearch = (event: FormEvent) => {
        event.preventDefault();
        router.get('/leads', { q: query, page: 1 }, { preserveState: true, replace: true });
    };

    const pageUrl = (pageNumber: number) => {
        const params = new URLSearchParams();
        if (search) params.set('q', search);
        params.set('page', String(pageNumber));
        return `/leads?${params.toString()}`;
    };

    return (
        <main className="min-h-screen bg-[#f7f8fa] px-4 py-8 text-zinc-900 sm:px-6 lg:px-8">
            <div className="mx-auto max-w-6xl">
                <header className="mb-7 flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between">
                    <div>
                        <Link href="/app" className="text-sm font-medium text-zinc-500 hover:text-zinc-900">
                            ← App
                        </Link>
                        <h1 className="mt-3 text-3xl font-semibold tracking-tight">Leads</h1>
                        <p className="mt-2 text-sm text-zinc-500">
                            Keep contact details, qualification, and campaign eligibility in one place.
                        </p>
                    </div>
                    <div className="flex flex-wrap gap-2">
                        <Link
                            href="/lead-imports"
                            className="inline-flex min-h-11 items-center justify-center rounded-xl border border-zinc-200 bg-white px-4 text-sm font-semibold text-zinc-700 hover:bg-zinc-50"
                        >
                            Lead imports
                        </Link>
                        <Link
                            href="/leads/create"
                            className="inline-flex min-h-11 items-center justify-center rounded-xl bg-zinc-900 px-5 text-sm font-semibold text-white shadow-sm hover:bg-zinc-800"
                        >
                            Add lead
                        </Link>
                    </div>
                </header>

                <FlashMessage />

                <section className="overflow-hidden rounded-2xl border border-zinc-200 bg-white shadow-sm">
                    <div className="flex flex-col gap-4 border-b border-zinc-200 p-4 sm:flex-row sm:items-center sm:justify-between sm:px-5">
                        <div>
                            <h2 className="text-sm font-semibold">Lead directory</h2>
                            <p className="mt-1 text-xs text-zinc-500">{total.toLocaleString()} active leads</p>
                        </div>
                        <form onSubmit={submitSearch} role="search" className="flex w-full gap-2 sm:max-w-md">
                            <label htmlFor="lead-search" className="sr-only">
                                Search leads
                            </label>
                            <input
                                id="lead-search"
                                type="search"
                                value={query}
                                onChange={(event) => setQuery(event.target.value)}
                                placeholder="Search name, email, or company"
                                className="min-h-10 min-w-0 flex-1 rounded-lg border border-zinc-200 px-3 text-sm outline-none focus:border-zinc-400 focus:ring-3 focus:ring-zinc-100"
                            />
                            <button
                                type="submit"
                                className="min-h-10 rounded-lg border border-zinc-200 px-4 text-sm font-semibold text-zinc-700 hover:bg-zinc-50"
                            >
                                Search
                            </button>
                        </form>
                    </div>

                    {searching && (
                        <p role="status" className="px-5 pt-4 text-xs text-zinc-500">
                            Searching leads…
                        </p>
                    )}

                    {leads.length === 0 ? (
                        <div className="px-6 py-16 text-center">
                            <h2 className="text-lg font-semibold">{search ? 'No matching leads' : 'No leads yet'}</h2>
                            <p className="mt-2 text-sm text-zinc-500">
                                {search
                                    ? 'Try another name, email address, or company.'
                                    : 'Add a lead manually or import a CSV to start building your directory.'}
                            </p>
                            {!search && (
                                <div className="mt-5 flex flex-wrap justify-center gap-2">
                                    <Link
                                        href="/leads/create"
                                        className="inline-flex min-h-10 items-center rounded-lg bg-zinc-900 px-4 text-sm font-semibold text-white hover:bg-zinc-800"
                                    >
                                        Add a lead
                                    </Link>
                                    <Link
                                        href="/lead-imports/create"
                                        className="inline-flex min-h-10 items-center rounded-lg border border-zinc-200 px-4 text-sm font-semibold text-zinc-700 hover:bg-zinc-50"
                                    >
                                        Import CSV
                                    </Link>
                                </div>
                            )}
                        </div>
                    ) : (
                        <>
                            <div className="overflow-x-auto">
                                <table className="w-full min-w-[850px] text-left text-sm">
                                    <thead className="border-b border-zinc-200 bg-zinc-50 text-xs font-semibold uppercase tracking-wide text-zinc-500">
                                        <tr>
                                            <th className="px-5 py-3">Lead</th>
                                            <th className="px-5 py-3">Stage</th>
                                            <th className="px-5 py-3">Score</th>
                                            <th className="px-5 py-3">Campaigns</th>
                                            <th className="px-5 py-3">Source</th>
                                            <th className="px-5 py-3">Added</th>
                                        </tr>
                                    </thead>
                                    <tbody className="divide-y divide-zinc-100">
                                        {leads.map((lead) => (
                                            <tr key={lead.id} className="hover:bg-zinc-50/70">
                                                <td className="px-5 py-4">
                                                    <Link
                                                        href={`/leads/${lead.id}`}
                                                        className="font-semibold text-zinc-900 hover:underline"
                                                    >
                                                        {lead.first_name} {lead.last_name}
                                                    </Link>
                                                    <p className="mt-1 text-xs text-zinc-500">
                                                        {lead.email || lead.company || 'No email or company'}
                                                    </p>
                                                </td>
                                                <td className="px-5 py-4">
                                                    <span
                                                        className={`rounded-full px-2.5 py-1 text-xs font-semibold capitalize ${stageStyles[lead.lifecycle_stage] ?? stageStyles.new}`}
                                                    >
                                                        {stageLabel(lead.lifecycle_stage)}
                                                    </span>
                                                </td>
                                                <td className="px-5 py-4 tabular-nums">{lead.engagement_score}</td>
                                                <td className="px-5 py-4">
                                                    {lead.campaign_eligible ? (
                                                        <span className="text-xs font-medium text-emerald-700">
                                                            Eligible
                                                        </span>
                                                    ) : (
                                                        <span className="text-xs font-medium text-zinc-500">
                                                            Not eligible
                                                        </span>
                                                    )}
                                                </td>
                                                <td className="px-5 py-4 text-zinc-600">{lead.source || '—'}</td>
                                                <td className="px-5 py-4 whitespace-nowrap text-zinc-500">
                                                    {formatDate(lead.created_at)}
                                                </td>
                                            </tr>
                                        ))}
                                    </tbody>
                                </table>
                            </div>
                            <footer className="flex flex-col gap-3 border-t border-zinc-200 px-5 py-4 sm:flex-row sm:items-center sm:justify-between">
                                <p className="text-xs text-zinc-500">
                                    Page {page} of {lastPage}
                                </p>
                                <nav aria-label="Lead pages" className="flex gap-2">
                                    <Link
                                        href={pageUrl(Math.max(1, page - 1))}
                                        aria-disabled={page <= 1}
                                        className={`inline-flex min-h-9 items-center rounded-lg border border-zinc-200 px-3 text-xs font-semibold ${page <= 1 ? 'pointer-events-none opacity-40' : 'hover:bg-zinc-50'}`}
                                    >
                                        Previous
                                    </Link>
                                    <Link
                                        href={pageUrl(Math.min(lastPage, page + 1))}
                                        aria-disabled={page >= lastPage}
                                        className={`inline-flex min-h-9 items-center rounded-lg border border-zinc-200 px-3 text-xs font-semibold ${page >= lastPage ? 'pointer-events-none opacity-40' : 'hover:bg-zinc-50'}`}
                                    >
                                        Next
                                    </Link>
                                </nav>
                            </footer>
                        </>
                    )}
                </section>
            </div>
        </main>
    );
}

export default Object.assign(Index, { layout: appLayout('leads') });
