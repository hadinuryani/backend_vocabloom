import { Head, router, usePage } from '@inertiajs/react';
import { type FormEvent, useEffect, useState } from 'react';
import { FlameIcon, SearchIcon, XIcon } from '../../../components/AdminIcons';
import { Pagination } from '../../../components/Pagination';
import { AdminLayout } from '../../../layouts/AdminLayout';
import { STUDY_DIRECTION_LABEL, type Paginator, type SharedAuthProps, type VocabUser } from '../../../types/vocabloom';

interface Props {
    users: Paginator<VocabUser>;
    filters: {
        search: string;
    };
}

export default function Index({ users, filters }: Props) {
    const [search, setSearch] = useState(filters.search ?? '');
    const page = usePage<{ auth?: SharedAuthProps }>();
    const currentUser = page.props.auth?.user;

    useEffect(() => {
        setSearch(filters.search ?? '');
    }, [filters.search]);

    function applySearch(nextSearch: string) {
        router.get('/admin/users', { search: nextSearch.trim() || undefined }, { preserveState: true, replace: true });
    }

    function handleSearch(e: FormEvent) {
        e.preventDefault();
        applySearch(search);
    }

    function toggleAdmin(user: VocabUser) {
        const nextRole = !user.is_admin;
        router.patch(`/admin/users/${user.id}`, { is_admin: nextRole }, { preserveScroll: true });
    }

    return (
        <>
            <Head title="Pengguna — Vocabloom Admin" />
            <AdminLayout
                title="Pengguna & Progres"
                subtitle="Pantau streak belajar, jumlah kata hafal, dan hak akses administrator"
            >
                <form onSubmit={handleSearch} className="mb-5 flex flex-wrap items-center justify-between gap-3">
                    <div className="flex w-full items-center gap-2 sm:max-w-md">
                        <div className="relative flex-1">
                            <SearchIcon className="pointer-events-none absolute top-1/2 left-3.5 h-4 w-4 -translate-y-1/2 text-slate-400" />
                            <input
                                type="text"
                                value={search}
                                onChange={(e) => setSearch(e.target.value)}
                                placeholder="Cari nama atau email pengguna..."
                                className="w-full rounded-xl border border-slate-200/90 bg-white py-2.5 pr-9 pl-10 text-sm outline-none transition focus:border-[#1D54D6] focus:ring-4 focus:ring-blue-500/10 dark:border-slate-800 dark:bg-[#0F172A] dark:text-white dark:focus:border-sky-400"
                            />
                            {search && (
                                <button
                                    type="button"
                                    onClick={() => {
                                        setSearch('');
                                        applySearch('');
                                    }}
                                    title="Hapus pencarian"
                                    className="absolute top-1/2 right-2.5 -translate-y-1/2 cursor-pointer rounded-md p-1 text-slate-400 hover:text-slate-700 dark:hover:text-slate-200"
                                >
                                    <XIcon className="h-3.5 w-3.5" />
                                </button>
                            )}
                        </div>
                        <button
                            type="submit"
                            className="cursor-pointer rounded-xl border border-slate-200/90 bg-white px-4 py-2.5 text-sm font-bold text-slate-700 transition hover:bg-slate-50 dark:border-slate-800 dark:bg-[#0F172A] dark:text-slate-200 dark:hover:bg-slate-800"
                        >
                            Cari
                        </button>
                    </div>
                </form>

                <div className="overflow-hidden rounded-2xl border border-slate-200/80 bg-white shadow-[0_1px_2px_rgba(15,23,42,0.03),0_10px_28px_-12px_rgba(15,23,42,0.06)] dark:border-slate-800/80 dark:bg-[#0F172A]">
                    <div className="overflow-x-auto">
                        <table className="w-full text-left text-sm">
                            <thead className="border-b border-slate-200/80 bg-slate-50/70 text-[11px] font-bold tracking-wider text-slate-400 uppercase dark:border-slate-800 dark:bg-slate-900/60 dark:text-slate-500">
                                <tr>
                                    <th className="px-6 py-3.5">Pengguna</th>
                                    <th className="px-6 py-3.5">Peran</th>
                                    <th className="px-6 py-3.5">Kata Dipelajari</th>
                                    <th className="px-6 py-3.5">Streak</th>
                                    <th className="px-6 py-3.5">Target &amp; Arah</th>
                                    <th className="px-6 py-3.5 text-right">Aksi</th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-slate-100 dark:divide-slate-800/80">
                                {users.data.length === 0 ? (
                                    <tr>
                                        <td colSpan={6} className="px-6 py-14 text-center text-sm text-slate-500">
                                            Tidak ada pengguna yang cocok.
                                        </td>
                                    </tr>
                                ) : (
                                    users.data.map((u) => {
                                        const isSelf = currentUser?.id === u.id;
                                        const initials = u.name
                                            .split(' ')
                                            .filter(Boolean)
                                            .slice(0, 2)
                                            .map((part) => part[0]?.toUpperCase() ?? '')
                                            .join('');
                                        return (
                                            <tr
                                                key={u.id}
                                                className="transition hover:bg-slate-50/80 dark:hover:bg-slate-800/35"
                                            >
                                                <td className="px-6 py-4">
                                                    <div className="flex items-center gap-3">
                                                        <div
                                                            className={`flex h-9 w-9 shrink-0 items-center justify-center rounded-full text-xs font-extrabold ${
                                                                u.is_admin
                                                                    ? 'bg-linear-to-br from-[#1D54D6] to-[#10B981] text-white'
                                                                    : 'bg-slate-100 text-[#1D54D6] dark:bg-slate-800 dark:text-sky-300'
                                                            }`}
                                                        >
                                                            {initials}
                                                        </div>
                                                        <div className="min-w-0">
                                                            <div className="truncate font-extrabold text-slate-900 dark:text-white">
                                                                {u.name}
                                                                {isSelf && (
                                                                    <span className="ml-2 text-[11px] font-semibold text-slate-400">
                                                                        (Anda)
                                                                    </span>
                                                                )}
                                                            </div>
                                                            <div className="truncate text-xs text-slate-500 dark:text-slate-400">
                                                                {u.email}
                                                            </div>
                                                        </div>
                                                    </div>
                                                </td>
                                                <td className="px-6 py-4">
                                                    <span className="inline-flex items-center gap-2 text-xs font-bold">
                                                        <span
                                                            className={`h-2 w-2 rounded-full ${
                                                                u.is_admin
                                                                    ? 'bg-[#1D54D6]'
                                                                    : 'bg-slate-300 dark:bg-slate-600'
                                                            }`}
                                                        />
                                                        <span
                                                            className={
                                                                u.is_admin
                                                                    ? 'text-[#1D54D6] dark:text-sky-400'
                                                                    : 'text-slate-600 dark:text-slate-400'
                                                            }
                                                        >
                                                            {u.is_admin ? 'Administrator' : 'Learner'}
                                                        </span>
                                                    </span>
                                                </td>
                                                <td className="px-6 py-4 font-extrabold tabular-nums text-[#059669] dark:text-emerald-400">
                                                    {u.progresses_count ?? 0} kata
                                                </td>
                                                <td className="px-6 py-4">
                                                    <div className="inline-flex items-center gap-1.5 text-xs font-bold tabular-nums text-slate-800 dark:text-slate-200">
                                                        <FlameIcon className="h-3.5 w-3.5 text-[#10B981]" />
                                                        <span>{u.current_streak} hari</span>
                                                        <span className="font-medium text-slate-400 dark:text-slate-500">
                                                            (rekor {u.longest_streak})
                                                        </span>
                                                    </div>
                                                </td>
                                                <td className="px-6 py-4 text-xs font-medium text-slate-600 dark:text-slate-300">
                                                    <span className="tabular-nums font-bold">{u.daily_new_limit}</span>{' '}
                                                    baru/hari ·{' '}
                                                    {STUDY_DIRECTION_LABEL[u.study_direction] ?? u.study_direction}
                                                </td>
                                                <td className="px-6 py-4 text-right whitespace-nowrap">
                                                    <button
                                                        type="button"
                                                        disabled={isSelf && u.is_admin}
                                                        onClick={() => toggleAdmin(u)}
                                                        className="cursor-pointer rounded-lg px-3 py-1.5 text-xs font-bold text-[#1D54D6] transition hover:bg-blue-50 disabled:cursor-not-allowed disabled:opacity-35 dark:text-sky-400 dark:hover:bg-sky-950/60"
                                                    >
                                                        {u.is_admin ? 'Turunkan ke Learner' : 'Jadikan Admin'}
                                                    </button>
                                                </td>
                                            </tr>
                                        );
                                    })
                                )}
                            </tbody>
                        </table>
                    </div>

                    <Pagination links={users.links} from={users.from} to={users.to} total={users.total} />
                </div>
            </AdminLayout>
        </>
    );
}
