import { FormEvent, useState } from 'react';
import { Link, useForm } from '@inertiajs/react';
import { appLayout } from '../../layouts/AppLayout';

type FieldName = 'first_name' | 'last_name' | 'email' | 'phone' | 'company' | 'job_title' | 'source';
type MappingFields = Record<`${FieldName}_column`, string>;
type CustomFieldType = 'text' | 'number' | 'date' | 'boolean';

interface CustomField {
    id: number;
    key: string;
    label: string;
    field_type: CustomFieldType;
}

interface LeadImport {
    id: number;
    file_name: string;
    headers: string[];
    preview_rows: string[][];
}

interface Props {
    import: LeadImport;
    suggestedMapping: Partial<Record<FieldName, number>>;
    customFields: CustomField[];
}

const fields: { name: FieldName; label: string; required: boolean }[] = [
    { name: 'first_name', label: 'First name', required: true },
    { name: 'last_name', label: 'Last name', required: true },
    { name: 'email', label: 'Email', required: false },
    { name: 'phone', label: 'Phone', required: false },
    { name: 'company', label: 'Company', required: false },
    { name: 'job_title', label: 'Job title', required: false },
    { name: 'source', label: 'Source', required: false },
];

function Mapping({ import: leadImport, suggestedMapping, customFields }: Props) {
    const initialData = Object.fromEntries(
        fields.map(({ name }) => [`${name}_column`, suggestedMapping[name]?.toString() ?? '']),
    ) as MappingFields;
    const form = useForm({
        ...initialData,
        custom_field_columns: Object.fromEntries(customFields.map(({ id }) => [String(id), ''])),
        duplicate_mode: 'skip',
    });
    const [showAllColumns, setShowAllColumns] = useState(false);

    const submit = (event: FormEvent) => {
        event.preventDefault();
        form.post(`/lead-imports/${leadImport.id}/start`);
    };

    return (
        <main className="min-h-screen bg-[#f7f8fa] px-4 py-8 text-zinc-900 sm:px-6 lg:px-8">
            <div className="mx-auto max-w-6xl">
                <header className="mb-8">
                    <Link href="/lead-imports" className="text-sm font-medium text-zinc-500 hover:text-zinc-900">
                        ← All imports
                    </Link>
                    <h1 className="mt-3 text-3xl font-semibold tracking-tight">Map CSV fields</h1>
                    <p className="mt-2 text-sm text-zinc-500">
                        {leadImport.file_name} — verify the suggested columns before starting the import.
                    </p>
                </header>

                <div className="grid gap-6 lg:grid-cols-[minmax(0,1.3fr)_minmax(300px,0.7fr)]">
                    <section className="overflow-hidden rounded-2xl border border-zinc-200 bg-white shadow-sm">
                        <div className="flex items-center justify-between border-b border-zinc-200 px-5 py-4">
                            <div>
                                <h2 className="text-sm font-semibold">Sample rows</h2>
                                <p className="mt-1 text-xs text-zinc-500">Showing up to 10 data rows.</p>
                            </div>
                            <button
                                type="button"
                                onClick={() => setShowAllColumns((value) => !value)}
                                className="text-xs font-semibold text-zinc-600 hover:text-zinc-900"
                            >
                                {showAllColumns ? 'Show first 8 columns' : 'Show all columns'}
                            </button>
                        </div>
                        <div className="overflow-x-auto">
                            <table className="w-full min-w-max text-left text-xs">
                                <thead className="bg-zinc-50 font-semibold text-zinc-600">
                                    <tr>
                                        {leadImport.headers
                                            .slice(0, showAllColumns ? undefined : 8)
                                            .map((header, index) => (
                                                <th key={index} className="max-w-64 border-b border-zinc-200 px-4 py-3">
                                                    <span className="block truncate">
                                                        {header || `Column ${index + 1}`}
                                                    </span>
                                                    <span className="mt-1 block font-normal text-zinc-400">
                                                        Column {index + 1}
                                                    </span>
                                                </th>
                                            ))}
                                    </tr>
                                </thead>
                                <tbody className="divide-y divide-zinc-100">
                                    {leadImport.preview_rows.map((row, rowIndex) => (
                                        <tr key={rowIndex}>
                                            {leadImport.headers
                                                .slice(0, showAllColumns ? undefined : 8)
                                                .map((_, columnIndex) => (
                                                    <td
                                                        key={columnIndex}
                                                        className="max-w-64 truncate px-4 py-3 text-zinc-600"
                                                    >
                                                        {row[columnIndex] ?? ''}
                                                    </td>
                                                ))}
                                        </tr>
                                    ))}
                                </tbody>
                            </table>
                        </div>
                    </section>

                    <section className="rounded-2xl border border-zinc-200 bg-white p-5 shadow-sm sm:p-6">
                        <h2 className="text-sm font-semibold">Field mapping</h2>
                        <p className="mt-1 text-xs text-zinc-500">
                            First and last name are required. Each source column can be used once.
                        </p>
                        <form onSubmit={submit} className="mt-5 space-y-4">
                            {fields.map((field) => {
                                const key = `${field.name}_column` as keyof MappingFields;
                                return (
                                    <div key={field.name}>
                                        <label
                                            htmlFor={key}
                                            className="mb-1.5 block text-xs font-semibold text-zinc-700"
                                        >
                                            {field.label}{' '}
                                            {field.required ? <span className="text-red-600">*</span> : '(optional)'}
                                        </label>
                                        <select
                                            id={key}
                                            value={form.data[key]}
                                            onChange={(event) => form.setData(key, event.target.value)}
                                            className="min-h-10 w-full rounded-lg border border-zinc-200 bg-white px-3 text-sm outline-none focus:border-zinc-400 focus:ring-3 focus:ring-zinc-100"
                                        >
                                            <option value="">Do not map</option>
                                            {leadImport.headers.map((header, index) => (
                                                <option key={index} value={index}>
                                                    {header || `Column ${index + 1}`} (Column {index + 1})
                                                </option>
                                            ))}
                                        </select>
                                        {form.errors[key] && (
                                            <p className="mt-1 text-xs text-red-600">{form.errors[key]}</p>
                                        )}
                                    </div>
                                );
                            })}

                            {customFields.length > 0 && (
                                <div className="space-y-4 border-t border-zinc-100 pt-4">
                                    <div>
                                        <h3 className="text-xs font-semibold text-zinc-700">Workspace custom fields</h3>
                                        <p className="mt-1 text-xs text-zinc-500">
                                            Values are checked against each field’s type before they are saved.
                                        </p>
                                    </div>
                                    {customFields.map((field) => {
                                        const id = String(field.id);
                                        return (
                                            <div key={field.id}>
                                                <label
                                                    htmlFor={`custom-field-${field.id}`}
                                                    className="mb-1.5 block text-xs font-semibold text-zinc-700"
                                                >
                                                    {field.label}{' '}
                                                    <span className="font-normal text-zinc-400">
                                                        ({field.field_type})
                                                    </span>
                                                </label>
                                                <select
                                                    id={`custom-field-${field.id}`}
                                                    value={form.data.custom_field_columns[id] ?? ''}
                                                    onChange={(event) =>
                                                        form.setData('custom_field_columns', {
                                                            ...form.data.custom_field_columns,
                                                            [id]: event.target.value,
                                                        })
                                                    }
                                                    className="min-h-10 w-full rounded-lg border border-zinc-200 bg-white px-3 text-sm outline-none focus:border-zinc-400 focus:ring-3 focus:ring-zinc-100"
                                                >
                                                    <option value="">Do not map</option>
                                                    {leadImport.headers.map((header, index) => (
                                                        <option key={index} value={index}>
                                                            {header || `Column ${index + 1}`} (Column {index + 1})
                                                        </option>
                                                    ))}
                                                </select>
                                            </div>
                                        );
                                    })}
                                </div>
                            )}
                            {form.errors.custom_field_columns && (
                                <p className="text-xs text-red-600">{form.errors.custom_field_columns}</p>
                            )}

                            <div className="border-t border-zinc-100 pt-4">
                                <label
                                    htmlFor="duplicate-mode"
                                    className="mb-1.5 block text-xs font-semibold text-zinc-700"
                                >
                                    When an email already exists
                                </label>
                                <select
                                    id="duplicate-mode"
                                    value={form.data.duplicate_mode}
                                    onChange={(event) => form.setData('duplicate_mode', event.target.value)}
                                    className="min-h-10 w-full rounded-lg border border-zinc-200 bg-white px-3 text-sm outline-none focus:border-zinc-400 focus:ring-3 focus:ring-zinc-100"
                                >
                                    <option value="skip">Skip existing leads</option>
                                    <option value="update">Update existing leads</option>
                                    <option value="allow">Allow duplicates</option>
                                </select>
                                {form.errors.duplicate_mode && (
                                    <p className="mt-1 text-xs text-red-600">{form.errors.duplicate_mode}</p>
                                )}
                                <p className="mt-2 text-xs leading-5 text-zinc-500">
                                    Matching uses a trimmed, case-insensitive email address within your leads. Rows
                                    without an email are always inserted.
                                </p>
                            </div>

                            <div className="flex flex-col-reverse gap-3 pt-2">
                                <Link
                                    href="/lead-imports"
                                    className="inline-flex min-h-10 items-center justify-center rounded-lg border border-zinc-200 px-4 text-sm font-semibold text-zinc-600 hover:bg-zinc-50"
                                >
                                    Cancel
                                </Link>
                                <button
                                    type="submit"
                                    disabled={form.processing}
                                    className="inline-flex min-h-10 items-center justify-center rounded-lg bg-zinc-900 px-4 text-sm font-semibold text-white hover:bg-zinc-800 disabled:opacity-50"
                                >
                                    {form.processing ? 'Starting…' : 'Start import'}
                                </button>
                            </div>
                        </form>
                    </section>
                </div>
            </div>
        </main>
    );
}

export default Object.assign(Mapping, { layout: appLayout('imports') });
