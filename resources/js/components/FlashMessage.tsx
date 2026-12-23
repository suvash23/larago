import { usePage } from '@inertiajs/react';

export default function FlashMessage() {
    const { toast } = usePage().flash;

    if (typeof toast !== 'string') return null;

    return (
        <p
            role="status"
            className="mb-5 rounded-xl border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-800"
        >
            {toast}
        </p>
    );
}
