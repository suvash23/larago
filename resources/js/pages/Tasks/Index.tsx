import { FormEvent, useState } from 'react';
import { router, useForm } from '@inertiajs/react';

type Priority = 'low' | 'medium' | 'high';

interface Task {
    id: number;
    title: string;
    priority: Priority;
    due_date: string | null;
    completed: boolean;
    created_at: string;
}

interface User {
    id: number;
    name: string;
    email: string;
}

interface Props {
    tasks: Task[];
    user?: User;
    search?: string;
    page?: number;
    lastPage?: number;
    total?: number;
}

type Filter = 'all' | 'active' | 'completed';

const priorityStyles: Record<Priority, string> = {
    low: 'bg-zinc-100 text-zinc-600',
    medium: 'bg-amber-50 text-amber-700',
    high: 'bg-red-50 text-red-700',
};

export default function Index({
    tasks = [],
    user,
    search = '',
    page = 1,
    lastPage = 1,
    total = 0,
}: Props) {
    const [filter, setFilter] = useState<Filter>('all');
    const [editingId, setEditingId] = useState<number | null>(null);
    const [searchQuery, setSearchQuery] = useState(search);

    const { data, setData, post, processing, reset, errors } = useForm({
        title: '',
        priority: 'medium' as Priority,
        due_date: '',
    });

    const editForm = useForm({
        title: '',
        priority: 'medium' as Priority,
        due_date: '',
    });

    const handleSubmit = (e: FormEvent) => {
        e.preventDefault();
        post('/tasks', {
            preserveScroll: true,
            onSuccess: () => reset('title', 'due_date'),
        });
    };

    const startEdit = (task: Task) => {
        setEditingId(task.id);
        editForm.setData({
            title: task.title,
            priority: task.priority || 'medium',
            due_date: task.due_date ? task.due_date.slice(0, 10) : '',
        });
    };

    const saveEdit = (e: FormEvent, id: number) => {
        e.preventDefault();
        editForm.patch(`/tasks/${id}`, {
            preserveScroll: true,
            onSuccess: () => setEditingId(null),
        });
    };

    const toggleTask = (id: number) => {
        router.patch(`/tasks/${id}/toggle`, {}, { preserveScroll: true });
    };

    const deleteTask = (id: number) => {
        router.delete(`/tasks/${id}`, { preserveScroll: true });
    };

    const filteredTasks = tasks.filter((task) => {
        if (filter === 'active') return !task.completed;
        if (filter === 'completed') return task.completed;
        return true;
    });

    const activeCount = tasks.filter((t) => !t.completed).length;

    return (
        <div className="min-h-screen bg-zinc-50 px-4 py-12 text-zinc-900">
            <div className="mx-auto max-w-2xl">
                <header className="mb-8 flex items-start justify-between">
                    <div>
                        <h1 className="text-2xl font-semibold tracking-tight">Task Manager</h1>
                        <p className="mt-1 text-sm text-zinc-500">
                            Built with Laravel for Go, PostgreSQL &amp; Inertia React
                        </p>
                    </div>
                    {user && (
                        <div className="flex items-center gap-3 text-xs text-zinc-600">
                            <span>{user.name}</span>
                            <button
                                type="button"
                                onClick={() => router.post('/logout')}
                                className="rounded-md border border-zinc-300 px-2.5 py-1 transition hover:bg-zinc-100"
                            >
                                Logout
                            </button>
                        </div>
                    )}
                </header>

                <form onSubmit={handleSubmit} className="mb-6">
                    <div className="flex flex-wrap gap-2">
                        <input
                            type="text"
                            value={data.title}
                            onChange={(e) => setData('title', e.target.value)}
                            placeholder="What needs to be done?"
                            className="min-w-48 flex-1 rounded-lg border border-zinc-300 bg-white px-4 py-2.5 text-sm shadow-xs outline-none transition focus:border-zinc-900"
                        />
                        <select
                            value={data.priority}
                            onChange={(e) => setData('priority', e.target.value as Priority)}
                            className="rounded-lg border border-zinc-300 bg-white px-3 py-2.5 text-sm outline-none focus:border-zinc-900"
                        >
                            <option value="low">Low</option>
                            <option value="medium">Medium</option>
                            <option value="high">High</option>
                        </select>
                        <input
                            type="date"
                            value={data.due_date}
                            onChange={(e) => setData('due_date', e.target.value)}
                            className="rounded-lg border border-zinc-300 bg-white px-3 py-2.5 text-sm outline-none focus:border-zinc-900"
                        />
                        <button
                            type="submit"
                            disabled={processing}
                            className="rounded-lg bg-zinc-900 px-5 py-2.5 text-sm font-medium text-white transition hover:bg-zinc-700 disabled:opacity-50"
                        >
                            Add
                        </button>
                    </div>
                    {errors.title && (
                        <p className="mt-1.5 text-xs text-red-600">{errors.title}</p>
                    )}
                </form>

                <div className="mb-4 flex items-center gap-2">
                    <input
                        type="search"
                        value={searchQuery}
                        onChange={(e) => {
                            const q = e.target.value;
                            setSearchQuery(q);
                            router.get(
                                '/',
                                { q, page: 1 },
                                { preserveState: true, replace: true }
                            );
                        }}
                        placeholder="Search tasks..."
                        className="w-full rounded-lg border border-zinc-200 bg-white px-3.5 py-2 text-sm outline-none focus:border-zinc-900"
                    />
                </div>

                <div className="overflow-hidden rounded-xl border border-zinc-200 bg-white shadow-xs">
                    <div className="flex items-center justify-between border-b border-zinc-200 px-4 py-3 text-xs text-zinc-500">
                        <span>
                            {activeCount} {activeCount === 1 ? 'task' : 'tasks'} left
                        </span>
                        <div className="flex gap-1">
                            {(['all', 'active', 'completed'] as Filter[]).map((f) => (
                                <button
                                    key={f}
                                    type="button"
                                    onClick={() => setFilter(f)}
                                    className={`rounded-md px-2.5 py-1 capitalize transition ${
                                        filter === f
                                            ? 'bg-zinc-900 font-medium text-white'
                                            : 'hover:bg-zinc-100'
                                    }`}
                                >
                                    {f}
                                </button>
                            ))}
                        </div>
                    </div>

                    {filteredTasks.length === 0 ? (
                        <div className="px-4 py-10 text-center text-sm text-zinc-400">
                            No tasks here yet.
                        </div>
                    ) : (
                        <ul className="divide-y divide-zinc-100">
                            {filteredTasks.map((task) => (
                                <li
                                    key={task.id}
                                    className="px-4 py-3 transition hover:bg-zinc-50"
                                >
                                    {editingId === task.id ? (
                                        <form
                                            onSubmit={(e) => saveEdit(e, task.id)}
                                            className="flex flex-wrap items-center gap-2"
                                        >
                                            <input
                                                type="text"
                                                value={editForm.data.title}
                                                onChange={(e) =>
                                                    editForm.setData('title', e.target.value)
                                                }
                                                className="min-w-40 flex-1 rounded border border-zinc-300 px-2.5 py-1.5 text-sm outline-none focus:border-zinc-900"
                                            />
                                            <select
                                                value={editForm.data.priority}
                                                onChange={(e) =>
                                                    editForm.setData(
                                                        'priority',
                                                        e.target.value as Priority
                                                    )
                                                }
                                                className="rounded border border-zinc-300 px-2 py-1.5 text-xs"
                                            >
                                                <option value="low">Low</option>
                                                <option value="medium">Medium</option>
                                                <option value="high">High</option>
                                            </select>
                                            <input
                                                type="date"
                                                value={editForm.data.due_date}
                                                onChange={(e) =>
                                                    editForm.setData('due_date', e.target.value)
                                                }
                                                className="rounded border border-zinc-300 px-2 py-1.5 text-xs"
                                            />
                                            <button
                                                type="submit"
                                                disabled={editForm.processing}
                                                className="rounded bg-zinc-900 px-3 py-1.5 text-xs font-medium text-white hover:bg-zinc-700"
                                            >
                                                Save
                                            </button>
                                            <button
                                                type="button"
                                                onClick={() => setEditingId(null)}
                                                className="rounded px-2 py-1.5 text-xs text-zinc-500 hover:bg-zinc-100"
                                            >
                                                Cancel
                                            </button>
                                        </form>
                                    ) : (
                                        <div className="flex items-center justify-between gap-3">
                                            <label className="flex flex-1 cursor-pointer items-center gap-3">
                                                <input
                                                    type="checkbox"
                                                    checked={task.completed}
                                                    onChange={() => toggleTask(task.id)}
                                                    className="h-4 w-4 rounded border-zinc-300 accent-zinc-900"
                                                />
                                                <span
                                                    className={`text-sm ${
                                                        task.completed
                                                            ? 'text-zinc-400 line-through'
                                                            : 'text-zinc-800'
                                                    }`}
                                                >
                                                    {task.title}
                                                </span>
                                                <span
                                                    className={`rounded-full px-2 py-0.5 text-[11px] font-medium capitalize ${
                                                        priorityStyles[task.priority || 'medium']
                                                    }`}
                                                >
                                                    {task.priority || 'medium'}
                                                </span>
                                                {task.due_date && (
                                                    <span className="text-xs text-zinc-400">
                                                        Due {task.due_date.slice(0, 10)}
                                                    </span>
                                                )}
                                            </label>
                                            <div className="flex items-center gap-1">
                                                <button
                                                    type="button"
                                                    onClick={() => startEdit(task)}
                                                    className="rounded px-2 py-1 text-xs text-zinc-500 transition hover:bg-zinc-100 hover:text-zinc-900"
                                                >
                                                    Edit
                                                </button>
                                                <button
                                                    type="button"
                                                    onClick={() => deleteTask(task.id)}
                                                    className="rounded px-2 py-1 text-xs text-zinc-400 transition hover:bg-red-50 hover:text-red-600"
                                                >
                                                    Delete
                                                </button>
                                            </div>
                                        </div>
                                    )}
                                </li>
                            ))}
                        </ul>
                    )}
                </div>

                {lastPage > 1 && (
                    <div className="mt-4 flex items-center justify-between text-xs text-zinc-500">
                        <span>
                            Page {page} of {lastPage} ({total} total)
                        </span>
                        <div className="flex gap-2">
                            <button
                                type="button"
                                disabled={page <= 1}
                                onClick={() =>
                                    router.get(
                                        '/',
                                        { q: searchQuery, page: page - 1 },
                                        { preserveState: true }
                                    )
                                }
                                className="rounded border border-zinc-300 bg-white px-3 py-1 transition hover:bg-zinc-100 disabled:opacity-40"
                            >
                                Previous
                            </button>
                            <button
                                type="button"
                                disabled={page >= lastPage}
                                onClick={() =>
                                    router.get(
                                        '/',
                                        { q: searchQuery, page: page + 1 },
                                        { preserveState: true }
                                    )
                                }
                                className="rounded border border-zinc-300 bg-white px-3 py-1 transition hover:bg-zinc-100 disabled:opacity-40"
                            >
                                Next
                            </button>
                        </div>
                    </div>
                )}
            </div>
        </div>
    );
}
