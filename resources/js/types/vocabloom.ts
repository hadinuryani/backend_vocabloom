export type PartOfSpeech = 'verb' | 'noun' | 'adjective' | 'adverb' | 'idiom';

export const PART_OF_SPEECH_META: Record<
    PartOfSpeech,
    {
        label: string;
        indonesian: string;
        dotClass: string;
        barClass: string;
        textClass: string;
    }
> = {
    verb: {
        label: 'Verb',
        indonesian: 'Kata Kerja',
        dotClass: 'bg-[#1D54D6]',
        barClass: 'bg-linear-to-r from-[#1D54D6] to-[#3B82F6]',
        textClass: 'text-[#1D54D6] dark:text-sky-400',
    },
    noun: {
        label: 'Noun',
        indonesian: 'Kata Benda',
        dotClass: 'bg-[#0EA5E9]',
        barClass: 'bg-linear-to-r from-[#0284C7] to-[#38BDF8]',
        textClass: 'text-sky-600 dark:text-sky-300',
    },
    adjective: {
        label: 'Adjective',
        indonesian: 'Kata Sifat',
        dotClass: 'bg-[#10B981]',
        barClass: 'bg-linear-to-r from-[#059669] to-[#34D399]',
        textClass: 'text-emerald-600 dark:text-emerald-400',
    },
    adverb: {
        label: 'Adverb',
        indonesian: 'Kata Keterangan',
        dotClass: 'bg-[#1E40AF]',
        barClass: 'bg-linear-to-r from-[#1E3A8A] to-[#2563EB]',
        textClass: 'text-blue-800 dark:text-blue-300',
    },
    idiom: {
        label: 'Idiom',
        indonesian: 'Ungkapan & Frasa',
        dotClass: 'bg-[#0D9488]',
        barClass: 'bg-linear-to-r from-[#0F766E] to-[#14B8A6]',
        textClass: 'text-teal-600 dark:text-teal-400',
    },
};

export const STUDY_DIRECTION_LABEL: Record<VocabUser['study_direction'], string> = {
    en_to_id: 'EN → ID',
    id_to_en: 'ID → EN',
    mixed: 'Campuran',
};

export interface VocabUser {
    id: number;
    name: string;
    email: string;
    is_admin: boolean;
    study_direction: 'en_to_id' | 'id_to_en' | 'mixed';
    daily_new_limit: number;
    daily_review_limit: number;
    current_streak: number;
    longest_streak: number;
    progresses_count?: number;
    created_at: string;
}

export interface TopicOption {
    id: string;
    section: string;
    section_title: string;
    title: string;
    subtitle: string;
    part_of_speech_key?: string;
}

export interface VocabCard {
    id: number;
    english_term: string;
    indonesian_meaning: string;
    phonetic: string | null;
    part_of_speech: PartOfSpeech;
    topic: string | null;
    created_at: string;
}

export interface PaginationLink {
    url: string | null;
    label: string;
    page: number | null;
    active: boolean;
}

export interface Paginator<T> {
    current_page: number;
    data: T[];
    from: number;
    last_page: number;
    links: PaginationLink[];
    next_page_url: string | null;
    prev_page_url: string | null;
    per_page: number;
    to: number;
    total: number;
}

export interface SharedAuthProps {
    user: VocabUser | null;
}
