import { Head, router, useForm } from '@inertiajs/react';
import { type FormEvent, useEffect, useMemo, useState } from 'react';
import { PencilIcon, PlusIcon, SearchIcon, TrashIcon, XIcon } from '../../../components/AdminIcons';
import { Pagination } from '../../../components/Pagination';
import { AdminLayout } from '../../../layouts/AdminLayout';
import {
    PART_OF_SPEECH_META,
    type Paginator,
    type PartOfSpeech,
    type TopicOption,
    type VocabCard,
} from '../../../types/vocabloom';

interface Props {
    cards: Paginator<VocabCard>;
    partsOfSpeech: PartOfSpeech[];
    topics: TopicOption[];
    filters: {
        search: string;
        part_of_speech: string;
        topic?: string;
    };
}

function groupTopicsBySection(topics: TopicOption[]) {
    const groups: { section: string; label: string; items: TopicOption[] }[] = [];
    const bySection = new Map<string, TopicOption[]>();
    for (const topic of topics) {
        const list = bySection.get(topic.section) ?? [];
        if (!bySection.has(topic.section)) {
            bySection.set(topic.section, list);
            groups.push({ section: topic.section, label: topic.section_title, items: list });
        }
        list.push(topic);
    }
    return groups;
}

export default function Index({ cards, partsOfSpeech, topics, filters }: Props) {
    const [search, setSearch] = useState(filters.search ?? '');
    const [pos, setPos] = useState(filters.part_of_speech ?? '');
    const [topic, setTopic] = useState(filters.topic ?? '');
    const [modalOpen, setModalOpen] = useState(false);
    const [editingCard, setEditingCard] = useState<VocabCard | null>(null);

    const [deletingId, setDeletingId] = useState<number | null>(null);

    const topicGroups = useMemo(() => groupTopicsBySection(topics), [topics]);
    const topicById = useMemo(() => new Map(topics.map((item) => [item.id, item])), [topics]);

    useEffect(() => {
        setSearch(filters.search ?? '');
        setPos(filters.part_of_speech ?? '');
        setTopic(filters.topic ?? '');
    }, [filters.search, filters.part_of_speech, filters.topic]);

    useEffect(() => {
        if (!modalOpen) return;
        function handleKeyDown(event: KeyboardEvent) {
            if (event.key === 'Escape') {
                setModalOpen(false);
            }
        }
        window.addEventListener('keydown', handleKeyDown);
        return () => window.removeEventListener('keydown', handleKeyDown);
    }, [modalOpen]);

    const form = useForm({
        english_term: '',
        indonesian_meaning: '',
        phonetic: '',
        part_of_speech: 'verb' as PartOfSpeech,
        topic: '',
    });

    function applyFilters(nextSearch = search, nextPos = pos, nextTopic = topic) {
        router.get(
            '/admin/cards',
            {
                search: nextSearch.trim() || undefined,
                part_of_speech: nextPos || undefined,
                topic: nextTopic || undefined,
            },
            { preserveState: true, replace: true },
        );
    }

    function selectPos(nextPos: string) {
        setPos(nextPos);
        applyFilters(search, nextPos, topic);
    }

    function selectTopic(nextTopic: string) {
        setTopic(nextTopic);
        applyFilters(search, pos, nextTopic);
    }

    function resetFilters() {
        setSearch('');
        setPos('');
        setTopic('');
        applyFilters('', '', '');
    }

    function openCreateModal() {
        setEditingCard(null);
        form.clearErrors();
        form.setData({
            english_term: '',
            indonesian_meaning: '',
            phonetic: '',
            part_of_speech: (pos as PartOfSpeech) || 'verb',
            topic: topic || '',
        });
        setModalOpen(true);
    }

    function openEditModal(card: VocabCard) {
        setEditingCard(card);
        form.clearErrors();
        form.setData({
            english_term: card.english_term,
            indonesian_meaning: card.indonesian_meaning,
            phonetic: card.phonetic ?? '',
            part_of_speech: card.part_of_speech,
            topic: card.topic ?? '',
        });
        setModalOpen(true);
    }

    function handleSubmit(e: FormEvent) {
        e.preventDefault();
        const options = {
            preserveScroll: true,
            onSuccess: () => setModalOpen(false),
        };
        if (editingCard) {
            form.patch(`/admin/cards/${editingCard.id}`, options);
        } else {
            form.post('/admin/cards', options);
        }
    }

    function handleDelete(card: VocabCard) {
        if (deletingId !== null || !window.confirm(`Hapus kosakata "${card.english_term}"?`)) {
            return;
        }
        setDeletingId(card.id);
        router.delete(`/admin/cards/${card.id}`, {
            preserveScroll: true,
            onFinish: () => setDeletingId(null),
        });
    }

    const previewMeta = PART_OF_SPEECH_META[form.data.part_of_speech] ?? PART_OF_SPEECH_META.verb;

    return (
        <>
            <Head title="Kelola Kosakata — Vocabloom Admin" />
            <AdminLayout
                title="Kelola Kosakata"
                subtitle="Semua kosakata otomatis tersinkron ke Flashcard, Kelas Kata, & Kuis di Flutter"
                actions={
                    <button
                        type="button"
                        onClick={openCreateModal}
                        className="inline-flex cursor-pointer items-center gap-2 rounded-xl bg-[#10B981] px-4 py-2.5 text-sm font-bold text-white shadow-[0_6px_18px_-6px_rgba(16,185,129,0.55)] transition hover:bg-[#059669]"
                    >
                        <PlusIcon className="h-4 w-4" />
                        <span>Tambah Kosakata</span>
                    </button>
                }
            >
                {/* Segmented POS Filter & Search */}
                <div className="mb-5 flex flex-col gap-3 lg:flex-row lg:items-center lg:justify-between">
                    <div
                        role="tablist"
                        aria-label="Filter Kelas Kata"
                        className="flex items-center gap-1 overflow-x-auto rounded-2xl border border-slate-200/80 bg-white p-1 shadow-2xs dark:border-slate-800/80 dark:bg-[#0F172A]"
                    >
                        <button
                            type="button"
                            onClick={() => selectPos('')}
                            className={`cursor-pointer rounded-xl px-3.5 py-2 text-xs font-bold whitespace-nowrap transition ${
                                pos === ''
                                    ? 'bg-[#1D54D6] text-white shadow-xs'
                                    : 'text-slate-600 hover:bg-slate-100 hover:text-slate-900 dark:text-slate-400 dark:hover:bg-slate-800 dark:hover:text-white'
                            }`}
                        >
                            Semua
                        </button>
                        {partsOfSpeech.map((k) => {
                            const meta = PART_OF_SPEECH_META[k];
                            const active = pos === k;
                            return (
                                <button
                                    key={k}
                                    type="button"
                                    onClick={() => selectPos(k)}
                                    className={`inline-flex cursor-pointer items-center gap-2 rounded-xl px-3.5 py-2 text-xs font-bold whitespace-nowrap transition ${
                                        active
                                            ? 'bg-[#1D54D6] text-white shadow-xs'
                                            : 'text-slate-600 hover:bg-slate-100 hover:text-slate-900 dark:text-slate-400 dark:hover:bg-slate-800 dark:hover:text-white'
                                    }`}
                                >
                                    <span
                                        className={`h-1.5 w-1.5 rounded-full ${active ? 'bg-white' : meta.dotClass}`}
                                    />
                                    <span>{meta.label}</span>
                                </button>
                            );
                        })}
                    </div>

                    <div className="flex flex-col gap-2 sm:flex-row sm:items-center lg:w-auto">
                        <select
                            aria-label="Filter Topik Kosakata"
                            value={topic}
                            onChange={(e) => selectTopic(e.target.value)}
                            className="rounded-xl border border-slate-200/90 bg-white px-3.5 py-2.5 text-sm font-semibold text-slate-700 outline-none transition focus:border-[#1D54D6] focus:ring-4 focus:ring-blue-500/10 sm:w-52 dark:border-slate-800 dark:bg-[#0F172A] dark:text-slate-200 dark:focus:border-sky-400"
                        >
                            <option value="">Semua Topik (47)</option>
                            {topicGroups.map((group) => (
                                <optgroup key={group.section} label={group.label}>
                                    {group.items.map((item) => (
                                        <option key={item.id} value={item.id}>
                                            {item.title}
                                        </option>
                                    ))}
                                </optgroup>
                            ))}
                        </select>

                        <form
                            onSubmit={(e) => {
                                e.preventDefault();
                                applyFilters();
                            }}
                            className="flex items-center gap-2 lg:w-80"
                        >
                            <div className="relative flex-1">
                                <SearchIcon className="pointer-events-none absolute top-1/2 left-3.5 h-4 w-4 -translate-y-1/2 text-slate-400" />
                                <input
                                    type="text"
                                    value={search}
                                    onChange={(e) => setSearch(e.target.value)}
                                    placeholder="Cari kosakata atau arti..."
                                    className="w-full rounded-xl border border-slate-200/90 bg-white py-2.5 pr-9 pl-10 text-sm outline-none transition focus:border-[#1D54D6] focus:ring-4 focus:ring-blue-500/10 dark:border-slate-800 dark:bg-[#0F172A] dark:text-white dark:focus:border-sky-400"
                                />
                                {(search || pos || topic) && (
                                    <button
                                        type="button"
                                        onClick={resetFilters}
                                        title="Reset filter"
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
                        </form>
                    </div>
                </div>

                {/* Cards Table */}
                <div className="overflow-hidden rounded-2xl border border-slate-200/80 bg-white shadow-[0_1px_2px_rgba(15,23,42,0.03),0_10px_28px_-12px_rgba(15,23,42,0.06)] dark:border-slate-800/80 dark:bg-[#0F172A]">
                    <div className="overflow-x-auto">
                        <table className="w-full text-left text-sm">
                            <thead className="border-b border-slate-200/80 bg-slate-50/70 text-[11px] font-bold tracking-wider text-slate-400 uppercase dark:border-slate-800 dark:bg-slate-900/60 dark:text-slate-500">
                                <tr>
                                    <th className="px-6 py-3.5">Kosakata (EN)</th>
                                    <th className="px-6 py-3.5">Arti (ID)</th>
                                    <th className="px-6 py-3.5">Kelas Kata</th>
                                    <th className="px-6 py-3.5 text-right">Aksi</th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-slate-100 dark:divide-slate-800/80">
                                {cards.data.length === 0 ? (
                                    <tr>
                                        <td colSpan={4} className="px-6 py-14 text-center">
                                            <div className="text-sm font-bold text-slate-700 dark:text-slate-200">
                                                Belum ada kosakata ditemukan
                                            </div>
                                            <p className="mt-1 text-xs text-slate-500 dark:text-slate-400">
                                                Ubah kata kunci pencarian atau tambah kosakata baru sekarang.
                                            </p>
                                        </td>
                                    </tr>
                                ) : (
                                    cards.data.map((card) => {
                                        const meta =
                                            PART_OF_SPEECH_META[card.part_of_speech] ?? PART_OF_SPEECH_META.noun;
                                        return (
                                            <tr
                                                key={card.id}
                                                className="group transition hover:bg-slate-50/80 dark:hover:bg-slate-800/35"
                                            >
                                                <td className="px-6 py-4">
                                                    <div className="font-extrabold text-slate-900 dark:text-white">
                                                        {card.english_term}
                                                    </div>
                                                    {card.phonetic && (
                                                        <div className="mt-0.5 font-mono text-xs text-slate-400 dark:text-slate-500">
                                                            {card.phonetic}
                                                        </div>
                                                    )}
                                                </td>
                                                <td className="px-6 py-4 font-semibold text-slate-700 dark:text-slate-200">
                                                    {card.indonesian_meaning}
                                                </td>
                                                <td className="px-6 py-4">
                                                    <div className="inline-flex items-center gap-2 text-xs font-bold">
                                                        <span className={`h-2 w-2 rounded-full ${meta.dotClass}`} />
                                                        <span className={meta.textClass}>{meta.label}</span>
                                                    </div>
                                                    {card.topic && topicById.get(card.topic) && (
                                                        <div className="mt-0.5 text-xs text-slate-500 dark:text-slate-400">
                                                            {topicById.get(card.topic)?.title}
                                                        </div>
                                                    )}
                                                </td>
                                                <td className="px-6 py-4 text-right whitespace-nowrap">
                                                    <div className="inline-flex items-center justify-end gap-1">
                                                        <button
                                                            type="button"
                                                            onClick={() => openEditModal(card)}
                                                            title="Edit Kosakata"
                                                            className="inline-flex cursor-pointer items-center gap-1.5 rounded-lg px-2.5 py-1.5 text-xs font-bold text-slate-500 transition hover:bg-blue-50 hover:text-[#1D54D6] dark:text-slate-400 dark:hover:bg-sky-950/60 dark:hover:text-sky-300"
                                                        >
                                                            <PencilIcon className="h-3.5 w-3.5" />
                                                            <span>Edit</span>
                                                        </button>
                                                        <button
                                                            type="button"
                                                            disabled={deletingId === card.id}
                                                            onClick={() => handleDelete(card)}
                                                            title="Hapus Kosakata"
                                                            className="inline-flex cursor-pointer items-center gap-1.5 rounded-lg px-2.5 py-1.5 text-xs font-bold text-slate-400 transition hover:bg-rose-50 hover:text-rose-600 disabled:cursor-not-allowed disabled:opacity-45 dark:text-slate-500 dark:hover:bg-rose-950/50 dark:hover:text-rose-400"
                                                        >
                                                            <TrashIcon className="h-3.5 w-3.5" />
                                                            <span>
                                                                {deletingId === card.id ? 'Menghapus...' : 'Hapus'}
                                                            </span>
                                                        </button>
                                                    </div>
                                                </td>
                                            </tr>
                                        );
                                    })
                                )}
                            </tbody>
                        </table>
                    </div>

                    <Pagination links={cards.links} from={cards.from} to={cards.to} total={cards.total} />
                </div>

                {/* Create / Edit Modal */}
                {modalOpen && (
                    <div
                        role="dialog"
                        aria-modal="true"
                        aria-labelledby="card-modal-title"
                        className="fixed inset-0 z-50 flex items-center justify-center bg-slate-950/55 p-4 backdrop-blur-xs"
                    >
                        <div className="w-full max-w-lg overflow-hidden rounded-3xl border border-slate-200/90 bg-white shadow-2xl dark:border-slate-800 dark:bg-[#0F172A]">
                            <div className="flex items-center justify-between border-b border-slate-100 px-6 py-4 dark:border-slate-800">
                                <div>
                                    <h2
                                        id="card-modal-title"
                                        className="text-lg font-extrabold tracking-tight text-slate-900 dark:text-white"
                                    >
                                        {editingCard ? 'Edit Kosakata' : 'Tambah Kosakata Baru'}
                                    </h2>
                                    <p className="text-xs text-slate-500 dark:text-slate-400">
                                        Data langsung aktif di aplikasi mobile pengguna
                                    </p>
                                </div>
                                <button
                                    type="button"
                                    onClick={() => setModalOpen(false)}
                                    aria-label="Tutup modal"
                                    className="cursor-pointer rounded-xl p-1.5 text-slate-400 transition hover:bg-slate-100 hover:text-slate-700 dark:hover:bg-slate-800 dark:hover:text-slate-200"
                                >
                                    <XIcon className="h-4 w-4" />
                                </button>
                            </div>

                            <form onSubmit={handleSubmit} className="space-y-5 p-6">
                                {/* Live Flashcard Preview */}
                                <div className="rounded-2xl border border-slate-200/80 bg-[#F6F8FC] p-4 dark:border-slate-800 dark:bg-[#090E1A]">
                                    <div className="flex items-center justify-between text-[11px] font-bold">
                                        <span className="tracking-wider text-slate-400 uppercase dark:text-slate-500">
                                            Pratinjau Kartu
                                            {form.data.topic && topicById.get(form.data.topic)
                                                ? ` • ${topicById.get(form.data.topic)?.title}`
                                                : ''}
                                        </span>
                                        <span className={`inline-flex items-center gap-1.5 ${previewMeta.textClass}`}>
                                            <span className={`h-1.5 w-1.5 rounded-full ${previewMeta.dotClass}`} />
                                            {previewMeta.label}
                                        </span>
                                    </div>
                                    <div className="mt-2 flex flex-wrap items-baseline justify-between gap-2">
                                        <div>
                                            <span className="text-base font-extrabold text-slate-900 dark:text-white">
                                                {form.data.english_term.trim() || 'resilient'}
                                            </span>
                                            {(form.data.phonetic.trim() || !form.data.english_term.trim()) && (
                                                <span className="ml-2 font-mono text-xs text-slate-400">
                                                    {form.data.phonetic.trim() || '/rɪˈzɪliənt/'}
                                                </span>
                                            )}
                                        </div>
                                        <span className="text-sm font-bold text-[#1D54D6] dark:text-sky-400">
                                            {form.data.indonesian_meaning.trim() || 'tangguh, cepat pulih'}
                                        </span>
                                    </div>
                                </div>

                                {/* Part of Speech Picker */}
                                <div>
                                    <label className="mb-2 block text-xs font-bold text-slate-700 dark:text-slate-300">
                                        Kelas Kata
                                    </label>
                                    <div className="grid grid-cols-3 gap-2 sm:grid-cols-5">
                                        {partsOfSpeech.map((k) => {
                                            const meta = PART_OF_SPEECH_META[k];
                                            const active = form.data.part_of_speech === k;
                                            return (
                                                <button
                                                    key={k}
                                                    type="button"
                                                    onClick={() => form.setData('part_of_speech', k)}
                                                    className={`inline-flex cursor-pointer items-center justify-center gap-1.5 rounded-xl border px-2.5 py-2 text-xs font-bold transition ${
                                                        active
                                                            ? 'border-[#1D54D6] bg-blue-50/90 text-[#1D54D6] dark:border-sky-400 dark:bg-sky-950/60 dark:text-sky-300'
                                                            : 'border-slate-200 text-slate-600 hover:bg-slate-50 dark:border-slate-700 dark:text-slate-400 dark:hover:bg-slate-800'
                                                    }`}
                                                >
                                                    <span className={`h-1.5 w-1.5 rounded-full ${meta.dotClass}`} />
                                                    <span>{meta.label}</span>
                                                </button>
                                            );
                                        })}
                                    </div>
                                </div>

                                <div>
                                    <label className="mb-1.5 block text-xs font-bold text-slate-700 dark:text-slate-300">
                                        Topik Tematik (opsional)
                                    </label>
                                    <select
                                        value={form.data.topic}
                                        onChange={(e) => form.setData('topic', e.target.value)}
                                        className="w-full rounded-xl border border-slate-200 bg-slate-50/80 px-3.5 py-2.5 text-sm outline-none transition focus:border-[#1D54D6] focus:bg-white focus:ring-4 focus:ring-blue-500/10 dark:border-slate-700 dark:bg-slate-800/80 dark:text-white dark:focus:bg-slate-900"
                                    >
                                        <option value="">Umum (tanpa topik khusus)</option>
                                        {topicGroups.map((group) => (
                                            <optgroup key={group.section} label={group.label}>
                                                {group.items.map((item) => (
                                                    <option key={item.id} value={item.id}>
                                                        {item.title} — {item.subtitle}
                                                    </option>
                                                ))}
                                            </optgroup>
                                        ))}
                                    </select>
                                    {form.errors.topic && (
                                        <p className="mt-1 text-xs font-semibold text-rose-600">{form.errors.topic}</p>
                                    )}
                                </div>

                                <div className="grid gap-4 sm:grid-cols-2">
                                    <div>
                                        <label className="mb-1.5 block text-xs font-bold text-slate-700 dark:text-slate-300">
                                            Kata Inggris *
                                        </label>
                                        <input
                                            type="text"
                                            value={form.data.english_term}
                                            onChange={(e) => form.setData('english_term', e.target.value)}
                                            placeholder="Mis. resilient"
                                            required
                                            className="w-full rounded-xl border border-slate-200 bg-slate-50/80 px-3.5 py-2.5 text-sm outline-none transition focus:border-[#1D54D6] focus:bg-white focus:ring-4 focus:ring-blue-500/10 dark:border-slate-700 dark:bg-slate-800/80 dark:text-white dark:focus:bg-slate-900"
                                        />
                                        {form.errors.english_term && (
                                            <p className="mt-1 text-xs font-semibold text-rose-600">
                                                {form.errors.english_term}
                                            </p>
                                        )}
                                    </div>

                                    <div>
                                        <label className="mb-1.5 block text-xs font-bold text-slate-700 dark:text-slate-300">
                                            Fonetik IPA (opsional)
                                        </label>
                                        <input
                                            type="text"
                                            value={form.data.phonetic}
                                            onChange={(e) => form.setData('phonetic', e.target.value)}
                                            placeholder="/rɪˈzɪliənt/"
                                            className="w-full rounded-xl border border-slate-200 bg-slate-50/80 px-3.5 py-2.5 font-mono text-sm outline-none transition focus:border-[#1D54D6] focus:bg-white focus:ring-4 focus:ring-blue-500/10 dark:border-slate-700 dark:bg-slate-800/80 dark:text-white dark:focus:bg-slate-900"
                                        />
                                    </div>
                                </div>

                                <div>
                                    <label className="mb-1.5 block text-xs font-bold text-slate-700 dark:text-slate-300">
                                        Arti Bahasa Indonesia *
                                    </label>
                                    <input
                                        type="text"
                                        value={form.data.indonesian_meaning}
                                        onChange={(e) => form.setData('indonesian_meaning', e.target.value)}
                                        placeholder="tangguh, cepat bangkit dari kesulitan"
                                        required
                                        className="w-full rounded-xl border border-slate-200 bg-slate-50/80 px-3.5 py-2.5 text-sm outline-none transition focus:border-[#1D54D6] focus:bg-white focus:ring-4 focus:ring-blue-500/10 dark:border-slate-700 dark:bg-slate-800/80 dark:text-white dark:focus:bg-slate-900"
                                    />
                                    {form.errors.indonesian_meaning && (
                                        <p className="mt-1 text-xs font-semibold text-rose-600">
                                            {form.errors.indonesian_meaning}
                                        </p>
                                    )}
                                </div>

                                <div className="flex justify-end gap-2.5 border-t border-slate-100 pt-4 dark:border-slate-800">
                                    <button
                                        type="button"
                                        onClick={() => setModalOpen(false)}
                                        className="cursor-pointer rounded-xl border border-slate-200 px-4 py-2.5 text-sm font-bold text-slate-600 transition hover:bg-slate-50 dark:border-slate-700 dark:text-slate-300 dark:hover:bg-slate-800"
                                    >
                                        Batal
                                    </button>
                                    <button
                                        type="submit"
                                        disabled={form.processing}
                                        className="cursor-pointer rounded-xl bg-[#10B981] px-5 py-2.5 text-sm font-bold text-white shadow-[0_6px_18px_-6px_rgba(16,185,129,0.55)] transition hover:bg-[#059669] disabled:opacity-60"
                                    >
                                        {form.processing ? 'Menyimpan...' : 'Simpan Kosakata'}
                                    </button>
                                </div>
                            </form>
                        </div>
                    </div>
                )}
            </AdminLayout>
        </>
    );
}
