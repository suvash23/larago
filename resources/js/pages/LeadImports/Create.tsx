import { FormEvent } from 'react';
import { Link, useForm } from '@inertiajs/react';
import { appLayout } from '../../layouts/AppLayout';

interface Props {
    maxFileBytes: number;
}

function Create({ maxFileBytes }: Props) {
    const form = useForm<{ file: File | null }>({ file: null });
    const maxFileMegabytes = Math.floor(maxFileBytes / (1024 * 1024));

    const submit = (event: FormEvent) => {
        event.preventDefault();
        form.post('/lead-imports', { forceFormData: true });
    };

    return (
        <main className="min-h-screen bg-[#f7f8fa] px-4 py-8 text-zinc-900 sm:px-6 lg:px-8">
            <div className="mx-auto max-w-3xl">
                <header className="mb-8">
                    <Link href="/lead-imports" className="text-sm font-medium text-zinc-500 hover:text-zinc-900">
                        ← All imports
                    </Link>
                    <h1 className="mt-3 text-3xl font-semibold tracking-tight">Upload a lead CSV</h1>
                    <p className="mt-2 text-sm text-zinc-500">
                        The file is stored privately and read as a stream. You can map columns before any leads are
                        changed.
                    </p>
                </header>

                <section className="rounded-2xl border border-zinc-200 bg-white p-6 shadow-sm sm:p-8">
                    <form onSubmit={submit}>
                        <label htmlFor="lead-csv" className="block text-sm font-semibold">
                            CSV file
                        </label>
                        <p className="mt-1 text-xs text-zinc-500">Maximum file size: {maxFileMegabytes} MiB.</p>
                        <input
                            id="lead-csv"
                            type="file"
                            accept=".csv,text/csv"
                            onChange={(event) => form.setData('file', event.target.files?.[0] ?? null)}
                            className="mt-4 block w-full rounded-xl border border-dashed border-zinc-300 bg-zinc-50 p-4 text-sm file:mr-4 file:rounded-lg file:border-0 file:bg-zinc-900 file:px-4 file:py-2 file:text-xs file:font-semibold file:text-white hover:file:bg-zinc-800"
                        />
                        {form.errors.file && (
                            <p className="mt-2 text-sm font-medium text-red-600">{form.errors.file}</p>
                        )}
                        {form.progress && (
                            <div className="mt-4">
                                <div className="mb-1 flex justify-between text-xs text-zinc-500">
                                    <span>Uploading</span>
                                    <span>{form.progress.percentage}%</span>
                                </div>
                                <div className="h-2 overflow-hidden rounded-full bg-zinc-100">
                                    <div
                                        className="h-full rounded-full bg-blue-600 transition-[width]"
                                        style={{ width: `${form.progress.percentage}%` }}
                                    />
                                </div>
                            </div>
                        )}
                        <div className="mt-6 flex flex-col-reverse gap-3 sm:flex-row sm:justify-end">
                            <Link
                                href="/lead-imports"
                                className="inline-flex min-h-11 items-center justify-center rounded-xl border border-zinc-200 px-5 text-sm font-semibold text-zinc-600 hover:bg-zinc-50"
                            >
                                Cancel
                            </Link>
                            <button
                                type="submit"
                                disabled={form.processing || !form.data.file}
                                className="inline-flex min-h-11 items-center justify-center rounded-xl bg-zinc-900 px-5 text-sm font-semibold text-white hover:bg-zinc-800 disabled:cursor-not-allowed disabled:opacity-50"
                            >
                                {form.processing ? 'Uploading…' : 'Upload and preview'}
                            </button>
                        </div>
                    </form>
                </section>
            </div>
        </main>
    );
}

export default Object.assign(Create, { layout: appLayout('imports') });
