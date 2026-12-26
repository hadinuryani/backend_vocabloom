import { Head, Link } from '@inertiajs/react';
import { type ReactNode, useState } from 'react';
import {
    ArrowRightIcon,
    BookIcon,
    FlameIcon,
    LayersIcon,
    PlusIcon,
    TrendingUpIcon,
    UsersIcon,
} from '../../components/AdminIcons';
import { AdminLayout } from '../../layouts/AdminLayout';
import { PART_OF_SPEECH_META, type PartOfSpeech, type VocabCard, type VocabUser } from '../../types/vocabloom';

interface Props {
    stats: {
        users_count: number;
        pos_count: number;
        cards_count: number;
        reviews_count: number;
        reviews_today: number;
    };
    posStats: { key: PartOfSpeech; count: number }[];
    weeklyActivity: { date: string; label: string; count: number }[];
    recentCards: VocabCard[];
    topLearners: VocabUser[];
}

export default function Dashboard({ stats, posStats, weeklyActivity, recentCards, topLearners }: Props) {
    const [hoveredDayIndex, setHoveredDayIndex] = useState<number | null>(null);

    const totalPosCards = Math.max(
        1,
        posStats.reduce((sum, item) => sum + item.count, 0),
    );
    const maxPosCount = Math.max(1, ...posStats.map((p) => p.count));
    const maxDayCount = Math.max(1, ...weeklyActivity.map((d) => d.count));
    const weeklyTotal = weeklyActivity.reduce((sum, d) => sum + d.count, 0);
    const weeklyAvg = weeklyActivity.length > 0 ? (weeklyTotal / weeklyActivity.length).toFixed(1) : '0';

    return (
        <>
            <Head title="Dashboard — Vocabloom Admin" />
            <AdminLayout
                title="Dashboard Admin"
                subtitle="Ringkasan kosakata per kelas kata, pertumbuhan belajar, dan pengguna aktif"
                actions={
                    <Link
                        href="/admin/cards"
                        className="inline-flex items-center gap-2 rounded-xl bg-[#10B981] px-4 py-2.5 text-sm font-bold text-white shadow-[0_6px_18px_-6px_rgba(16,185,129,0.55)] transition hover:bg-[#059669]"
                    >
                        <PlusIcon className="h-4 w-4" />
                        <span>Kelola Kosakata</span>
                    </Link>
                }
            >
                {/* KPI Cards */}
                <section className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
                    <MetricCard
                        label="Total Kosakata"
                        value={stats.cards_count}
                        caption="Tersedia di Flashcard & Kuis"
                        accent="blue"
                        icon={<BookIcon className="h-5 w-5" />}
                    />
                    <MetricCard
                        label="Kelas Kata Aktif"
                        value={stats.pos_count}
                        caption="Verb · Noun · Adj · Adv · Idiom"
                        accent="emerald"
                        icon={<LayersIcon className="h-5 w-5" />}
                    />
                    <MetricCard
                        label="Pengguna Terdaftar"
                        value={stats.users_count}
                        caption="Akun aktif & sinkron"
                        accent="blue"
                        icon={<UsersIcon className="h-5 w-5" />}
                    />
                    <MetricCard
                        label="Ulasan Hari Ini"
                        value={stats.reviews_today}
                        caption={`Total sepanjang waktu: ${stats.reviews_count}`}
                        accent="emerald"
                        icon={<TrendingUpIcon className="h-5 w-5" />}
                    />
                </section>

                {/* Visual Analytics Grid */}
                <section className="mt-6 grid gap-6 lg:grid-cols-12">
                    {/* Weekly Bar Chart */}
                    <div className="flex flex-col justify-between rounded-2xl border border-slate-200/80 bg-white p-6 shadow-[0_1px_2px_rgba(15,23,42,0.03),0_10px_28px_-12px_rgba(15,23,42,0.06)] lg:col-span-7 dark:border-slate-800/80 dark:bg-[#0F172A]">
                        <div className="flex flex-wrap items-start justify-between gap-4">
                            <div>
                                <h2 className="text-base font-extrabold tracking-tight text-slate-900 dark:text-white">
                                    Aktivitas Belajar 7 Hari Terakhir
                                </h2>
                                <p className="mt-0.5 text-xs text-slate-500 dark:text-slate-400">
                                    Gabungan sesi Flashcard &amp; Kuis Pilihan Ganda
                                </p>
                            </div>
                            <div className="flex items-center gap-5 text-right">
                                <div>
                                    <div className="text-[11px] font-semibold text-slate-400 uppercase dark:text-slate-500">
                                        Total 7 Hari
                                    </div>
                                    <div className="text-lg font-extrabold tabular-nums text-[#1D54D6] dark:text-sky-400">
                                        {weeklyTotal}
                                    </div>
                                </div>
                                <div className="h-7 w-px bg-slate-200 dark:bg-slate-800" />
                                <div>
                                    <div className="text-[11px] font-semibold text-slate-400 uppercase dark:text-slate-500">
                                        Rata-rata/Hari
                                    </div>
                                    <div className="text-lg font-extrabold tabular-nums text-slate-900 dark:text-white">
                                        {weeklyAvg}
                                    </div>
                                </div>
                            </div>
                        </div>

                        <div className="relative mt-8">
                            {/* Subtle Guide Lines */}
                            <div
                                aria-hidden="true"
                                className="pointer-events-none absolute inset-x-0 top-0 bottom-7 flex flex-col justify-between"
                            >
                                <div className="border-t border-dashed border-slate-200/80 dark:border-slate-800" />
                                <div className="border-t border-dashed border-slate-200/80 dark:border-slate-800" />
                                <div className="border-t border-slate-200/90 dark:border-slate-800" />
                            </div>

                            <div className="relative z-10 grid h-52 grid-cols-7 items-end gap-2 sm:gap-4">
                                {weeklyActivity.map((day, idx) => {
                                    const isToday = idx === weeklyActivity.length - 1;
                                    const isHovered = hoveredDayIndex === idx;
                                    const barRatio = day.count / maxDayCount;
                                    const barHeight = day.count === 0 ? 6 : Math.max(14, Math.round(barRatio * 100));

                                    return (
                                        <div
                                            key={day.date}
                                            onMouseEnter={() => setHoveredDayIndex(idx)}
                                            onMouseLeave={() => setHoveredDayIndex(null)}
                                            className="group relative flex h-full cursor-pointer flex-col items-center justify-end"
                                        >
                                            {/* Hover Tooltip */}
                                            <div
                                                className={`pointer-events-none mb-2 rounded-lg bg-slate-900 px-2 py-1 text-[11px] font-bold whitespace-nowrap text-white shadow-md transition-all dark:bg-slate-800 ${
                                                    isHovered ? 'translate-y-0 opacity-100' : 'translate-y-1 opacity-0'
                                                }`}
                                            >
                                                {day.count} ulasan
                                            </div>

                                            <div className="flex h-36 w-full items-end justify-center">
                                                <div
                                                    className={`w-full max-w-[38px] rounded-t-xl transition-all duration-300 ${
                                                        day.count === 0
                                                            ? 'bg-slate-100 group-hover:bg-slate-200 dark:bg-slate-800/80 dark:group-hover:bg-slate-700'
                                                            : isToday
                                                              ? 'bg-linear-to-t from-[#059669] to-[#34D399] shadow-[0_4px_14px_-4px_rgba(16,185,129,0.5)]'
                                                              : 'bg-linear-to-t from-[#1D54D6] to-[#60A5FA] opacity-90 group-hover:opacity-100'
                                                    }`}
                                                    style={{ height: `${barHeight}%` }}
                                                />
                                            </div>

                                            <div className="mt-2.5 flex flex-col items-center">
                                                <span
                                                    className={`text-xs ${
                                                        isToday
                                                            ? 'font-extrabold text-[#059669] dark:text-emerald-400'
                                                            : 'font-semibold text-slate-500 dark:text-slate-400'
                                                    }`}
                                                >
                                                    {isToday ? 'Hari Ini' : day.label}
                                                </span>
                                            </div>
                                        </div>
                                    );
                                })}
                            </div>
                        </div>
                    </div>

                    {/* Part of Speech Distribution */}
                    <div className="flex flex-col justify-between rounded-2xl border border-slate-200/80 bg-white p-6 shadow-[0_1px_2px_rgba(15,23,42,0.03),0_10px_28px_-12px_rgba(15,23,42,0.06)] lg:col-span-5 dark:border-slate-800/80 dark:bg-[#0F172A]">
                        <div>
                            <div className="flex items-center justify-between">
                                <div>
                                    <h2 className="text-base font-extrabold tracking-tight text-slate-900 dark:text-white">
                                        Distribusi Kelas Kata
                                    </h2>
                                    <p className="mt-0.5 text-xs text-slate-500 dark:text-slate-400">
                                        Klik kategori untuk mengelola kata terkait
                                    </p>
                                </div>
                                <Link
                                    href="/admin/cards"
                                    className="inline-flex items-center gap-1 text-xs font-bold text-[#1D54D6] hover:underline dark:text-sky-400"
                                >
                                    <span>Semua</span>
                                    <ArrowRightIcon className="h-3.5 w-3.5" />
                                </Link>
                            </div>

                            {/* Segmented Proportional Spectrum */}
                            <div className="mt-5 flex h-2.5 w-full gap-0.5 overflow-hidden rounded-full bg-slate-100 p-0.5 dark:bg-slate-800">
                                {posStats.map((item) => {
                                    const meta = PART_OF_SPEECH_META[item.key];
                                    const pct = (item.count / totalPosCards) * 100;
                                    if (item.count === 0) return null;
                                    return (
                                        <div
                                            key={item.key}
                                            title={`${meta.label}: ${item.count} kata`}
                                            className={`h-full first:rounded-l-full last:rounded-r-full ${meta.dotClass}`}
                                            style={{ width: `${pct}%` }}
                                        />
                                    );
                                })}
                            </div>

                            <div className="mt-5 space-y-2">
                                {posStats.map((item) => {
                                    const meta = PART_OF_SPEECH_META[item.key];
                                    const widthPct = Math.round((item.count / maxPosCount) * 100);
                                    const sharePct = Math.round((item.count / totalPosCards) * 100);
                                    return (
                                        <Link
                                            key={item.key}
                                            href={`/admin/cards?part_of_speech=${item.key}`}
                                            className="group block rounded-xl px-2.5 py-2 transition hover:bg-slate-50 dark:hover:bg-slate-800/60"
                                        >
                                            <div className="flex items-center justify-between text-xs">
                                                <span className="flex items-center gap-2.5 font-bold text-slate-800 dark:text-slate-100">
                                                    <span className={`h-2 w-2 rounded-full ${meta.dotClass}`} />
                                                    <span>{meta.label}</span>
                                                    <span className="font-medium text-slate-400 dark:text-slate-500">
                                                        {meta.indonesian}
                                                    </span>
                                                </span>
                                                <span className="flex items-center gap-2 tabular-nums">
                                                    <span className="font-bold text-slate-900 dark:text-white">
                                                        {item.count}
                                                    </span>
                                                    <span className="w-8 text-right text-[11px] font-medium text-slate-400 dark:text-slate-500">
                                                        {sharePct}%
                                                    </span>
                                                </span>
                                            </div>
                                            <div className="mt-1.5 h-1.5 w-full overflow-hidden rounded-full bg-slate-100 dark:bg-slate-800">
                                                <div
                                                    className={`h-full rounded-full transition-all duration-300 ${meta.barClass}`}
                                                    style={{
                                                        width: `${item.count === 0 ? 0 : Math.max(6, widthPct)}%`,
                                                    }}
                                                />
                                            </div>
                                        </Link>
                                    );
                                })}
                            </div>
                        </div>
                    </div>
                </section>

                {/* Bottom Details Grid */}
                <section className="mt-6 grid gap-6 lg:grid-cols-12">
                    {/* Recent Cards */}
                    <div className="rounded-2xl border border-slate-200/80 bg-white p-6 shadow-[0_1px_2px_rgba(15,23,42,0.03),0_10px_28px_-12px_rgba(15,23,42,0.06)] lg:col-span-7 dark:border-slate-800/80 dark:bg-[#0F172A]">
                        <div className="mb-4 flex items-center justify-between">
                            <div>
                                <h2 className="text-base font-extrabold tracking-tight text-slate-900 dark:text-white">
                                    Kosakata Terbaru
                                </h2>
                                <p className="mt-0.5 text-xs text-slate-500 dark:text-slate-400">
                                    6 entri terakhir yang tersimpan di database
                                </p>
                            </div>
                            <Link
                                href="/admin/cards"
                                className="inline-flex items-center gap-1 text-xs font-bold text-[#1D54D6] hover:underline dark:text-sky-400"
                            >
                                <span>Lihat daftar</span>
                                <ArrowRightIcon className="h-3.5 w-3.5" />
                            </Link>
                        </div>

                        {recentCards.length === 0 ? (
                            <div className="py-10 text-center text-sm text-slate-400">
                                Belum ada kosakata yang ditambahkan.
                            </div>
                        ) : (
                            <div className="divide-y divide-slate-100 dark:divide-slate-800/80">
                                {recentCards.map((card) => {
                                    const meta = PART_OF_SPEECH_META[card.part_of_speech] ?? PART_OF_SPEECH_META.noun;
                                    return (
                                        <Link
                                            key={card.id}
                                            href={`/admin/cards?search=${encodeURIComponent(card.english_term)}`}
                                            className="group flex items-center justify-between gap-4 rounded-xl px-2 py-3 transition hover:bg-slate-50/90 dark:hover:bg-slate-800/40"
                                        >
                                            <div className="min-w-0 flex-1">
                                                <div className="flex items-baseline gap-2.5">
                                                    <span className="truncate text-sm font-extrabold text-slate-900 group-hover:text-[#1D54D6] dark:text-white dark:group-hover:text-sky-400">
                                                        {card.english_term}
                                                    </span>
                                                    {card.phonetic && (
                                                        <span className="hidden truncate font-mono text-xs text-slate-400 sm:inline dark:text-slate-500">
                                                            {card.phonetic}
                                                        </span>
                                                    )}
                                                </div>
                                                <div className="mt-0.5 truncate text-xs font-medium text-slate-500 dark:text-slate-400">
                                                    {card.indonesian_meaning}
                                                </div>
                                            </div>

                                            <div className="flex shrink-0 items-center gap-2 text-xs font-bold">
                                                <span className={`h-2 w-2 rounded-full ${meta.dotClass}`} />
                                                <span className={meta.textClass}>{meta.label}</span>
                                            </div>
                                        </Link>
                                    );
                                })}
                            </div>
                        )}
                    </div>

                    {/* Top Learners */}
                    <div className="rounded-2xl border border-slate-200/80 bg-white p-6 shadow-[0_1px_2px_rgba(15,23,42,0.03),0_10px_28px_-12px_rgba(15,23,42,0.06)] lg:col-span-5 dark:border-slate-800/80 dark:bg-[#0F172A]">
                        <div className="mb-4 flex items-center justify-between">
                            <div>
                                <h2 className="text-base font-extrabold tracking-tight text-slate-900 dark:text-white">
                                    Pembelajar Konsisten
                                </h2>
                                <p className="mt-0.5 text-xs text-slate-500 dark:text-slate-400">
                                    Berdasarkan streak belajar beruntun
                                </p>
                            </div>
                            <Link
                                href="/admin/users"
                                className="inline-flex items-center gap-1 text-xs font-bold text-[#1D54D6] hover:underline dark:text-sky-400"
                            >
                                <span>Semua pengguna</span>
                                <ArrowRightIcon className="h-3.5 w-3.5" />
                            </Link>
                        </div>

                        {topLearners.length === 0 ? (
                            <div className="py-10 text-center text-sm text-slate-400">Belum ada data pembelajar.</div>
                        ) : (
                            <div className="divide-y divide-slate-100 dark:divide-slate-800/80">
                                {topLearners.map((learner, idx) => {
                                    const initials = learner.name
                                        .split(' ')
                                        .filter(Boolean)
                                        .slice(0, 2)
                                        .map((part) => part[0]?.toUpperCase() ?? '')
                                        .join('');
                                    return (
                                        <div
                                            key={learner.id}
                                            className="flex items-center justify-between gap-3 py-3 first:pt-1 last:pb-1"
                                        >
                                            <div className="flex min-w-0 items-center gap-3">
                                                <span className="w-4 text-xs font-bold tabular-nums text-slate-400 dark:text-slate-500">
                                                    {idx + 1}
                                                </span>
                                                <div className="flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-slate-100 text-xs font-extrabold text-[#1D54D6] dark:bg-slate-800 dark:text-sky-300">
                                                    {initials}
                                                </div>
                                                <div className="min-w-0">
                                                    <div className="truncate text-sm font-bold text-slate-900 dark:text-white">
                                                        {learner.name}
                                                    </div>
                                                    <div className="truncate text-xs text-slate-500 dark:text-slate-400">
                                                        {learner.progresses_count ?? 0} kata dipelajari
                                                    </div>
                                                </div>
                                            </div>

                                            <div className="flex shrink-0 items-center gap-1.5 text-xs font-extrabold tabular-nums text-[#059669] dark:text-emerald-400">
                                                <FlameIcon className="h-4 w-4" />
                                                <span>{learner.current_streak} hari</span>
                                            </div>
                                        </div>
                                    );
                                })}
                            </div>
                        )}
                    </div>
                </section>
            </AdminLayout>
        </>
    );
}

function MetricCard({
    label,
    value,
    caption,
    accent,
    icon,
}: {
    label: string;
    value: number;
    caption: string;
    accent: 'blue' | 'emerald';
    icon: ReactNode;
}) {
    const valueClass =
        accent === 'emerald' ? 'text-[#059669] dark:text-emerald-400' : 'text-[#1D54D6] dark:text-sky-400';
    const iconClass =
        accent === 'emerald' ? 'text-[#10B981]/80 dark:text-emerald-400/75' : 'text-[#1D54D6]/80 dark:text-sky-400/75';

    return (
        <div className="rounded-2xl border border-slate-200/80 bg-white p-5 shadow-[0_1px_2px_rgba(15,23,42,0.03),0_10px_28px_-12px_rgba(15,23,42,0.06)] transition hover:border-slate-300/90 sm:p-6 dark:border-slate-800/80 dark:bg-[#0F172A] dark:hover:border-slate-700">
            <div className="flex items-center justify-between gap-3">
                <span className="text-xs font-bold tracking-wide text-slate-500 dark:text-slate-400">{label}</span>
                <span className={iconClass}>{icon}</span>
            </div>
            <div className={`mt-3 text-3xl font-extrabold tracking-tight tabular-nums sm:text-[34px] ${valueClass}`}>
                {value}
            </div>
            <div className="mt-2 truncate text-xs font-medium text-slate-400 dark:text-slate-500">{caption}</div>
        </div>
    );
}
