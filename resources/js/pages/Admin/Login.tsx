import { Form, Head, Link } from '@inertiajs/react';
import { useState } from 'react';
import { ArrowRightIcon, EyeIcon, EyeOffIcon } from '../../components/AdminIcons';
import { VocabloomBrand } from '../../components/VocabloomBrand';

export default function Login() {
    const [showPassword, setShowPassword] = useState(false);

    return (
        <>
            <Head title="Masuk Admin — Vocabloom" />
            <div className="relative flex min-h-screen items-center justify-center overflow-hidden bg-[#F6F8FC] px-5 py-12 dark:bg-[#090E1A]">
                {/* Ambient Blue & Emerald Glow */}
                <div
                    aria-hidden="true"
                    className="pointer-events-none absolute -top-36 left-1/2 h-[420px] w-[720px] -translate-x-1/2 rounded-full bg-linear-to-r from-[#1D54D6]/14 via-sky-400/10 to-[#10B981]/14 blur-3xl"
                />

                <div className="relative w-full max-w-[440px]">
                    <div className="overflow-hidden rounded-3xl border border-slate-200/80 bg-white p-8 shadow-[0_2px_8px_rgba(15,23,42,0.04),0_20px_48px_-16px_rgba(15,23,42,0.1)] sm:p-9 dark:border-slate-800/80 dark:bg-[#0F172A]">
                        <div className="mb-7">
                            <VocabloomBrand />
                            <h1 className="mt-6 text-2xl font-extrabold tracking-tight text-slate-900 dark:text-white">
                                Selamat datang kembali
                            </h1>
                            <p className="mt-1 text-sm text-slate-500 dark:text-slate-400">
                                Masuk untuk mengelola kosakata &amp; memantau pembelajar Vocabloom.
                            </p>
                        </div>

                        <Form action="/login" method="post" className="space-y-4">
                            {({ errors, processing }) => (
                                <>
                                    <div>
                                        <label
                                            htmlFor="email"
                                            className="mb-1.5 block text-xs font-bold text-slate-700 dark:text-slate-300"
                                        >
                                            Email Administrator
                                        </label>
                                        <input
                                            id="email"
                                            type="email"
                                            name="email"
                                            defaultValue="admin@vocabloom.app"
                                            required
                                            autoFocus
                                            className="w-full rounded-xl border border-slate-200 bg-slate-50/80 px-4 py-3 text-sm text-slate-900 outline-none transition focus:border-[#1D54D6] focus:bg-white focus:ring-4 focus:ring-blue-500/10 dark:border-slate-700 dark:bg-slate-800/80 dark:text-white dark:focus:bg-slate-900"
                                        />
                                        {errors.email && (
                                            <p className="mt-1.5 text-xs font-semibold text-rose-600">{errors.email}</p>
                                        )}
                                    </div>

                                    <div>
                                        <label
                                            htmlFor="password"
                                            className="mb-1.5 block text-xs font-bold text-slate-700 dark:text-slate-300"
                                        >
                                            Kata Sandi
                                        </label>
                                        <div className="relative">
                                            <input
                                                id="password"
                                                type={showPassword ? 'text' : 'password'}
                                                name="password"
                                                defaultValue="password"
                                                required
                                                className="w-full rounded-xl border border-slate-200 bg-slate-50/80 py-3 pr-11 pl-4 text-sm text-slate-900 outline-none transition focus:border-[#1D54D6] focus:bg-white focus:ring-4 focus:ring-blue-500/10 dark:border-slate-700 dark:bg-slate-800/80 dark:text-white dark:focus:bg-slate-900"
                                            />
                                            <button
                                                type="button"
                                                onClick={() => setShowPassword((prev) => !prev)}
                                                aria-label={showPassword ? 'Sembunyikan sandi' : 'Lihat sandi'}
                                                className="absolute top-1/2 right-3 -translate-y-1/2 cursor-pointer rounded-lg p-1.5 text-slate-400 transition hover:text-slate-700 dark:hover:text-slate-200"
                                            >
                                                {showPassword ? (
                                                    <EyeOffIcon className="h-4 w-4" />
                                                ) : (
                                                    <EyeIcon className="h-4 w-4" />
                                                )}
                                            </button>
                                        </div>
                                        {errors.password && (
                                            <p className="mt-1.5 text-xs font-semibold text-rose-600">
                                                {errors.password}
                                            </p>
                                        )}
                                    </div>

                                    <label className="flex cursor-pointer items-center gap-2.5 pt-0.5 text-xs font-semibold text-slate-600 dark:text-slate-300">
                                        <input
                                            type="checkbox"
                                            name="remember"
                                            defaultChecked
                                            className="h-4 w-4 rounded border-slate-300 accent-[#1D54D6]"
                                        />
                                        <span>Tetap masuk di perangkat ini</span>
                                    </label>

                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="mt-2 inline-flex w-full cursor-pointer items-center justify-center gap-2 rounded-xl bg-[#1D54D6] px-4 py-3 text-sm font-extrabold text-white shadow-[0_8px_20px_-6px_rgba(29,84,214,0.55)] transition hover:bg-[#1744B3] disabled:opacity-60"
                                    >
                                        <span>{processing ? 'Memverifikasi...' : 'Masuk ke Dashboard'}</span>
                                        {!processing && <ArrowRightIcon className="h-4 w-4" />}
                                    </button>
                                </>
                            )}
                        </Form>

                        <div className="mt-7 flex items-center justify-between border-t border-slate-100 pt-5 text-xs text-slate-500 dark:border-slate-800 dark:text-slate-400">
                            <Link href="/" className="font-bold text-[#1D54D6] hover:underline dark:text-sky-400">
                                ← Halaman Server
                            </Link>
                            <span className="font-mono text-[11px]">admin@vocabloom.app</span>
                        </div>
                    </div>
                </div>
            </div>
        </>
    );
}
