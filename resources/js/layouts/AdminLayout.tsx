import { Form, Link, usePage } from '@inertiajs/react';
import { type ReactNode, useEffect, useState } from 'react';
import type { SharedAuthProps } from '../types/vocabloom';
import {
    BookIcon,
    CheckCircleIcon,
    DashboardIcon,
    LogOutIcon,
    MoonIcon,
    SunIcon,
    UsersIcon,
} from '../components/AdminIcons';
import { VocabloomBrand } from '../components/VocabloomBrand';

interface Props {
    title: string;
    subtitle?: string;
    actions?: ReactNode;
    children: ReactNode;
}

const NAV_ITEMS = [
    { label: 'Dashboard', href: '/admin', match: '/admin', icon: DashboardIcon },
    { label: 'Kosakata', href: '/admin/cards', match: '/admin/cards', icon: BookIcon },
    { label: 'Pengguna', href: '/admin/users', match: '/admin/users', icon: UsersIcon },
];

export function AdminLayout({ title, subtitle, actions, children }: Props) {
    const page = usePage<{ auth?: SharedAuthProps }>();
    const currentUrl = page.url.split('?')[0];
    const user = page.props.auth?.user;
    const toast = page.flash?.toast;

    const [isDark, setIsDark] = useState(false);

    useEffect(() => {
        setIsDark(document.documentElement.classList.contains('dark'));
    }, []);

    function toggleTheme() {
        const nextDark = !isDark;
        setIsDark(nextDark);
        document.documentElement.classList.toggle('dark', nextDark);
        try {
            localStorage.setItem('vocabloom-admin-theme', nextDark ? 'dark' : 'light');
        } catch {
            // Ignore storage unavailability
        }
    }

    function isActive(match: string): boolean {
        if (match === '/admin') {
            return currentUrl === '/admin' || currentUrl === '/admin/';
        }
        return currentUrl.startsWith(match);
    }

    const initials = (user?.name ?? 'A')
        .split(' ')
        .filter(Boolean)
        .slice(0, 2)
        .map((part) => part[0]?.toUpperCase() ?? '')
        .join('');

    return (
        <div className="min-h-screen bg-[#F6F8FC] text-slate-900 transition-colors duration-200 dark:bg-[#090E1A] dark:text-slate-100">
            {/* Desktop Fixed Sidebar */}
            <aside className="hidden lg:fixed lg:inset-y-0 lg:left-0 lg:z-40 lg:flex lg:w-64 lg:flex-col lg:border-r lg:border-slate-200/80 lg:bg-white dark:lg:border-slate-800/80 dark:lg:bg-[#0D1424]">
                <div className="flex h-16 shrink-0 items-center border-b border-slate-100 px-6 dark:border-slate-800/80">
                    <Link href="/admin" className="focus:outline-none">
                        <VocabloomBrand compact />
                    </Link>
                </div>

                <div className="flex flex-1 flex-col justify-between overflow-y-auto px-3.5 py-5">
                    <div>
                        <div className="mb-2 px-3 text-[11px] font-bold tracking-wider text-slate-400 uppercase dark:text-slate-500">
                            Menu Utama
                        </div>
                        <nav aria-label="Admin Navigation" className="space-y-1">
                            {NAV_ITEMS.map((item) => {
                                const active = isActive(item.match);
                                const Icon = item.icon;
                                return (
                                    <Link
                                        key={item.href}
                                        href={item.href}
                                        className={`group relative flex items-center gap-3 rounded-xl px-3 py-2.5 text-sm font-semibold transition-all ${
                                            active
                                                ? 'bg-blue-50/90 font-bold text-[#1D54D6] dark:bg-sky-950/50 dark:text-sky-300'
                                                : 'text-slate-600 hover:bg-slate-100/80 hover:text-slate-900 dark:text-slate-400 dark:hover:bg-slate-800/60 dark:hover:text-slate-100'
                                        }`}
                                    >
                                        {active && (
                                            <span
                                                aria-hidden="true"
                                                className="absolute left-0 h-5 w-1 rounded-r-full bg-[#1D54D6] dark:bg-sky-400"
                                            />
                                        )}
                                        <Icon
                                            className={`h-[18px] w-[18px] shrink-0 transition-colors ${
                                                active
                                                    ? 'text-[#1D54D6] dark:text-sky-400'
                                                    : 'text-slate-400 group-hover:text-slate-700 dark:text-slate-500 dark:group-hover:text-slate-200'
                                            }`}
                                        />
                                        <span>{item.label}</span>
                                    </Link>
                                );
                            })}
                        </nav>
                    </div>

                    <div className="border-t border-slate-100 pt-4 dark:border-slate-800/80">
                        {user && (
                            <div className="mb-3 flex items-center gap-3 rounded-xl px-2.5 py-2">
                                <div className="flex h-9 w-9 shrink-0 items-center justify-center rounded-full bg-linear-to-br from-[#1D54D6] to-[#10B981] text-xs font-extrabold text-white shadow-xs">
                                    {initials}
                                </div>
                                <div className="min-w-0">
                                    <div className="truncate text-sm font-bold text-slate-900 dark:text-white">
                                        {user.name}
                                    </div>
                                    <div className="truncate text-xs text-slate-500 dark:text-slate-400">
                                        {user.email}
                                    </div>
                                </div>
                            </div>
                        )}
                        <div className="flex items-center gap-1.5 px-1">
                            <Link
                                href="/"
                                className="flex-1 rounded-xl border border-slate-200/90 px-3 py-2 text-center text-xs font-bold text-slate-600 transition hover:bg-slate-50 hover:text-slate-900 dark:border-slate-700/80 dark:text-slate-300 dark:hover:bg-slate-800"
                            >
                                Halaman Server
                            </Link>
                            <Form action="/logout" method="post">
                                {({ processing }) => (
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        title="Keluar"
                                        aria-label="Keluar dari Web Admin"
                                        className="inline-flex cursor-pointer items-center justify-center rounded-xl border border-slate-200/90 p-2 text-slate-500 transition hover:border-rose-200 hover:bg-rose-50 hover:text-rose-600 disabled:opacity-50 dark:border-slate-700/80 dark:text-slate-400 dark:hover:border-rose-900/60 dark:hover:bg-rose-950/40 dark:hover:text-rose-300"
                                    >
                                        <LogOutIcon className="h-4 w-4" />
                                    </button>
                                )}
                            </Form>
                        </div>
                    </div>
                </div>
            </aside>

            {/* Mobile Top Header & Navigation */}
            <div className="sticky top-0 z-30 border-b border-slate-200/80 bg-white/85 backdrop-blur-md lg:hidden dark:border-slate-800/80 dark:bg-[#0D1424]/85">
                <div className="flex items-center justify-between px-4 py-3">
                    <Link href="/admin">
                        <VocabloomBrand compact />
                    </Link>
                    <div className="flex items-center gap-2">
                        <button
                            type="button"
                            onClick={toggleTheme}
                            aria-label={isDark ? 'Aktifkan mode terang' : 'Aktifkan mode gelap'}
                            className="cursor-pointer rounded-lg p-2 text-slate-600 transition hover:bg-slate-100 dark:text-slate-300 dark:hover:bg-slate-800"
                        >
                            {isDark ? <SunIcon className="h-4 w-4" /> : <MoonIcon className="h-4 w-4" />}
                        </button>
                        <Form action="/logout" method="post">
                            {({ processing }) => (
                                <button
                                    type="submit"
                                    disabled={processing}
                                    aria-label="Keluar"
                                    className="cursor-pointer rounded-lg p-2 text-rose-600 hover:bg-rose-50 dark:text-rose-400 dark:hover:bg-rose-950/40"
                                >
                                    <LogOutIcon className="h-4 w-4" />
                                </button>
                            )}
                        </Form>
                    </div>
                </div>
                <nav
                    aria-label="Mobile Navigation"
                    className="flex gap-1.5 overflow-x-auto border-t border-slate-100 px-4 py-2 dark:border-slate-800/80"
                >
                    {NAV_ITEMS.map((item) => {
                        const active = isActive(item.match);
                        const Icon = item.icon;
                        return (
                            <Link
                                key={item.href}
                                href={item.href}
                                className={`inline-flex shrink-0 items-center gap-2 rounded-lg px-3 py-1.5 text-xs font-bold transition ${
                                    active
                                        ? 'bg-[#1D54D6] text-white'
                                        : 'text-slate-600 hover:bg-slate-100 dark:text-slate-300 dark:hover:bg-slate-800'
                                }`}
                            >
                                <Icon className="h-3.5 w-3.5" />
                                {item.label}
                            </Link>
                        );
                    })}
                </nav>
            </div>

            {/* Main Area */}
            <div className="lg:pl-64">
                {/* Desktop Sticky Bar */}
                <header className="hidden lg:sticky lg:top-0 lg:z-30 lg:flex lg:h-16 lg:items-center lg:justify-between lg:border-b lg:border-slate-200/75 lg:bg-white/80 lg:px-10 lg:backdrop-blur-md dark:lg:border-slate-800/80 dark:lg:bg-[#090E1A]/80">
                    <div className="flex items-center gap-2 text-xs font-semibold text-slate-400 dark:text-slate-500">
                        <span>Vocabloom</span>
                        <span>/</span>
                        <span className="font-bold text-slate-700 dark:text-slate-200">{title}</span>
                    </div>

                    <div className="flex items-center gap-3">
                        <button
                            type="button"
                            onClick={toggleTheme}
                            title={isDark ? 'Mode Terang' : 'Mode Gelap'}
                            aria-label={isDark ? 'Aktifkan mode terang' : 'Aktifkan mode gelap'}
                            className="cursor-pointer rounded-full p-2 text-slate-500 transition hover:bg-slate-100 hover:text-slate-900 dark:text-slate-400 dark:hover:bg-slate-800 dark:hover:text-white"
                        >
                            {isDark ? (
                                <SunIcon className="h-[18px] w-[18px]" />
                            ) : (
                                <MoonIcon className="h-[18px] w-[18px]" />
                            )}
                        </button>
                        {actions}
                    </div>
                </header>

                <main className="mx-auto max-w-[1360px] px-4 py-6 sm:px-7 lg:px-10 lg:py-8">
                    {typeof toast === 'string' && toast.length > 0 && (
                        <div
                            role="status"
                            className="mb-6 flex items-center gap-3 rounded-2xl border border-emerald-200/90 bg-white px-4 py-3 text-sm font-semibold text-emerald-700 shadow-[0_4px_16px_-6px_rgba(16,185,129,0.2)] dark:border-emerald-900/70 dark:bg-[#0F172A] dark:text-emerald-300"
                        >
                            <CheckCircleIcon className="h-5 w-5 shrink-0 text-[#10B981]" />
                            <span>{toast}</span>
                        </div>
                    )}

                    <div className="mb-7 flex flex-wrap items-end justify-between gap-4">
                        <div>
                            <h1 className="text-2xl font-extrabold tracking-tight text-slate-900 sm:text-[28px] dark:text-white">
                                {title}
                            </h1>
                            {subtitle && <p className="mt-1 text-sm text-slate-500 dark:text-slate-400">{subtitle}</p>}
                        </div>
                        {actions && <div className="lg:hidden">{actions}</div>}
                    </div>

                    {children}
                </main>
            </div>
        </div>
    );
}
