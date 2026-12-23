import { Link } from '@inertiajs/react';
import FlashMessage from '../../components/FlashMessage';
import LeadForm, { CustomField, Lead } from '../../components/LeadForm';
import { appLayout } from '../../layouts/AppLayout';

interface Props {
    lead: Lead;
    customFields: CustomField[];
}

function Edit({ lead, customFields }: Props) {
    return (
        <main className="min-h-screen bg-[#f7f8fa] px-4 py-8 text-zinc-900 sm:px-6 lg:px-8">
            <div className="mx-auto max-w-4xl">
                <header className="mb-7">
                    <Link href={`/leads/${lead.id}`} className="text-sm font-medium text-zinc-500 hover:text-zinc-900">
                        ← Lead details
                    </Link>
                    <h1 className="mt-3 text-3xl font-semibold tracking-tight">Edit lead</h1>
                    <p className="mt-2 text-sm text-zinc-500">
                        Update details for {lead.first_name} {lead.last_name}.
                    </p>
                </header>
                <FlashMessage />
                <LeadForm lead={lead} customFields={customFields} />
            </div>
        </main>
    );
}

export default Object.assign(Edit, { layout: appLayout('leads') });
