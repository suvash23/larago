import { Link, useForm } from '@inertiajs/react';
import FlashMessage from '../../components/FlashMessage';
import { CustomField, Lead } from '../../components/LeadForm';
import { appLayout } from '../../layouts/AppLayout';

interface Props {
    lead: Lead;
    customFields: CustomField[];
    scoreExplanation: string;
}

const stageLabel = (stage: string) => stage.replaceAll('_', ' ');
const formatDate = (value: string) =>
    new Intl.DateTimeFormat('en', { dateStyle: 'medium', timeStyle: 'short' }).format(new Date(value));

function Detail({ label, value }: { label: string; value: string | null }) {
    return (
        <div>
            <dt className="text-xs font-medium text-zinc-500">{label}</dt>
            <dd className="mt-1 break-words text-sm text-zinc-900">{value || '—'}</dd>
        </div>
    );
}

function Show({ lead, customFields, scoreExplanation }: Props) {
    const archiveForm = useForm({});

    const archive = () => {
        if (
            window.confirm(`Archive ${lead.first_name} ${lead.last_name}? They will be hidden from active lead lists.`)
        ) {
            archiveForm.post(`/leads/${lead.id}/archive`);
        }
    };

    return (
        <main className="min-h-screen bg-[#f7f8fa] px-4 py-8 text-zinc-900 sm:px-6 lg:px-8">
            <div className="mx-auto max-w-5xl">
                <header className="mb-7 flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between">
                    <div>
                        <Link href="/leads" className="text-sm font-medium text-zinc-500 hover:text-zinc-900">
                            ← All leads
                        </Link>
                        <h1 className="mt-3 text-3xl font-semibold tracking-tight">
                            {lead.first_name} {lead.last_name}
                        </h1>
                        <p className="mt-2 text-sm text-zinc-500">{lead.email || 'Lead details and engagement'}</p>
                    </div>
                    <div className="flex flex-wrap gap-2">
                        <Link
                            href={`/leads/${lead.id}/edit`}
                            className="inline-flex min-h-10 items-center justify-center rounded-lg bg-zinc-900 px-4 text-sm font-semibold text-white hover:bg-zinc-800"
                        >
                            Edit lead
                        </Link>
                        <button
                            type="button"
                            onClick={archive}
                            disabled={archiveForm.processing}
                            className="inline-flex min-h-10 items-center justify-center rounded-lg border border-zinc-200 bg-white px-4 text-sm font-semibold text-zinc-700 hover:border-red-200 hover:text-red-700 disabled:opacity-50"
                        >
                            {archiveForm.processing ? 'Archiving…' : 'Archive'}
                        </button>
                    </div>
                </header>

                <FlashMessage />

                <div className="grid gap-5 lg:grid-cols-[minmax(0,1.4fr)_minmax(280px,0.6fr)]">
                    <section className="rounded-2xl border border-zinc-200 bg-white p-5 shadow-sm sm:p-6">
                        <h2 className="text-sm font-semibold">Contact information</h2>
                        <dl className="mt-5 grid gap-x-6 gap-y-5 sm:grid-cols-2">
                            <Detail label="Email" value={lead.email} />
                            <Detail label="Phone" value={lead.phone} />
                            <Detail label="Company" value={lead.company} />
                            <Detail label="Job title" value={lead.job_title} />
                            <Detail label="Source" value={lead.source} />
                            <Detail label="Lifecycle stage" value={stageLabel(lead.lifecycle_stage)} />
                        </dl>
                        <div className="mt-6 border-t border-zinc-100 pt-5">
                            <h3 className="text-xs font-semibold uppercase tracking-wide text-zinc-500">
                                Custom fields
                            </h3>
                            {customFields.length === 0 ? (
                                <p className="mt-3 text-sm text-zinc-500">
                                    No custom fields are configured for this workspace.
                                </p>
                            ) : (
                                <dl className="mt-4 grid gap-x-6 gap-y-5 sm:grid-cols-2">
                                    {customFields.map((field) => (
                                        <Detail key={field.key} label={field.label} value={field.value} />
                                    ))}
                                </dl>
                            )}
                        </div>
                    </section>

                    <aside className="space-y-5">
                        <section className="rounded-2xl border border-zinc-200 bg-white p-5 shadow-sm sm:p-6">
                            <p className="text-xs font-semibold uppercase tracking-wide text-zinc-500">
                                Engagement score
                            </p>
                            <p className="mt-3 text-4xl font-semibold tabular-nums tracking-tight">
                                {lead.engagement_score}
                            </p>
                            <p className="mt-3 text-sm leading-6 text-zinc-500">{scoreExplanation}</p>
                        </section>
                        <section className="rounded-2xl border border-zinc-200 bg-white p-5 shadow-sm sm:p-6">
                            <h2 className="text-sm font-semibold">Campaign eligibility</h2>
                            <p
                                className={`mt-3 text-sm font-semibold ${lead.campaign_eligible ? 'text-emerald-700' : 'text-zinc-600'}`}
                            >
                                {lead.campaign_eligible ? 'Eligible' : 'Not eligible'}
                            </p>
                            <p className="mt-2 text-xs leading-5 text-zinc-500">
                                Eligibility is not proof of consent. Consent and suppression status must still be
                                checked before sending.
                            </p>
                        </section>
                        <section className="rounded-2xl border border-zinc-200 bg-white p-5 shadow-sm sm:p-6">
                            <h2 className="text-sm font-semibold">Record history</h2>
                            <dl className="mt-4 space-y-4">
                                <Detail label="Added" value={formatDate(lead.created_at)} />
                                <Detail label="Last updated" value={formatDate(lead.updated_at)} />
                            </dl>
                        </section>
                    </aside>
                </div>
            </div>
        </main>
    );
}

export default Object.assign(Show, { layout: appLayout('leads') });
