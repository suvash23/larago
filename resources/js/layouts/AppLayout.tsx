import { Link } from '@inertiajs/react';
import type { ReactNode } from 'react';

type AppSection = 'dashboard' | 'leads' | 'imports' | 'workspaces';
type NavigationIconName = 'dashboard' | 'leads' | 'imports' | 'workspaces';

interface Props {
    activeSection: AppSection;
    children: ReactNode;
}

const navigationItems: { section: AppSection; href: string; label: string; icon: NavigationIconName }[] = [
    { section: 'dashboard', href: '/app', label: 'Dashboard', icon: 'dashboard' },
    { section: 'leads', href: '/leads', label: 'Leads', icon: 'leads' },
    { section: 'imports', href: '/lead-imports', label: 'Lead imports', icon: 'imports' },
    { section: 'workspaces', href: '/workspaces', label: 'Workspaces', icon: 'workspaces' },
];

function NavigationIcon({ name }: { name: NavigationIconName }) {
    return (
        <svg viewBox="0 0 20 20" fill="none" className="size-5 shrink-0" aria-hidden="true">
            {name === 'dashboard' && (
                <>
                    <rect x="2.5" y="2.5" width="6" height="6" rx="1.2" stroke="currentColor" strokeWidth="1.5" />
                    <rect x="11.5" y="2.5" width="6" height="6" rx="1.2" stroke="currentColor" strokeWidth="1.5" />
                    <rect x="2.5" y="11.5" width="6" height="6" rx="1.2" stroke="currentColor" strokeWidth="1.5" />
                    <rect x="11.5" y="11.5" width="6" height="6" rx="1.2" stroke="currentColor" strokeWidth="1.5" />
                </>
            )}
            {name === 'leads' && (
                <>
                    <circle cx="7" cy="6.5" r="3" stroke="currentColor" strokeWidth="1.5" />
                    <path
                        d="M1.8 17.2c.4-3 2.4-4.7 5.2-4.7s4.8 1.7 5.2 4.7M13 4.2a3 3 0 0 1 0 5.8m1.1 2.7c2.1.7 3.2 2.2 3.5 4.5"
                        stroke="currentColor"
                        strokeWidth="1.5"
                        strokeLinecap="round"
                    />
                </>
            )}
            {name === 'imports' && (
                <path
                    d="M10 12.5V2.8m0 0L6.5 6.3M10 2.8l3.5 3.5M3 11.5v4.2c0 .7.6 1.3 1.3 1.3h11.4c.7 0 1.3-.6 1.3-1.3v-4.2"
                    stroke="currentColor"
                    strokeWidth="1.5"
                    strokeLinecap="round"
                    strokeLinejoin="round"
                />
            )}
            {name === 'workspaces' && (
                <>
                    <rect x="2.5" y="3" width="15" height="14" rx="1.5" stroke="currentColor" strokeWidth="1.5" />
                    <path
                        d="M6 17v-4h3v4m2-10h2m-2 3h2m-7-3h1m-1 3h1"
                        stroke="currentColor"
                        strokeWidth="1.5"
                        strokeLinecap="round"
                    />
                </>
            )}
        </svg>
    );
}

export default function AppLayout({ activeSection, children }: Props) {
    return (
        <div className="grid min-h-screen grid-cols-[4.25rem_minmax(0,1fr)] bg-[#f7f8fa] text-zinc-900 sm:grid-cols-[12.5rem_minmax(0,1fr)] lg:grid-cols-[250px_minmax(0,1fr)]">
            <aside className="sticky top-0 h-screen overflow-y-auto border-r border-zinc-200 bg-white px-2 py-4 sm:px-4 lg:px-5 lg:py-6">
                <Link
                    href="/app"
                    aria-label="LeadPulse workspace"
                    className="flex items-center justify-center gap-3 sm:justify-start"
                >
                    <div className="grid size-10 place-items-center rounded-xl bg-indigo-600 text-lg font-bold text-white shadow-sm">
                        L
                    </div>
                    <div className="hidden sm:block">
                        <p className="text-sm font-semibold tracking-tight">LeadPulse</p>
                        <p className="text-xs text-zinc-500">Workspace</p>
                    </div>
                </Link>
                <nav aria-label="Main navigation" className="mt-5 flex flex-col gap-2 sm:mt-10">
                    {navigationItems.map(({ section, href, label, icon }) => {
                        const isCurrent = activeSection === section;

                        return (
                            <Link
                                key={section}
                                href={href}
                                aria-label={label}
                                aria-current={isCurrent ? 'page' : undefined}
                                title={label}
                                className={`flex min-h-11 items-center justify-center gap-3 rounded-xl px-2 text-sm transition focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-indigo-600 sm:justify-start sm:px-3.5 ${
                                    isCurrent
                                        ? 'bg-indigo-50 font-semibold text-indigo-700'
                                        : 'font-medium text-zinc-600 hover:bg-zinc-50 hover:text-zinc-900'
                                }`}
                            >
                                <NavigationIcon name={icon} />
                                <span className="hidden sm:inline">{label}</span>
                            </Link>
                        );
                    })}
                </nav>
                <div className="mt-6 hidden border-t border-zinc-100 pt-5 md:block">
                    <p className="text-xs leading-5 text-zinc-500">
                        Your lead and campaign activity will appear here as those features become available.
                    </p>
                </div>
            </aside>
            <div className="min-w-0">{children}</div>
        </div>
    );
}

export function appLayout(section: AppSection) {
    return (page: ReactNode) => <AppLayout activeSection={section}>{page}</AppLayout>;
}
