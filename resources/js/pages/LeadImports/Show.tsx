import { useEffect } from 'react';
import { Link, router } from '@inertiajs/react';
import { appLayout } from '../../layouts/AppLayout';

interface LeadImport {
    id: number;
    status: string;
    file_name: string;
    file_size: number;
    byte_offset: number;
    processed_rows: number;
    inserted_count: number;
    updated_count: number;
    skipped_count: number;
    failed_count: number;
    error_message: string | null;
}

interface LeadImportError {
    id: number;
    row_number: number;
    message: string;
}

interface Timings {
    queue_wait_milliseconds: number;
    processing_milliseconds: number;
    total_milliseconds: number;
}

interface Props {
    import: LeadImport;
    timings: Timings;
    errors: LeadImportError[];
}

const formatDuration = (milliseconds: number) => {
    const seconds = Math.floor(milliseconds / 1000);
    if (seconds < 60) return `${seconds}s`;
    const minutes = Math.floor(seconds / 60);
    if (minutes < 60) return `${minutes}m ${seconds % 60}s`;
    return `${Math.floor(minutes / 60)}h ${minutes % 60}m`;
};

const formatBytes = (value: number) => {
    if (value < 1024 * 1024) return `${Math.max(1, Math.round(value / 1024))} KB`;
    return `${(value / (1024 * 1024)).toFixed(1)} MB`;
};

function Show({ import: leadImport, timings, errors }: Props) {
    const isActive = leadImport.status === 'queued' || leadImport.status === 'processing';
    const percent =
        leadImport.status === 'completed'
            ? 100
            : leadImport.file_size > 0
              ? Math.min(99, Math.floor((leadImport.byte_offset / leadImport.file_size) * 100))
              : 0;

    useEffect(() => {
        if (!isActive) return;
        const timer = window.setInterval(() => {
            router.reload({ only: ['import', 'timings', 'errors'], preserveUrl: true });
        }, 3000);
        return () => window.clearInterval(timer);
    }, [isActive]);

    const cancelImport = () => {
        if (window.confirm('Cancel this import? Rows committed so far will remain imported.')) {
            router.post(`/lead-imports/${leadImport.id}/cancel`, {}, { preserveScroll: true });
        }
    };

    return (
        <main className="min-h-screen bg-[#f7f8fa] px-4 py-8 text-zinc-900 sm:px-6 lg:px-8">
            <div className="mx-auto max-w-5xl">
                <header className="mb-8 flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between">
                    <div>
                        <Link href="/lead-imports" className="text-sm font-medium text-zinc-500 hover:text-zinc-900">
                            ← All imports
                        </Link>
                        <h1 className="mt-3 text-3xl font-semibold tracking-tight">Import insights</h1>
                        <p className="mt-2 text-sm text-zinc-500">{leadImport.file_name}</p>
                    </div>
                    {isActive && (
                        <button
                            type="button"
                            onClick={cancelImport}
                            className="min-h-10 rounded-lg border border-zinc-200 bg-white px-4 text-sm font-semibold text-zinc-600 hover:border-red-200 hover:text-red-700"
                        >
                            Cancel import
                        </button>
                    )}
                </header>

                <section className="rounded-2xl border border-zinc-200 bg-white p-5 shadow-sm sm:p-6">
                    <div className="flex flex-wrap items-center justify-between gap-3">
                        <div>
                            <span className="text-xs font-semibold uppercase tracking-wide text-zinc-400">Status</span>
                            <p className="mt-1 text-lg font-semibold capitalize">{leadImport.status}</p>
                        </div>
                        <p className="text-sm text-zinc-500">{formatBytes(leadImport.file_size)} source file</p>
                    </div>
                    {(isActive || leadImport.status === 'completed') && (
                        <div className="mt-5">
                            <div className="mb-2 flex justify-between text-xs text-zinc-500">
                                <span>{leadImport.processed_rows.toLocaleString()} rows processed</span>
                                <span>{percent}% of file read</span>
                            </div>
                            <div className="h-2 overflow-hidden rounded-full bg-zinc-100">
                                <div
                                    className={`h-full rounded-full transition-[width] ${leadImport.status === 'completed' ? 'bg-emerald-500' : 'bg-blue-600'}`}
                                    style={{ width: `${percent}%` }}
                                />
                            </div>
                        </div>
                    )}
                    {leadImport.error_message && (
                        <p className="mt-4 rounded-lg bg-red-50 px-4 py-3 text-sm text-red-800">
                            {leadImport.error_message}
                        </p>
                    )}
                </section>

                <section className="mt-5 grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
                    {[
                        { label: 'Inserted', value: leadImport.inserted_count, color: 'text-emerald-700' },
                        { label: 'Updated', value: leadImport.updated_count, color: 'text-blue-700' },
                        { label: 'Skipped', value: leadImport.skipped_count, color: 'text-amber-700' },
                        { label: 'Failed', value: leadImport.failed_count, color: 'text-red-700' },
                    ].map((item) => (
                        <div key={item.label} className="rounded-2xl border border-zinc-200 bg-white p-5 shadow-sm">
                            <p className="text-xs font-semibold uppercase tracking-wide text-zinc-400">{item.label}</p>
                            <p className={`mt-2 text-3xl font-semibold tabular-nums ${item.color}`}>
                                {item.value.toLocaleString()}
                            </p>
                        </div>
                    ))}
                </section>

                <section className="mt-5 rounded-2xl border border-zinc-200 bg-white p-5 shadow-sm sm:p-6">
                    <h2 className="text-sm font-semibold">Timing</h2>
                    <div className="mt-4 grid gap-4 sm:grid-cols-3">
                        <div>
                            <p className="text-xs text-zinc-500">Queue wait</p>
                            <p className="mt-1 text-lg font-semibold tabular-nums">
                                {formatDuration(timings.queue_wait_milliseconds)}
                            </p>
                        </div>
                        <div>
                            <p className="text-xs text-zinc-500">Processing time</p>
                            <p className="mt-1 text-lg font-semibold tabular-nums">
                                {formatDuration(timings.processing_milliseconds)}
                            </p>
                        </div>
                        <div>
                            <p className="text-xs text-zinc-500">Total elapsed</p>
                            <p className="mt-1 text-lg font-semibold tabular-nums">
                                {formatDuration(timings.total_milliseconds)}
                            </p>
                        </div>
                    </div>
                </section>

                <section className="mt-5 overflow-hidden rounded-2xl border border-zinc-200 bg-white shadow-sm">
                    <div className="flex items-center justify-between border-b border-zinc-200 px-5 py-4">
                        <div>
                            <h2 className="text-sm font-semibold">Row errors</h2>
                            <p className="mt-1 text-xs text-zinc-500">
                                Showing up to 20 errors; the download includes all recorded row errors.
                            </p>
                        </div>
                        {leadImport.failed_count > 0 && (
                            <a
                                href={`/lead-imports/${leadImport.id}/errors.csv`}
                                className="rounded-lg border border-zinc-200 px-3 py-2 text-xs font-semibold text-zinc-700 hover:bg-zinc-50"
                            >
                                Download CSV
                            </a>
                        )}
                    </div>
                    {errors.length === 0 ? (
                        <p className="px-5 py-8 text-sm text-zinc-500">No row errors recorded.</p>
                    ) : (
                        <div className="divide-y divide-zinc-100">
                            {errors.map((error) => (
                                <div key={error.id} className="grid gap-1 px-5 py-3 sm:grid-cols-[120px_1fr]">
                                    <span className="text-xs font-semibold text-zinc-500">Row {error.row_number}</span>
                                    <span className="text-sm text-red-700">{error.message}</span>
                                </div>
                            ))}
                        </div>
                    )}
                </section>
            </div>
        </main>
    );
}

export default Object.assign(Show, { layout: appLayout('imports') });
