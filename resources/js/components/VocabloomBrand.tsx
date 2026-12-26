interface Props {
    compact?: boolean;
}

export function VocabloomBrand({ compact = false }: Props) {
    return (
        <div className="flex items-center gap-3">
            <img
                src="/vocabloom_icon.png"
                alt="Vocabloom"
                className={`${compact ? 'h-8 w-8 rounded-xl' : 'h-10 w-10 rounded-xl'} shrink-0 shadow-[0_2px_10px_-2px_rgba(29,84,214,0.28)]`}
            />
            <div className="leading-none">
                <div className="text-[17px] font-extrabold tracking-tight">
                    <span className="text-[#1D54D6] dark:text-sky-400">Vocab</span>
                    <span className="text-[#10B981] dark:text-emerald-400">loom</span>
                </div>
                <div className="mt-1 text-[11px] font-semibold tracking-wide text-slate-400 uppercase dark:text-slate-500">
                    Admin Console
                </div>
            </div>
        </div>
    );
}
