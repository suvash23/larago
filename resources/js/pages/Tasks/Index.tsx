import { FormEvent, useEffect, useMemo, useState } from 'react';
import { Link, router, useForm } from '@inertiajs/react';
import { appLayout } from '../../layouts/AppLayout';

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

interface TaskActivity {
    id: number;
    task_title: string;
    action: string;
    created_at: string;
}

interface Props {
    tasks: Task[];
    activities: TaskActivity[];
    user?: User;
    search?: string;
    sort?: 'created' | 'priority' | 'due_date';
    page?: number;
    lastPage?: number;
    total?: number;
}

type Filter = 'all' | 'active' | 'completed';
type DashboardTab = 'activity' | 'tasks';

const priorityStyles: Record<Priority, string> = {
    low: 'border-emerald-200 bg-emerald-50 text-emerald-700',
    medium: 'border-amber-200 bg-amber-50 text-amber-700',
    high: 'border-red-200 bg-red-50 text-red-700',
};

const formatDueDate = (dueDate: string) => {
    const [year, month, day] = dueDate.slice(0, 10).split('-').map(Number);
    if (!year || !month || !day) return dueDate;

    return new Intl.DateTimeFormat('en', {
        month: 'short',
        day: 'numeric',
        year: year !== new Date().getFullYear() ? 'numeric' : undefined,
    }).format(new Date(year, month - 1, day));
};

const formatActivityDate = (createdAt: string) =>
    `${new Intl.DateTimeFormat('en', {
        dateStyle: 'medium',
        timeStyle: 'short',
        timeZone: 'UTC',
    }).format(new Date(createdAt))} UTC`;

const getDueState = (dueDate: string) => {
    const [year, month, day] = dueDate.slice(0, 10).split('-').map(Number);
    if (!year || !month || !day) return null;

    const due = new Date(year, month - 1, day);
    const today = new Date();
    today.setHours(0, 0, 0, 0);

    if (due < today) return 'overdue';
    if (due.getTime() === today.getTime()) return 'today';
    return 'upcoming';
};

function CheckIcon({ className = 'size-4' }: { className?: string }) {
    return (
        <svg viewBox="0 0 20 20" fill="none" className={className} aria-hidden="true">
            <path
                d="m5 10 3 3 7-7"
                stroke="currentColor"
                strokeWidth="1.8"
                strokeLinecap="round"
                strokeLinejoin="round"
            />
        </svg>
    );
}

function SearchIcon({ className = 'size-4' }: { className?: string }) {
    return (
        <svg viewBox="0 0 20 20" fill="none" className={className} aria-hidden="true">
            <circle cx="8.5" cy="8.5" r="5.5" stroke="currentColor" strokeWidth="1.5" />
            <path d="m12.5 12.5 4 4" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" />
        </svg>
    );
}

function PlusIcon({ className = 'size-4' }: { className?: string }) {
    return (
        <svg viewBox="0 0 20 20" fill="none" className={className} aria-hidden="true">
            <path d="M10 4v12M4 10h12" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" />
        </svg>
    );
}

function CalendarIcon({ className = 'size-4' }: { className?: string }) {
    return (
        <svg viewBox="0 0 20 20" fill="none" className={className} aria-hidden="true">
            <rect x="2.5" y="4" width="15" height="13" rx="2" stroke="currentColor" strokeWidth="1.5" />
            <path d="M6 2v4M14 2v4M2.5 8h15" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" />
        </svg>
    );
}

function Index({ tasks, activities, user, search = '', sort = 'created', page = 1, lastPage = 1, total = 0 }: Props) {
    const [filter, setFilter] = useState<Filter>('all');
    const [activeTab, setActiveTab] = useState<DashboardTab>('activity');
    const [editingId, setEditingId] = useState<number | null>(null);
    const [searchQuery, setSearchQuery] = useState(search);
    const [sortQuery, setSortQuery] = useState(sort);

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

    useEffect(() => {
        if (searchQuery === search && sortQuery === sort) return;

        const timeout = window.setTimeout(() => {
            router.get('/app', { q: searchQuery, sort: sortQuery, page: 1 }, { preserveState: true, replace: true });
        }, 300);

        return () => window.clearTimeout(timeout);
    }, [searchQuery, search, sortQuery, sort]);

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
        if (window.confirm('Delete this task?')) {
            router.delete(`/tasks/${id}`, { preserveScroll: true });
        }
    };

    const filteredTasks = tasks.filter((task) => {
        if (filter === 'active') return !task.completed;
        if (filter === 'completed') return task.completed;
        return true;
    });

    const activeCount = tasks.filter((task) => !task.completed).length;
    const completedCount = tasks.filter((task) => task.completed).length;
    const completionPercent = tasks.length ? Math.round((completedCount / tasks.length) * 100) : 0;
    const filterCounts = useMemo(
        () => ({
            all: tasks.length,
            active: activeCount,
            completed: completedCount,
        }),
        [tasks, activeCount, completedCount],
    );
    const initials =
        user?.name
            .split(' ')
            .map((part) => part[0])
            .join('')
            .slice(0, 2)
            .toUpperCase() || 'U';

    return (
        <div className="min-h-screen bg-[#f7f8fa] text-zinc-900">
            <main className="min-h-screen min-w-0 px-4 py-6 sm:px-6 lg:px-10 lg:py-9">
                <header className="mb-8 flex flex-wrap items-center justify-between gap-4">
                    <div>
                        <p className="text-xs font-semibold uppercase tracking-[0.16em] text-indigo-600">
                            Workspace overview
                        </p>
                        <h1 className="mt-1 text-2xl font-semibold tracking-tight sm:text-3xl">Dashboard</h1>
                    </div>
                    {user && (
                        <div className="flex items-center gap-3">
                            <div className="hidden text-right sm:block">
                                <p className="text-sm font-medium">{user.name}</p>
                                <p className="text-xs text-zinc-500">{user.email}</p>
                            </div>
                            <div
                                className="grid size-9 place-items-center rounded-full bg-white text-xs font-semibold text-zinc-700 ring-1 ring-zinc-200"
                                aria-label={user.name}
                            >
                                {initials}
                            </div>
                            <button
                                type="button"
                                onClick={() => router.post('/logout')}
                                className="rounded-lg border border-zinc-200 bg-white px-3 py-2 text-xs font-medium text-zinc-600 transition hover:border-zinc-300 hover:bg-zinc-50 hover:text-zinc-900"
                            >
                                Logout
                            </button>
                        </div>
                    )}
                </header>

                <div role="group" aria-label="Dashboard sections" className="mb-6 flex gap-1 border-b border-zinc-200">
                    {(
                        [
                            ['activity', 'Activity'],
                            ['tasks', 'My tasks'],
                        ] as const
                    ).map(([tab, label]) => (
                        <button
                            key={tab}
                            type="button"
                            aria-pressed={activeTab === tab}
                            onClick={() => setActiveTab(tab)}
                            className={`-mb-px border-b-2 px-4 py-3 text-sm font-medium transition ${
                                activeTab === tab
                                    ? 'border-indigo-600 text-indigo-700'
                                    : 'border-transparent text-zinc-500 hover:text-zinc-800'
                            }`}
                        >
                            {label}
                        </button>
                    ))}
                </div>

                <section
                    className={`rounded-2xl border border-zinc-200 bg-white px-6 py-12 text-center shadow-sm sm:px-10 ${
                        activeTab === 'activity' ? '' : 'hidden'
                    }`}
                >
                    <div className="mx-auto grid size-12 place-items-center rounded-2xl bg-indigo-50 text-indigo-600">
                        <span aria-hidden="true" className="text-xl font-semibold">
                            A
                        </span>
                    </div>
                    <p className="mt-5 text-xs font-semibold uppercase tracking-[0.16em] text-indigo-600">
                        Activity feed
                    </p>
                    <h2 className="mt-2 text-lg font-semibold tracking-tight">
                        Your workspace activity will appear here
                    </h2>
                    <p className="mx-auto mt-2 max-w-lg text-sm leading-6 text-zinc-500">
                        Lead and campaign activity will show up once those event feeds are implemented. This space is
                        ready for real workspace data—no sample activity or placeholder metrics.
                    </p>
                    <div className="mt-6 flex flex-wrap justify-center gap-2">
                        <Link
                            href="/leads"
                            className="inline-flex min-h-10 items-center rounded-lg bg-indigo-600 px-4 text-sm font-semibold text-white transition hover:bg-indigo-700"
                        >
                            View leads
                        </Link>
                        <Link
                            href="/lead-imports"
                            className="inline-flex min-h-10 items-center rounded-lg border border-zinc-200 px-4 text-sm font-semibold text-zinc-700 transition hover:bg-zinc-50"
                        >
                            View imports
                        </Link>
                    </div>
                </section>

                <div
                    className={`mb-6 flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between ${
                        activeTab === 'tasks' ? '' : 'hidden'
                    }`}
                >
                    <div>
                        <p className="text-xs font-semibold uppercase tracking-[0.18em] text-zinc-400">Workspace</p>
                        <h1 className="mt-1 text-2xl font-semibold tracking-tight sm:text-3xl">My tasks</h1>
                    </div>
                    <div className="grid grid-cols-3 gap-2 sm:flex">
                        <div className="min-w-24 rounded-xl border border-zinc-200 bg-white px-3 py-2.5">
                            <p className="text-[11px] font-medium text-zinc-500">All</p>
                            <p className="mt-0.5 text-lg font-semibold">{total}</p>
                        </div>
                        <div className="min-w-24 rounded-xl border border-zinc-200 bg-white px-3 py-2.5">
                            <p className="text-[11px] font-medium text-zinc-500">Active</p>
                            <p className="mt-0.5 text-lg font-semibold">{activeCount}</p>
                        </div>
                        <div className="min-w-24 rounded-xl border border-zinc-200 bg-white px-3 py-2.5">
                            <p className="text-[11px] font-medium text-zinc-500">Done</p>
                            <p className="mt-0.5 text-lg font-semibold">{completedCount}</p>
                        </div>
                    </div>
                </div>

                <section
                    className={`mb-6 rounded-2xl border border-zinc-200 bg-white p-4 shadow-sm sm:p-5 ${
                        activeTab === 'tasks' ? '' : 'hidden'
                    }`}
                >
                    <form onSubmit={handleSubmit}>
                        <label htmlFor="task-title" className="mb-2 block text-sm font-medium">
                            Add a new task
                        </label>
                        <div className="grid gap-2 lg:grid-cols-[minmax(0,1fr)_140px_155px_auto]">
                            <input
                                id="task-title"
                                type="text"
                                value={data.title}
                                onChange={(e) => setData('title', e.target.value)}
                                placeholder="What needs to be done?"
                                className="min-h-11 w-full rounded-xl border border-zinc-200 px-3.5 text-sm outline-none transition placeholder:text-zinc-400 focus:border-zinc-400 focus:ring-3 focus:ring-zinc-100"
                            />
                            <select
                                value={data.priority}
                                onChange={(e) => setData('priority', e.target.value as Priority)}
                                aria-label="Task priority"
                                className="min-h-11 rounded-xl border border-zinc-200 bg-white px-3 text-sm outline-none transition focus:border-zinc-400 focus:ring-3 focus:ring-zinc-100"
                            >
                                <option value="low">Low priority</option>
                                <option value="medium">Medium priority</option>
                                <option value="high">High priority</option>
                            </select>
                            <div className="relative">
                                <CalendarIcon className="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 text-zinc-400" />
                                <input
                                    type="date"
                                    value={data.due_date}
                                    onChange={(e) => setData('due_date', e.target.value)}
                                    aria-label="Due date"
                                    className="min-h-11 w-full rounded-xl border border-zinc-200 pl-9 pr-3 text-sm outline-none transition focus:border-zinc-400 focus:ring-3 focus:ring-zinc-100"
                                />
                            </div>
                            <button
                                type="submit"
                                disabled={processing}
                                className="flex min-h-11 items-center justify-center gap-2 rounded-xl bg-zinc-900 px-5 text-sm font-semibold text-white shadow-sm transition hover:bg-zinc-800 disabled:cursor-not-allowed disabled:opacity-50"
                            >
                                <PlusIcon className="size-4" />
                                Add task
                            </button>
                        </div>
                        {errors.title && <p className="mt-2 text-xs font-medium text-red-600">{errors.title}</p>}
                    </form>
                </section>

                <section
                    className={`overflow-hidden rounded-2xl border border-zinc-200 bg-white shadow-sm ${
                        activeTab === 'tasks' ? '' : 'hidden'
                    }`}
                >
                    <div className="border-b border-zinc-200 px-4 py-3 sm:px-5">
                        <div className="flex flex-col gap-3 md:flex-row md:items-center md:justify-between">
                            <div className="relative md:w-72">
                                <SearchIcon className="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 text-zinc-400" />
                                <input
                                    type="search"
                                    value={searchQuery}
                                    onChange={(e) => setSearchQuery(e.target.value)}
                                    placeholder="Search tasks..."
                                    className="h-10 w-full rounded-lg border border-zinc-200 bg-zinc-50 pl-9 pr-3 text-sm outline-none transition placeholder:text-zinc-400 focus:border-zinc-400 focus:bg-white focus:ring-3 focus:ring-zinc-100"
                                />
                            </div>
                            <select
                                value={sortQuery}
                                onChange={(e) => setSortQuery(e.target.value as 'created' | 'priority' | 'due_date')}
                                aria-label="Sort tasks"
                                className="h-10 rounded-lg border border-zinc-200 bg-white px-3 text-xs font-medium text-zinc-600 outline-none transition focus:border-zinc-400"
                            >
                                <option value="created">Newest first</option>
                                <option value="priority">Priority</option>
                                <option value="due_date">Due date</option>
                            </select>
                            <div className="flex items-center gap-1 rounded-lg bg-zinc-100 p-1">
                                {(['all', 'active', 'completed'] as Filter[]).map((filterOption) => (
                                    <button
                                        key={filterOption}
                                        type="button"
                                        onClick={() => setFilter(filterOption)}
                                        className={`flex h-8 items-center gap-1.5 rounded-md px-3 text-xs font-medium capitalize transition ${
                                            filter === filterOption
                                                ? 'bg-white text-zinc-900 shadow-sm'
                                                : 'text-zinc-500 hover:text-zinc-800'
                                        }`}
                                    >
                                        {filterOption}
                                        <span
                                            className={`text-[10px] ${
                                                filter === filterOption ? 'text-zinc-400' : 'text-zinc-400'
                                            }`}
                                        >
                                            {filterCounts[filterOption]}
                                        </span>
                                    </button>
                                ))}
                            </div>
                        </div>
                        {tasks.length > 0 && (
                            <div className="mt-3">
                                <div className="mb-1.5 flex items-center justify-between text-[11px] text-zinc-500">
                                    <span>Page progress</span>
                                    <span>{completionPercent}% complete</span>
                                </div>
                                <div className="h-1.5 overflow-hidden rounded-full bg-zinc-100">
                                    <div
                                        className="h-full rounded-full bg-emerald-500 transition-[width]"
                                        style={{ width: `${completionPercent}%` }}
                                    />
                                </div>
                            </div>
                        )}
                    </div>

                    {filteredTasks.length === 0 ? (
                        <div className="grid min-h-64 place-items-center px-6 py-12 text-center">
                            <div>
                                <div className="mx-auto grid size-12 place-items-center rounded-full bg-zinc-100 text-zinc-400">
                                    <CheckIcon className="size-5" />
                                </div>
                                <h2 className="mt-4 text-sm font-semibold">
                                    {searchQuery
                                        ? 'No matching tasks'
                                        : filter === 'completed'
                                          ? 'Nothing completed yet'
                                          : 'You’re all caught up'}
                                </h2>
                                <p className="mt-1 text-xs text-zinc-500">
                                    {searchQuery ? 'Try a different search term.' : 'Add a task above to get started.'}
                                </p>
                            </div>
                        </div>
                    ) : (
                        <ul className="divide-y divide-zinc-100">
                            {filteredTasks.map((task) => {
                                const dueState = task.due_date ? getDueState(task.due_date) : null;

                                return (
                                    <li
                                        key={task.id}
                                        className={`group px-4 transition sm:px-5 ${
                                            task.completed ? 'bg-zinc-50/60' : 'hover:bg-zinc-50/70'
                                        }`}
                                    >
                                        {editingId === task.id ? (
                                            <form
                                                onSubmit={(e) => saveEdit(e, task.id)}
                                                className="grid gap-2 py-4 lg:grid-cols-[minmax(0,1fr)_145px_155px_auto]"
                                            >
                                                <div>
                                                    <input
                                                        type="text"
                                                        value={editForm.data.title}
                                                        onChange={(e) => editForm.setData('title', e.target.value)}
                                                        aria-label="Task title"
                                                        className="min-h-10 w-full rounded-lg border border-zinc-300 px-3 text-sm outline-none focus:border-zinc-400 focus:ring-3 focus:ring-zinc-100"
                                                    />
                                                    {editForm.errors.title && (
                                                        <p className="mt-1 text-xs text-red-600">
                                                            {editForm.errors.title}
                                                        </p>
                                                    )}
                                                </div>
                                                <select
                                                    value={editForm.data.priority}
                                                    onChange={(e) =>
                                                        editForm.setData('priority', e.target.value as Priority)
                                                    }
                                                    className="min-h-10 rounded-lg border border-zinc-300 px-3 text-sm outline-none"
                                                >
                                                    <option value="low">Low priority</option>
                                                    <option value="medium">Medium priority</option>
                                                    <option value="high">High priority</option>
                                                </select>
                                                <input
                                                    type="date"
                                                    value={editForm.data.due_date}
                                                    onChange={(e) => editForm.setData('due_date', e.target.value)}
                                                    className="min-h-10 rounded-lg border border-zinc-300 px-3 text-sm outline-none"
                                                />
                                                <div className="flex items-center gap-1">
                                                    <button
                                                        type="submit"
                                                        disabled={editForm.processing}
                                                        className="min-h-10 rounded-lg bg-zinc-900 px-4 text-xs font-semibold text-white hover:bg-zinc-800 disabled:opacity-50"
                                                    >
                                                        Save
                                                    </button>
                                                    <button
                                                        type="button"
                                                        onClick={() => setEditingId(null)}
                                                        className="min-h-10 rounded-lg px-3 text-xs font-medium text-zinc-500 hover:bg-zinc-100"
                                                    >
                                                        Cancel
                                                    </button>
                                                </div>
                                            </form>
                                        ) : (
                                            <div className="flex items-start gap-3 py-4 sm:items-center">
                                                <button
                                                    type="button"
                                                    onClick={() => toggleTask(task.id)}
                                                    className={`mt-0.5 grid size-5 shrink-0 place-items-center rounded-md border transition sm:mt-0 ${
                                                        task.completed
                                                            ? 'border-zinc-900 bg-zinc-900 text-white'
                                                            : 'border-zinc-300 bg-white text-transparent hover:border-zinc-500'
                                                    }`}
                                                    aria-label={
                                                        task.completed
                                                            ? `Mark "${task.title}" active`
                                                            : `Mark "${task.title}" complete`
                                                    }
                                                >
                                                    <CheckIcon className="size-3.5" />
                                                </button>

                                                <div className="min-w-0 flex-1">
                                                    <p
                                                        className={`text-sm font-medium break-words ${
                                                            task.completed
                                                                ? 'text-zinc-400 line-through'
                                                                : 'text-zinc-800'
                                                        }`}
                                                    >
                                                        {task.title}
                                                    </p>
                                                    <div className="mt-1.5 flex flex-wrap items-center gap-2">
                                                        <span
                                                            className={`rounded-full border px-2 py-0.5 text-[10px] font-semibold uppercase tracking-wide ${
                                                                priorityStyles[task.priority || 'medium']
                                                            }`}
                                                        >
                                                            {task.priority || 'medium'}
                                                        </span>
                                                        {task.due_date && (
                                                            <span
                                                                className={`flex items-center gap-1 text-xs ${
                                                                    dueState === 'overdue' && !task.completed
                                                                        ? 'font-medium text-red-600'
                                                                        : dueState === 'today'
                                                                          ? 'font-medium text-amber-700'
                                                                          : 'text-zinc-500'
                                                                }`}
                                                            >
                                                                <CalendarIcon className="size-3.5" />
                                                                {dueState === 'overdue' && !task.completed
                                                                    ? 'Overdue'
                                                                    : dueState === 'today'
                                                                      ? 'Due today'
                                                                      : formatDueDate(task.due_date)}
                                                            </span>
                                                        )}
                                                    </div>
                                                </div>

                                                <div className="flex shrink-0 items-center gap-1 opacity-100 sm:opacity-0 sm:transition-opacity sm:group-hover:opacity-100 sm:group-focus-within:opacity-100">
                                                    <button
                                                        type="button"
                                                        onClick={() => startEdit(task)}
                                                        className="rounded-lg px-2.5 py-1.5 text-xs font-medium text-zinc-500 transition hover:bg-zinc-100 hover:text-zinc-900"
                                                    >
                                                        Edit
                                                    </button>
                                                    <button
                                                        type="button"
                                                        onClick={() => deleteTask(task.id)}
                                                        className="rounded-lg px-2.5 py-1.5 text-xs font-medium text-zinc-400 transition hover:bg-red-50 hover:text-red-600"
                                                    >
                                                        Delete
                                                    </button>
                                                </div>
                                            </div>
                                        )}
                                    </li>
                                );
                            })}
                        </ul>
                    )}

                    {lastPage > 1 && (
                        <div className="flex items-center justify-between border-t border-zinc-200 px-4 py-3 text-xs text-zinc-500 sm:px-5">
                            <span>
                                Page {page} of {lastPage} · {total} total
                            </span>
                            <div className="flex gap-2">
                                <button
                                    type="button"
                                    disabled={page <= 1}
                                    onClick={() =>
                                        router.get(
                                            '/app',
                                            { q: searchQuery, sort: sortQuery, page: page - 1 },
                                            { preserveState: true },
                                        )
                                    }
                                    className="rounded-lg border border-zinc-200 bg-white px-3 py-2 font-medium transition hover:bg-zinc-50 disabled:cursor-not-allowed disabled:opacity-40"
                                >
                                    Previous
                                </button>
                                <button
                                    type="button"
                                    disabled={page >= lastPage}
                                    onClick={() =>
                                        router.get(
                                            '/app',
                                            { q: searchQuery, sort: sortQuery, page: page + 1 },
                                            { preserveState: true },
                                        )
                                    }
                                    className="rounded-lg border border-zinc-200 bg-white px-3 py-2 font-medium transition hover:bg-zinc-50 disabled:cursor-not-allowed disabled:opacity-40"
                                >
                                    Next
                                </button>
                            </div>
                        </div>
                    )}
                </section>

                <section
                    className={`mt-6 overflow-hidden rounded-2xl border border-zinc-200 bg-white shadow-sm ${
                        activeTab === 'tasks' ? '' : 'hidden'
                    }`}
                >
                    <div className="border-b border-zinc-200 px-4 py-3 sm:px-5">
                        <h2 className="text-sm font-semibold">Recent task activity</h2>
                        <p className="mt-0.5 text-xs text-zinc-500">The latest changes to your tasks</p>
                    </div>
                    {activities.length === 0 ? (
                        <p className="px-4 py-8 text-center text-sm text-zinc-500 sm:px-5">
                            Your task activity will appear here.
                        </p>
                    ) : (
                        <ol className="divide-y divide-zinc-100">
                            {activities.map((activity) => (
                                <li key={activity.id} className="flex items-start gap-3 px-4 py-3 sm:px-5">
                                    <span
                                        aria-hidden="true"
                                        className="mt-1.5 size-2 shrink-0 rounded-full bg-zinc-300"
                                    />
                                    <div className="min-w-0 flex-1 sm:flex sm:items-center sm:justify-between sm:gap-4">
                                        <p className="text-sm text-zinc-700">
                                            <span className="font-medium capitalize">{activity.action}</span>
                                            <span className="break-words"> “{activity.task_title}”</span>
                                        </p>
                                        <time
                                            dateTime={activity.created_at}
                                            className="mt-1 block shrink-0 text-xs text-zinc-400 sm:mt-0"
                                        >
                                            {formatActivityDate(activity.created_at)}
                                        </time>
                                    </div>
                                </li>
                            ))}
                        </ol>
                    )}
                </section>
            </main>
        </div>
    );
}

export default Object.assign(Index, { layout: appLayout('dashboard') });
