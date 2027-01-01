import { Link } from '@inertiajs/react';
import type { PaginationLink } from '../types/vocabloom';

interface Props {
    links: PaginationLink[];
    from: number;
    to: number;
    total: number;
}

export function Pagination({ links, from, to, total }: Props) {
    if (total === 0 || links.length <= 3) {
        return null;
    }

    return (
        <div className="flex flex-wrap items-center justify-between gap-3 border-t border-slate-200/80 px-6 py-4 dark:border-slate-800/80">
            <p className="text-xs font-medium text-slate-500 dark:text-slate-400">
                Menampilkan{' '}
                <span className="font-bold tabular-nums text-slate-800 dark:text-slate-200">
                    {from}–{to}
                </span>{' '}
                dari <span className="font-bold tabular-nums text-slate-800 dark:text-slate-200">{total}</span> entri
            </p>
            <nav className="flex flex-wrap items-center gap-1" aria-label="Pagination">
                {links.map((link, index) => {
                    const label = link.label.replace('&laquo; Previous', '←').replace('Next &raquo;', '→');
                    const itemKey = `${link.label}-${index}`;

                    if (!link.url) {
                        return (
                            <span
                                key={itemKey}
                                className="inline-flex h-8 min-w-8 items-center justify-center rounded-lg px-2.5 text-xs font-semibold text-slate-300 dark:text-slate-600"
                            >
                                {label}
                            </span>
                        );
                    }

                    return (
                        <Link
                            key={itemKey}
                            href={link.url}
                            preserveScroll
                            className={`inline-flex h-8 min-w-8 items-center justify-center rounded-lg px-2.5 text-xs font-bold transition ${
                                link.active
                                    ? 'bg-[#1D54D6] text-white shadow-[0_2px_8px_-2px_rgba(29,84,214,0.45)]'
                                    : 'text-slate-600 hover:bg-slate-100 hover:text-slate-900 dark:text-slate-300 dark:hover:bg-slate-800 dark:hover:text-white'
                            }`}
                        >
                            {label}
                        </Link>
                    );
                })}
            </nav>
        </div>
    );
}
