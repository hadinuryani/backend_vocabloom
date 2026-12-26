interface IconProps {
    className?: string;
}

export function DashboardIcon({ className = 'h-4 w-4' }: IconProps) {
    return (
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth={1.85} className={className}>
            <rect x="3" y="3" width="8" height="8" rx="2" />
            <rect x="13" y="3" width="8" height="5" rx="2" />
            <rect x="13" y="10" width="8" height="11" rx="2" />
            <rect x="3" y="13" width="8" height="8" rx="2" />
        </svg>
    );
}

export function BookIcon({ className = 'h-4 w-4' }: IconProps) {
    return (
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth={1.85} className={className}>
            <path strokeLinecap="round" strokeLinejoin="round" d="M4 19.5A2.5 2.5 0 0 1 6.5 17H20" />
            <path
                strokeLinecap="round"
                strokeLinejoin="round"
                d="M6.5 2H20v20H6.5A2.5 2.5 0 0 1 4 19.5v-15A2.5 2.5 0 0 1 6.5 2z"
            />
        </svg>
    );
}

export function UsersIcon({ className = 'h-4 w-4' }: IconProps) {
    return (
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth={1.85} className={className}>
            <path strokeLinecap="round" strokeLinejoin="round" d="M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2" />
            <circle cx="9" cy="7" r="4" />
            <path strokeLinecap="round" strokeLinejoin="round" d="M22 21v-2a4 4 0 0 0-3-3.87" />
            <path strokeLinecap="round" strokeLinejoin="round" d="M16 3.13a4 4 0 0 1 0 7.75" />
        </svg>
    );
}

export function LayersIcon({ className = 'h-4 w-4' }: IconProps) {
    return (
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth={1.85} className={className}>
            <path strokeLinecap="round" strokeLinejoin="round" d="m12 2 9 4.5-9 4.5-9-4.5L12 2Z" />
            <path strokeLinecap="round" strokeLinejoin="round" d="m3 12 9 4.5 9-4.5" />
            <path strokeLinecap="round" strokeLinejoin="round" d="m3 17.5 9 4.5 9-4.5" />
        </svg>
    );
}

export function TrendingUpIcon({ className = 'h-4 w-4' }: IconProps) {
    return (
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth={1.85} className={className}>
            <path strokeLinecap="round" strokeLinejoin="round" d="m22 7-8.5 8.5-5-5L2 17" />
            <path strokeLinecap="round" strokeLinejoin="round" d="M16 7h6v6" />
        </svg>
    );
}

export function FlameIcon({ className = 'h-4 w-4' }: IconProps) {
    return (
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth={1.85} className={className}>
            <path
                strokeLinecap="round"
                strokeLinejoin="round"
                d="M12 2s4 4.5 4 9a4 4 0 1 1-8 0c0-1.6.6-3.1 1.5-4.3 0 0 .5 2.3 2.5 2.3 0 0-1-3.5 0-7Z"
            />
            <path
                strokeLinecap="round"
                strokeLinejoin="round"
                d="M8.5 14.5A3.5 3.5 0 0 0 12 18a3.5 3.5 0 0 0 3.5-3.5"
            />
        </svg>
    );
}

export function PlusIcon({ className = 'h-4 w-4' }: IconProps) {
    return (
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth={2.2} className={className}>
            <path strokeLinecap="round" strokeLinejoin="round" d="M12 5v14M5 12h14" />
        </svg>
    );
}

export function SearchIcon({ className = 'h-4 w-4' }: IconProps) {
    return (
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth={1.9} className={className}>
            <circle cx="11" cy="11" r="7" />
            <path strokeLinecap="round" strokeLinejoin="round" d="m20 20-3.5-3.5" />
        </svg>
    );
}

export function PencilIcon({ className = 'h-4 w-4' }: IconProps) {
    return (
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth={1.85} className={className}>
            <path strokeLinecap="round" strokeLinejoin="round" d="M17 3a2.85 2.85 0 1 1 4 4L7.5 20.5 2 22l1.5-5.5Z" />
        </svg>
    );
}

export function TrashIcon({ className = 'h-4 w-4' }: IconProps) {
    return (
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth={1.85} className={className}>
            <path strokeLinecap="round" strokeLinejoin="round" d="M3 6h18" />
            <path strokeLinecap="round" strokeLinejoin="round" d="M8 6V4a1 1 0 0 1 1-1h6a1 1 0 0 1 1 1v2" />
            <path strokeLinecap="round" strokeLinejoin="round" d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6" />
        </svg>
    );
}

export function SunIcon({ className = 'h-4 w-4' }: IconProps) {
    return (
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth={1.9} className={className}>
            <circle cx="12" cy="12" r="4" />
            <path
                strokeLinecap="round"
                d="M12 2v2M12 20v2M4.93 4.93l1.41 1.41M17.66 17.66l1.41 1.41M2 12h2M20 12h2M6.34 17.66l-1.41 1.41M19.07 4.93l-1.41 1.41"
            />
        </svg>
    );
}

export function MoonIcon({ className = 'h-4 w-4' }: IconProps) {
    return (
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth={1.9} className={className}>
            <path strokeLinecap="round" strokeLinejoin="round" d="M12 3a6 6 0 0 0 9 9 9 9 0 1 1-9-9Z" />
        </svg>
    );
}

export function LogOutIcon({ className = 'h-4 w-4' }: IconProps) {
    return (
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth={1.9} className={className}>
            <path strokeLinecap="round" strokeLinejoin="round" d="M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4" />
            <path strokeLinecap="round" strokeLinejoin="round" d="m16 17 5-5-5-5" />
            <path strokeLinecap="round" strokeLinejoin="round" d="M21 12H9" />
        </svg>
    );
}

export function ArrowRightIcon({ className = 'h-4 w-4' }: IconProps) {
    return (
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth={2} className={className}>
            <path strokeLinecap="round" strokeLinejoin="round" d="M5 12h14m-6-6 6 6-6 6" />
        </svg>
    );
}

export function CheckCircleIcon({ className = 'h-4 w-4' }: IconProps) {
    return (
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth={1.9} className={className}>
            <circle cx="12" cy="12" r="9" />
            <path strokeLinecap="round" strokeLinejoin="round" d="m8.5 12.5 2.5 2.5 4.5-5" />
        </svg>
    );
}

export function XIcon({ className = 'h-4 w-4' }: IconProps) {
    return (
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth={2} className={className}>
            <path strokeLinecap="round" strokeLinejoin="round" d="M18 6 6 18M6 6l12 12" />
        </svg>
    );
}

export function EyeIcon({ className = 'h-4 w-4' }: IconProps) {
    return (
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth={1.85} className={className}>
            <path strokeLinecap="round" strokeLinejoin="round" d="M2 12s3.6-7 10-7 10 7 10 7-3.6 7-10 7-10-7-10-7Z" />
            <circle cx="12" cy="12" r="3" />
        </svg>
    );
}

export function EyeOffIcon({ className = 'h-4 w-4' }: IconProps) {
    return (
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth={1.85} className={className}>
            <path strokeLinecap="round" strokeLinejoin="round" d="m3 3 18 18" />
            <path
                strokeLinecap="round"
                strokeLinejoin="round"
                d="M10.58 10.58a2 2 0 0 0 2.83 2.83M9.88 4.24A10.94 10.94 0 0 1 12 4c6.4 0 10 8 10 8a18.5 18.5 0 0 1-3.17 4.46M6.61 6.61A18.3 18.3 0 0 0 2 12s3.6 7 10 7c1.61 0 3.09-.38 4.41-1.01"
            />
        </svg>
    );
}
