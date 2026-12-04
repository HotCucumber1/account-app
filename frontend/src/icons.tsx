type IconProps = {
    size?: number
}

function svg(path: React.ReactNode) {
    return function Icon({size = 18}: IconProps) {
        return (
            <svg
                className="icon"
                width={size}
                height={size}
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                strokeWidth="1.8"
                strokeLinecap="round"
                strokeLinejoin="round"
                aria-hidden="true"
            >
                {path}
            </svg>
        )
    }
}

export const HomeIcon = svg(
    <>
        <path d="M3 10.5 12 3l9 7.5"/>
        <path d="M5 9.5V21h14V9.5"/>
    </>,
)

export const GroupsIcon = svg(
    <>
        <circle cx="9" cy="8" r="3.2"/>
        <path d="M2.5 20c.6-3.4 3.3-5.5 6.5-5.5s5.9 2.1 6.5 5.5"/>
        <path d="M16 5.4a3.2 3.2 0 0 1 0 5.2M18.5 14.9c1.9.8 3 2.4 3.3 4.6"/>
    </>,
)

export const RolesIcon = svg(
    <>
        <path d="M12 3 4 6v5.5c0 4.7 3.4 8 8 9.5 4.6-1.5 8-4.8 8-9.5V6Z"/>
        <path d="m8.8 12 2.2 2.2 4.2-4.4"/>
    </>,
)

export const UsersIcon = svg(
    <>
        <circle cx="12" cy="8" r="3.5"/>
        <path d="M5 20c.7-3.8 3.6-6 7-6s6.3 2.2 7 6"/>
    </>,
)

export const LogoutIcon = svg(
    <>
        <path d="M15 4h4v16h-4"/>
        <path d="M10 8l-4 4 4 4M6 12h10"/>
    </>,
)

export const KeyIcon = svg(
    <>
        <circle cx="8" cy="15" r="4"/>
        <path d="m10.8 12.2 8.2-8.2M17 6l2.5 2.5M14.5 8.5 17 11"/>
    </>,
)

export const FilmIcon = svg(
    <>
        <rect x="3" y="5" width="18" height="14" rx="2"/>
        <path d="M7 5v14M17 5v14"/>
        <path d="M3 9.5h4M3 14.5h4M17 9.5h4M17 14.5h4"/>
    </>,
)

export const CompassIcon = svg(
    <>
        <circle cx="12" cy="12" r="9"/>
        <path d="m15.5 8.5-2.3 5.2-5.2 2.3 2.3-5.2Z"/>
    </>,
)

export const DotsIcon = svg(
    <>
        <circle cx="12" cy="5" r="1.4"/>
        <circle cx="12" cy="12" r="1.4"/>
        <circle cx="12" cy="19" r="1.4"/>
    </>,
)

export const CloseIcon = svg(
    <>
        <path d="M6 6l12 12M18 6L6 18"/>
    </>,
)
