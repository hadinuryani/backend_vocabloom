import { Head, Link, usePage } from '@inertiajs/react';
import { ArrowRightIcon } from '../components/AdminIcons';
import { VocabloomBrand } from '../components/VocabloomBrand';
import type { SharedAuthProps } from '../types/vocabloom';

interface Props {
    laravelVersion: string;
}

const API_ENDPOINTS = [
    { path: '/api/v1/garden', desc: 'Ringkasan progres harian & Tree Growth 10 level' },
    { path: '/api/v1/catalog', desc: 'Delta sinkronisasi kosakata offline-first ke perangkat' },
    { path: '/api/v1/study/sync', desc: 'Unggah batch hasil ulasan Flashcard & Kuis offline' },
    { path: '/api/v1/leaderboard', desc: 'Papan peringkat poin kuis dan streak komunitas' },
];

export default function Welcome({ laravelVersion }: Props) {
    const page = usePage<{ auth?: SharedAuthProps }>();
    const user = page.props.auth?.user;

    return (
        <>
            <Head title="Vocabloom — Backend & Web Admin" />
            <div className="relative flex min-h-screen flex-col items-center justify-center overflow-hidden bg-[#F6F8FC] px-6 py-14 text-slate-900 dark:bg-[#090E1A] dark:text-slate-100">
                <div
                    aria-hidden="true"
                    className="pointer-events-none absolute -top-40 left-1/2 h-[440px] w-[820px] -translate-x-1/2 rounded-full bg-linear-to-r from-[#1D54D6]/14 via-sky-400/10 to-[#10B981]/14 blur-3xl"
                />

                <div className="relative w-full max-w-4xl overflow-hidden rounded-3xl border border-slate-200/80 bg-white shadow-[0_2px_8px_rgba(15,23,42,0.04),0_24px_56px_-18px_rgba(15,23,42,0.1)] dark:border-slate-800/80 dark:bg-[#0F172A]">
                    <div className="flex flex-wrap items-center justify-between gap-4 border-b border-slate-100 px-8 py-7 dark:border-slate-800/80">
                        <VocabloomBrand />
                        <div className="flex items-center gap-2 text-xs font-bold text-[#059669] dark:text-emerald-400">
                            <span className="h-2 w-2 rounded-full bg-[#10B981]" />
                            <span>REST API v1 &amp; Web Admin Aktif</span>
                        </div>
                    </div>

                    <div className="grid gap-6 p-8 md:grid-cols-2">
                        <div className="flex flex-col justify-between rounded-2xl border border-slate-200/80 bg-[#F6F8FC] p-6 dark:border-slate-800 dark:bg-[#090E1A]">
                            <div>
                                <div className="text-[11px] font-extrabold tracking-wider text-[#1D54D6] uppercase dark:text-sky-400">
                                    Panel Administrator
                                </div>
                                <h2 className="mt-2 text-xl font-extrabold tracking-tight text-slate-900 dark:text-white">
                                    Kelola Kosakata &amp; Pengguna
                                </h2>
                                <p className="mt-2 text-sm leading-relaxed text-slate-600 dark:text-slate-400">
                                    Tambah kata baru per kelas kata (Verb, Noun, Adjective, Adverb, Idiom) dan pantau
                                    pertumbuhan streak pembelajar secara langsung.
                                </p>
                            </div>
                            <div className="pt-6">
                                {user?.is_admin ? (
                                    <Link
                                        href="/admin"
                                        className="inline-flex items-center gap-2 rounded-xl bg-[#1D54D6] px-5 py-2.5 text-sm font-bold text-white shadow-[0_6px_18px_-6px_rgba(29,84,214,0.55)] transition hover:bg-[#1744B3]"
                                    >
                                        <span>Buka Dashboard Admin</span>
                                        <ArrowRightIcon className="h-4 w-4" />
                                    </Link>
                                ) : (
                                    <Link
                                        href="/login"
                                        className="inline-flex items-center gap-2 rounded-xl bg-[#1D54D6] px-5 py-2.5 text-sm font-bold text-white shadow-[0_6px_18px_-6px_rgba(29,84,214,0.55)] transition hover:bg-[#1744B3]"
                                    >
                                        <span>Masuk Admin</span>
                                        <ArrowRightIcon className="h-4 w-4" />
                                    </Link>
                                )}
                            </div>
                        </div>

                        <div className="rounded-2xl border border-slate-200/80 bg-[#F6F8FC] p-6 dark:border-slate-800 dark:bg-[#090E1A]">
                            <div className="text-[11px] font-extrabold tracking-wider text-[#059669] uppercase dark:text-emerald-400">
                                Kontrak API Flutter
                            </div>
                            <h2 className="mt-2 text-xl font-extrabold tracking-tight text-slate-900 dark:text-white">
                                Endpoint Sinkronisasi
                            </h2>
                            <ul className="mt-4 space-y-3">
                                {API_ENDPOINTS.map((ep) => (
                                    <li key={ep.path} className="text-xs">
                                        <code className="font-mono font-semibold text-[#1D54D6] dark:text-sky-400">
                                            {ep.path}
                                        </code>
                                        <p className="mt-0.5 text-slate-500 dark:text-slate-400">{ep.desc}</p>
                                    </li>
                                ))}
                            </ul>
                        </div>
                    </div>

                    <div className="flex flex-wrap items-center justify-between gap-3 border-t border-slate-100 px-8 py-4 text-xs text-slate-500 dark:border-slate-800/80 dark:text-slate-400">
                        <span>Laravel for Go v{laravelVersion}</span>
                        <span className="font-mono">admin@vocabloom.app / password</span>
                    </div>
                </div>
            </div>
        </>
    );
}
