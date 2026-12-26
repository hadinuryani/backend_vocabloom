import { Head, Link } from '@inertiajs/react';

interface Props {
    error: {
        status: number;
        message: string;
    };
}

export default function Error({ error }: Props) {
    return (
        <>
            <Head title={`${error.status} — Vocabloom`} />
            <div className="flex min-h-screen items-center justify-center bg-[#F6F8FC] px-6 text-slate-900 dark:bg-[#090E1A] dark:text-slate-100">
                <main className="w-full max-w-md rounded-3xl border border-slate-200/80 bg-white p-8 text-center shadow-[0_12px_32px_-12px_rgba(15,23,42,0.08)] dark:border-slate-800 dark:bg-[#0F172A]">
                    <div className="text-5xl font-extrabold tracking-tight tabular-nums text-[#1D54D6] dark:text-sky-400">
                        {error.status}
                    </div>
                    <p className="mt-3 text-sm font-semibold text-slate-600 dark:text-slate-300">{error.message}</p>
                    <div className="mt-6">
                        <Link
                            href="/admin"
                            className="inline-flex items-center justify-center rounded-xl bg-[#1D54D6] px-5 py-2.5 text-sm font-bold text-white transition hover:bg-[#1744B3]"
                        >
                            Kembali ke Dashboard
                        </Link>
                    </div>
                </main>
            </div>
        </>
    );
}
