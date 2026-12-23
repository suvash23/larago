import { Link } from '@inertiajs/react';
import FlashMessage from '../../components/FlashMessage';
import LeadForm, { CustomField } from '../../components/LeadForm';
import { appLayout } from '../../layouts/AppLayout';

interface Props {
    customFields: CustomField[];
}

function Create({ customFields }: Props) {
    return (
        <main className="min-h-screen bg-[#f7f8fa] px-4 py-8 text-zinc-900 sm:px-6 lg:px-8">
            <div className="mx-auto max-w-4xl">
                <header className="mb-7">
                    <Link href="/leads" className="text-sm font-medium text-zinc-500 hover:text-zinc-900">
                        ← All leads
                    </Link>
                    <h1 className="mt-3 text-3xl font-semibold tracking-tight">Add a lead</h1>
                    <p className="mt-2 text-sm text-zinc-500">
                        Capture a contact and decide how they fit your pipeline.
                    </p>
                </header>
                <FlashMessage />
                <LeadForm customFields={customFields} />
            </div>
        </main>
    );
}

export default Object.assign(Create, { layout: appLayout('leads') });
