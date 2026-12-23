import { FormEvent } from 'react';
import { Link, useForm } from '@inertiajs/react';

export type LifecycleStage = 'new' | 'engaged' | 'qualified' | 'sales_ready' | 'converted' | 'disqualified';
export type CustomFieldType = 'text' | 'number' | 'date' | 'boolean';

export interface Lead {
    id: number;
    first_name: string;
    last_name: string;
    email: string | null;
    phone: string | null;
    company: string | null;
    job_title: string | null;
    source: string | null;
    lifecycle_stage: LifecycleStage;
    engagement_score: number;
    campaign_eligible: boolean;
    created_at: string;
    updated_at: string;
}

export interface CustomField {
    key: string;
    label: string;
    field_type: CustomFieldType;
    value: string;
}

interface Props {
    lead?: Lead;
    customFields: CustomField[];
}

const stages: { value: LifecycleStage; label: string }[] = [
    { value: 'new', label: 'New' },
    { value: 'engaged', label: 'Engaged' },
    { value: 'qualified', label: 'Qualified' },
    { value: 'sales_ready', label: 'Sales ready' },
    { value: 'converted', label: 'Converted' },
    { value: 'disqualified', label: 'Disqualified' },
];

const inputClass =
    'min-h-11 w-full rounded-lg border border-zinc-200 bg-white px-3 text-sm text-zinc-900 outline-none focus:border-zinc-400 focus:ring-3 focus:ring-zinc-100';

export default function LeadForm({ lead, customFields }: Props) {
    const form = useForm({
        first_name: lead?.first_name ?? '',
        last_name: lead?.last_name ?? '',
        email: lead?.email ?? '',
        phone: lead?.phone ?? '',
        company: lead?.company ?? '',
        job_title: lead?.job_title ?? '',
        source: lead?.source ?? '',
        lifecycle_stage: lead?.lifecycle_stage ?? ('new' as LifecycleStage),
        campaign_eligible: lead?.campaign_eligible ?? false,
        custom_fields: Object.fromEntries(customFields.map((field) => [field.key, field.value])),
    });

    const submit = (event: FormEvent) => {
        event.preventDefault();
        const options = { preserveScroll: true };
        if (lead) {
            form.put(`/leads/${lead.id}`, options);
        } else {
            form.post('/leads', options);
        }
    };

    const updateCustomField = (key: string, value: string) => {
        form.setData('custom_fields', { ...form.data.custom_fields, [key]: value });
    };

    return (
        <form onSubmit={submit} className="space-y-6">
            <section className="rounded-2xl border border-zinc-200 bg-white p-5 shadow-sm sm:p-6">
                <h2 className="text-sm font-semibold">Contact details</h2>
                <div className="mt-5 grid gap-4 sm:grid-cols-2">
                    <div>
                        <label htmlFor="first_name" className="mb-1.5 block text-xs font-semibold text-zinc-700">
                            First name <span className="text-red-600">*</span>
                        </label>
                        <input
                            id="first_name"
                            value={form.data.first_name}
                            onChange={(event) => form.setData('first_name', event.target.value)}
                            autoComplete="given-name"
                            className={inputClass}
                        />
                        {form.errors.first_name && (
                            <p className="mt-1 text-xs text-red-600">{form.errors.first_name}</p>
                        )}
                    </div>
                    <div>
                        <label htmlFor="last_name" className="mb-1.5 block text-xs font-semibold text-zinc-700">
                            Last name <span className="text-red-600">*</span>
                        </label>
                        <input
                            id="last_name"
                            value={form.data.last_name}
                            onChange={(event) => form.setData('last_name', event.target.value)}
                            autoComplete="family-name"
                            className={inputClass}
                        />
                        {form.errors.last_name && <p className="mt-1 text-xs text-red-600">{form.errors.last_name}</p>}
                    </div>
                    <div>
                        <label htmlFor="email" className="mb-1.5 block text-xs font-semibold text-zinc-700">
                            Email
                        </label>
                        <input
                            id="email"
                            type="email"
                            value={form.data.email}
                            onChange={(event) => form.setData('email', event.target.value)}
                            autoComplete="email"
                            className={inputClass}
                        />
                        {form.errors.email && <p className="mt-1 text-xs text-red-600">{form.errors.email}</p>}
                    </div>
                    <div>
                        <label htmlFor="phone" className="mb-1.5 block text-xs font-semibold text-zinc-700">
                            Phone
                        </label>
                        <input
                            id="phone"
                            type="tel"
                            value={form.data.phone}
                            onChange={(event) => form.setData('phone', event.target.value)}
                            autoComplete="tel"
                            className={inputClass}
                        />
                        {form.errors.phone && <p className="mt-1 text-xs text-red-600">{form.errors.phone}</p>}
                    </div>
                    <div>
                        <label htmlFor="company" className="mb-1.5 block text-xs font-semibold text-zinc-700">
                            Company
                        </label>
                        <input
                            id="company"
                            value={form.data.company}
                            onChange={(event) => form.setData('company', event.target.value)}
                            autoComplete="organization"
                            className={inputClass}
                        />
                        {form.errors.company && <p className="mt-1 text-xs text-red-600">{form.errors.company}</p>}
                    </div>
                    <div>
                        <label htmlFor="job_title" className="mb-1.5 block text-xs font-semibold text-zinc-700">
                            Job title
                        </label>
                        <input
                            id="job_title"
                            value={form.data.job_title}
                            onChange={(event) => form.setData('job_title', event.target.value)}
                            className={inputClass}
                        />
                        {form.errors.job_title && <p className="mt-1 text-xs text-red-600">{form.errors.job_title}</p>}
                    </div>
                </div>
            </section>

            <section className="rounded-2xl border border-zinc-200 bg-white p-5 shadow-sm sm:p-6">
                <h2 className="text-sm font-semibold">Lead details</h2>
                <div className="mt-5 grid gap-4 sm:grid-cols-2">
                    <div>
                        <label htmlFor="source" className="mb-1.5 block text-xs font-semibold text-zinc-700">
                            Source
                        </label>
                        <input
                            id="source"
                            value={form.data.source}
                            onChange={(event) => form.setData('source', event.target.value)}
                            placeholder="e.g. Referral"
                            className={inputClass}
                        />
                        {form.errors.source && <p className="mt-1 text-xs text-red-600">{form.errors.source}</p>}
                    </div>
                    <div>
                        <label htmlFor="lifecycle_stage" className="mb-1.5 block text-xs font-semibold text-zinc-700">
                            Lifecycle stage
                        </label>
                        <select
                            id="lifecycle_stage"
                            value={form.data.lifecycle_stage}
                            onChange={(event) => form.setData('lifecycle_stage', event.target.value as LifecycleStage)}
                            className={inputClass}
                        >
                            {stages.map((stage) => (
                                <option key={stage.value} value={stage.value}>
                                    {stage.label}
                                </option>
                            ))}
                        </select>
                        {form.errors.lifecycle_stage && (
                            <p className="mt-1 text-xs text-red-600">{form.errors.lifecycle_stage}</p>
                        )}
                    </div>
                </div>
                <label className="mt-5 flex cursor-pointer items-start gap-3 rounded-xl border border-zinc-200 p-4">
                    <input
                        type="checkbox"
                        checked={form.data.campaign_eligible}
                        onChange={(event) => form.setData('campaign_eligible', event.target.checked)}
                        className="mt-0.5 size-4 rounded border-zinc-300 accent-zinc-900"
                    />
                    <span>
                        <span className="block text-sm font-medium text-zinc-800">Eligible for campaigns</span>
                        <span className="mt-1 block text-xs leading-5 text-zinc-500">
                            This flag does not replace recorded consent or suppression checks.
                        </span>
                    </span>
                </label>
            </section>

            {customFields.length > 0 && (
                <section className="rounded-2xl border border-zinc-200 bg-white p-5 shadow-sm sm:p-6">
                    <h2 className="text-sm font-semibold">Custom fields</h2>
                    <p className="mt-1 text-xs text-zinc-500">Workspace-defined lead information.</p>
                    {form.errors.custom_fields && (
                        <p className="mt-3 text-xs text-red-600">{form.errors.custom_fields}</p>
                    )}
                    <div className="mt-5 grid gap-4 sm:grid-cols-2">
                        {customFields.map((field) => {
                            const error = form.errors[`custom_fields.${field.key}`];
                            return (
                                <div key={field.key}>
                                    <label
                                        htmlFor={`custom-${field.key}`}
                                        className="mb-1.5 block text-xs font-semibold text-zinc-700"
                                    >
                                        {field.label}
                                    </label>
                                    {field.field_type === 'boolean' ? (
                                        <select
                                            id={`custom-${field.key}`}
                                            value={form.data.custom_fields[field.key] ?? ''}
                                            onChange={(event) => updateCustomField(field.key, event.target.value)}
                                            className={inputClass}
                                        >
                                            <option value="">Not set</option>
                                            <option value="true">Yes</option>
                                            <option value="false">No</option>
                                        </select>
                                    ) : (
                                        <input
                                            id={`custom-${field.key}`}
                                            type={field.field_type}
                                            value={form.data.custom_fields[field.key] ?? ''}
                                            onChange={(event) => updateCustomField(field.key, event.target.value)}
                                            className={inputClass}
                                        />
                                    )}
                                    {error && <p className="mt-1 text-xs text-red-600">{error}</p>}
                                </div>
                            );
                        })}
                    </div>
                </section>
            )}

            <div className="flex flex-col-reverse gap-3 sm:flex-row sm:justify-end">
                <Link
                    href={lead ? `/leads/${lead.id}` : '/leads'}
                    className="inline-flex min-h-11 items-center justify-center rounded-lg border border-zinc-200 bg-white px-5 text-sm font-semibold text-zinc-700 hover:bg-zinc-50"
                >
                    Cancel
                </Link>
                <button
                    type="submit"
                    disabled={form.processing}
                    className="inline-flex min-h-11 items-center justify-center rounded-lg bg-zinc-900 px-5 text-sm font-semibold text-white hover:bg-zinc-800 disabled:cursor-not-allowed disabled:opacity-50"
                >
                    {form.processing ? 'Saving…' : lead ? 'Save changes' : 'Create lead'}
                </button>
            </div>
        </form>
    );
}
