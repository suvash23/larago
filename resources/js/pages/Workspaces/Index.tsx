import { Link, router, useForm } from '@inertiajs/react';
import { FormEvent } from 'react';
import { appLayout } from '../../layouts/AppLayout';

interface Workspace {
    id: number;
    name: string;
}

interface Membership {
    role: string;
    workspace: Workspace;
}

interface Props {
    workspaces: Membership[];
    activeWorkspaceID: number;
    status?: string;
}

function Index({ workspaces, activeWorkspaceID, status }: Props) {
    const form = useForm({ name: '' });

    const createWorkspace = (event: FormEvent) => {
        event.preventDefault();
        form.post('/workspaces', { onSuccess: () => form.reset('name') });
    };

    return (
        <main className="min-h-screen bg-[#f7f8fa] px-4 py-8 text-zinc-900 sm:px-6 lg:px-8">
            <div className="mx-auto max-w-4xl">
                <header className="mb-8 flex flex-wrap items-end justify-between gap-4">
                    <div>
                        <Link href="/app" className="text-sm font-medium text-zinc-500 hover:text-zinc-900">
                            ← App dashboard
                        </Link>
                        <h1 className="mt-3 text-3xl font-semibold tracking-tight">Workspaces</h1>
                        <p className="mt-1 text-sm text-zinc-500">Choose where you work or create another workspace.</p>
                    </div>
                    <Link href="/lead-imports" className="text-sm font-medium text-zinc-600 hover:text-zinc-900">
                        Lead imports
                    </Link>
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
                    {workspaces.length === 0 ? (
                        <p className="px-6 py-8 text-sm text-zinc-600">
                            You are not a member of a workspace yet. Create one to continue.
                        </p>
                    ) : (
                        <ul className="divide-y divide-zinc-100">
                            {workspaces.map(({ role, workspace }) => {
                                const active = workspace.id === activeWorkspaceID;

                                return (
                                    <li
                                        key={workspace.id}
                                        className="flex flex-col gap-4 px-5 py-5 sm:flex-row sm:items-center sm:justify-between"
                                    >
                                        <div>
                                            <h2 className="font-semibold">{workspace.name}</h2>
                                            <p className="mt-1 text-sm capitalize text-zinc-500">{role}</p>
                                        </div>
                                        <div className="flex flex-wrap items-center gap-3">
                                            <Link
                                                href={`/workspaces/${workspace.id}/members`}
                                                className="text-sm font-medium text-zinc-600 underline-offset-4 hover:text-zinc-900 hover:underline"
                                            >
                                                Members
                                            </Link>
                                            {active ? (
                                                <span className="rounded-lg bg-emerald-50 px-3 py-2 text-sm font-medium text-emerald-800">
                                                    Active
                                                </span>
                                            ) : (
                                                <button
                                                    type="button"
                                                    onClick={() =>
                                                        router.post(
                                                            `/workspaces/${workspace.id}/selection`,
                                                            {},
                                                            { preserveScroll: true },
                                                        )
                                                    }
                                                    className="rounded-lg border border-zinc-300 px-3 py-2 text-sm font-medium text-zinc-700 transition hover:bg-zinc-50"
                                                >
                                                    Switch workspace
                                                </button>
                                            )}
                                        </div>
                                    </li>
                                );
                            })}
                        </ul>
                    )}
                </section>

                <section className="mt-6 rounded-2xl border border-zinc-200 bg-white p-5 shadow-sm sm:p-6">
                    <h2 className="text-lg font-semibold">Create a workspace</h2>
                    <p className="mt-1 text-sm text-zinc-500">
                        New workspaces are private until you add existing LeadPulse accounts as members.
                    </p>
                    <form onSubmit={createWorkspace} className="mt-5 flex flex-col gap-3 sm:flex-row">
                        <div className="flex-1">
                            <label htmlFor="workspace-name" className="sr-only">
                                Workspace name
                            </label>
                            <input
                                id="workspace-name"
                                value={form.data.name}
                                onChange={(event) => form.setData('name', event.target.value)}
                                maxLength={255}
                                required
                                className="min-h-11 w-full rounded-lg border border-zinc-300 px-3 text-sm outline-none focus:border-zinc-900 focus:ring-2 focus:ring-zinc-900/10"
                                placeholder="Workspace name"
                            />
                            {form.errors.name && <p className="mt-1 text-sm text-red-600">{form.errors.name}</p>}
                        </div>
                        <button
                            type="submit"
                            disabled={form.processing}
                            className="min-h-11 rounded-lg bg-zinc-900 px-4 text-sm font-semibold text-white transition hover:bg-zinc-800 disabled:opacity-50"
                        >
                            Create workspace
                        </button>
                    </form>
                </section>
            </div>
        </main>
    );
}

export default Object.assign(Index, { layout: appLayout('workspaces') });
