import { FormEvent } from 'react';
import { Link, useForm } from '@inertiajs/react';
import { appLayout } from '../../layouts/AppLayout';

interface Workspace {
    id: number;
    name: string;
    owner_user_id: number;
}

interface User {
    id: number;
    name: string;
    email: string;
}

interface Member {
    user_id: number;
    role: string;
    user: User;
}

interface Props {
    workspace: Workspace;
    members: Member[];
    canManage: boolean;
    status?: string;
}

function Members({ workspace, members, canManage, status }: Props) {
    const form = useForm({ email: '' });

    const addMember = (event: FormEvent) => {
        event.preventDefault();
        form.post(`/workspaces/${workspace.id}/members`, { onSuccess: () => form.reset('email') });
    };

    return (
        <main className="min-h-screen bg-[#f7f8fa] px-4 py-8 text-zinc-900 sm:px-6 lg:px-8">
            <div className="mx-auto max-w-4xl">
                <header className="mb-8">
                    <Link href="/workspaces" className="text-sm font-medium text-zinc-500 hover:text-zinc-900">
                        ← All workspaces
                    </Link>
                    <h1 className="mt-3 text-3xl font-semibold tracking-tight">{workspace.name} members</h1>
                    <p className="mt-1 text-sm text-zinc-500">
                        Owners manage membership. Members can access workspace data and imports.
                    </p>
                </header>

                {status && (
                    <p
                        role="status"
                        className="mb-5 rounded-xl border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-800"
                    >
                        {status}
                    </p>
                )}

                <section className="overflow-hidden rounded-2xl border border-zinc-200 bg-white shadow-sm">
                    <ul className="divide-y divide-zinc-100">
                        {members.map((member) => (
                            <li
                                key={member.user_id}
                                className="flex flex-col gap-3 px-5 py-5 sm:flex-row sm:items-center sm:justify-between"
                            >
                                <div>
                                    <h2 className="font-medium">{member.user.name}</h2>
                                    <p className="mt-1 text-sm text-zinc-500">{member.user.email}</p>
                                </div>
                                <div className="flex items-center gap-3">
                                    <span className="rounded-full bg-zinc-100 px-2.5 py-1 text-xs font-semibold capitalize text-zinc-700">
                                        {member.role}
                                    </span>
                                    {canManage && member.user_id !== workspace.owner_user_id && (
                                        <RemoveMemberForm workspaceID={workspace.id} member={member} />
                                    )}
                                </div>
                            </li>
                        ))}
                    </ul>
                </section>

                {canManage && (
                    <section className="mt-6 rounded-2xl border border-zinc-200 bg-white p-5 shadow-sm sm:p-6">
                        <h2 className="text-lg font-semibold">Add an existing account</h2>
                        <p className="mt-1 text-sm text-zinc-500">
                            Membership takes effect immediately. This does not send an invitation email.
                        </p>
                        <form onSubmit={addMember} className="mt-5 flex flex-col gap-3 sm:flex-row">
                            <div className="flex-1">
                                <label htmlFor="member-email" className="sr-only">
                                    Account email
                                </label>
                                <input
                                    id="member-email"
                                    type="email"
                                    value={form.data.email}
                                    onChange={(event) => form.setData('email', event.target.value)}
                                    required
                                    className="min-h-11 w-full rounded-lg border border-zinc-300 px-3 text-sm outline-none focus:border-zinc-900 focus:ring-2 focus:ring-zinc-900/10"
                                    placeholder="name@example.com"
                                />
                                {form.errors.email && <p className="mt-1 text-sm text-red-600">{form.errors.email}</p>}
                            </div>
                            <button
                                type="submit"
                                disabled={form.processing}
                                className="min-h-11 rounded-lg bg-zinc-900 px-4 text-sm font-semibold text-white transition hover:bg-zinc-800 disabled:opacity-50"
                            >
                                Add member
                            </button>
                        </form>
                    </section>
                )}
            </div>
        </main>
    );
}

export default Object.assign(Members, { layout: appLayout('workspaces') });

function RemoveMemberForm({ workspaceID, member }: { workspaceID: number; member: Member }) {
    const form = useForm({});

    const removeMember = (event: FormEvent) => {
        event.preventDefault();
        form.delete(`/workspaces/${workspaceID}/members/${member.user_id}`, { preserveScroll: true });
    };

    return (
        <form onSubmit={removeMember}>
            <button
                type="submit"
                disabled={form.processing}
                className="rounded-lg border border-zinc-200 px-3 py-2 text-sm font-medium text-red-700 transition hover:border-red-200 hover:bg-red-50 disabled:opacity-50"
            >
                Remove
            </button>
        </form>
    );
}
