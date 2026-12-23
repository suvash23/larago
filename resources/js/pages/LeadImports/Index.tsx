import { Link } from '@inertiajs/react';
import { appLayout } from '../../layouts/AppLayout';

interface LeadImport {
    id: number;
    status: string;
    file_name: string;
    file_size: number;
    processed_rows: number;
    inserted_count: number;
    updated_count: number;
    skipped_count: number;
    failed_count: number;
    created_at: string;
}

interface Props {
    imports: LeadImport[];
}

const formatDate = (value: string) =>
    new Intl.DateTimeFormat('en', { dateStyle: 'medium', timeStyle: 'short' }).format(new Date(value));

const formatBytes = (value: number) => {
    if (value < 1024 * 1024) return `${Math.max(1, Math.round(value / 1024))} KB`;
    return `${(value / (1024 * 1024)).toFixed(1)} MB`;
};

const statusStyles: Record<string, string> = {
    mapping: 'bg-zinc-100 text-zinc-700',
    queued: 'bg-amber-100 text-amber-800',
    processing: 'bg-blue-100 text-blue-800',
    completed: 'bg-emerald-100 text-emerald-800',
    failed: 'bg-red-100 text-red-800',
    cancelled: 'bg-zinc-100 text-zinc-600',
};

function Index({ imports }: Props) {
    return (
        <main className="min-h-screen bg-[#f7f8fa] px-4 py-8 text-zinc-900 sm:px-6 lg:px-8">
            <div className="mx-auto max-w-6xl">
                <header className="mb-8 flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between">
                    <div>
                        <Link href="/app" className="text-sm font-medium text-zinc-500 hover:text-zinc-900">
                            ← App dashboard
                        </Link>
                        <h1 className="mt-3 text-3xl font-semibold tracking-tight">Lead imports</h1>
                        <p className="mt-1 text-sm text-zinc-500">Upload, map, and review large CSV imports.</p>
                    </div>
                    <div className="flex flex-wrap gap-2">
                        <Link
                            href="/workspaces"
                            className="inline-flex min-h-11 items-center justify-center rounded-xl border border-zinc-200 bg-white px-4 text-sm font-semibold text-zinc-700 transition hover:bg-zinc-50"
                        >
                            Workspaces
                        </Link>
                        <Link
                            href="/lead-imports/create"
                            className="inline-flex min-h-11 items-center justify-center rounded-xl bg-zinc-900 px-5 text-sm font-semibold text-white shadow-sm transition hover:bg-zinc-800"
                        >
                            New import
                        </Link>
                    </div>
                </header>

                <section className="overflow-hidden rounded-2xl border border-zinc-200 bg-white shadow-sm">
                    {imports.length === 0 ? (
                        <div className="px-6 py-16 text-center">
                            <h2 className="text-lg font-semibold">No imports yet</h2>
                            <p className="mt-2 text-sm text-zinc-500">
                                Start with a CSV file containing your lead data.
                            </p>
                            <Link
                                href="/lead-imports/create"
                                className="mt-5 inline-flex rounded-lg bg-zinc-900 px-4 py-2.5 text-sm font-semibold text-white hover:bg-zinc-800"
                            >
                                Upload a CSV
                            </Link>
                        </div>
                    ) : (
                        <div className="overflow-x-auto">
                            <table className="w-full min-w-[760px] text-left text-sm">
                                <thead className="border-b border-zinc-200 bg-zinc-50 text-xs font-semibold uppercase tracking-wide text-zinc-500">
                                    <tr>
                                        <th className="px-5 py-3">File</th>
                                        <th className="px-5 py-3">Status</th>
                                        <th className="px-5 py-3">Processed</th>
                                        <th className="px-5 py-3">Inserted / Updated</th>
                                        <th className="px-5 py-3">Skipped / Failed</th>
                                        <th className="px-5 py-3">Created</th>
                                    </tr>
                                </thead>
                                <tbody className="divide-y divide-zinc-100">
                                    {imports.map((item) => (
                                        <tr key={item.id} className="hover:bg-zinc-50/70">
                                            <td className="px-5 py-4">
                                                <Link
                                                    href={`/lead-imports/${item.id}`}
                                                    className="font-semibold text-zinc-900 hover:underline"
                                                >
                                                    {item.file_name}
                                                </Link>
                                                <p className="mt-1 text-xs text-zinc-500">
                                                    {formatBytes(item.file_size)}
                                                </p>
                                            </td>
                                            <td className="px-5 py-4">
                                                <span
                                                    className={`rounded-full px-2.5 py-1 text-xs font-semibold capitalize ${statusStyles[item.status] ?? statusStyles.mapping}`}
                                                >
                                                    {item.status}
                                                </span>
                                            </td>
                                            <td className="px-5 py-4 tabular-nums">
                                                {item.processed_rows.toLocaleString()}
                                            </td>
                                            <td className="px-5 py-4 tabular-nums">
                                                {item.inserted_count.toLocaleString()} /{' '}
                                                {item.updated_count.toLocaleString()}
                                            </td>
                                            <td className="px-5 py-4 tabular-nums">
                                                {item.skipped_count.toLocaleString()} /{' '}
                                                {item.failed_count.toLocaleString()}
                                            </td>
                                            <td className="px-5 py-4 whitespace-nowrap text-zinc-500">
                                                {formatDate(item.created_at)}
                                            </td>
                                        </tr>
                                    ))}
                                </tbody>
                            </table>
                        </div>
                    )}
                </section>
            </div>
        </main>
    );
}

export default Object.assign(Index, { layout: appLayout('imports') });
