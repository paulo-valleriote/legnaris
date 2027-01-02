export interface IconProps {
  className?: string;
  size?: string;
}

const BASE = {
  viewBox: '0 0 24 24',
  fill: 'none',
  stroke: 'currentColor',
  strokeWidth: 1.6,
  strokeLinecap: 'round' as const,
  strokeLinejoin: 'round' as const,
  'aria-hidden': true,
  focusable: false,
};

function dimensions(size: string | undefined): { width: string; height: string } {
  const value = size ?? '1em';
  return { width: value, height: value };
}

export function ChevronRightIcon({ className, size }: IconProps) {
  return (
    <svg className={className} {...BASE} {...dimensions(size)}>
      <path d="m9 6 6 6-6 6" />
    </svg>
  );
}

export function ChevronLeftIcon({ className, size }: IconProps) {
  return (
    <svg className={className} {...BASE} {...dimensions(size)}>
      <path d="m15 6-6 6 6 6" />
    </svg>
  );
}

export const BackIcon = ChevronLeftIcon;

export function ChevronDownIcon({ className, size }: IconProps) {
  return (
    <svg className={className} {...BASE} {...dimensions(size)}>
      <path d="m6 9 6 6 6-6" />
    </svg>
  );
}

export function ArrowDownIcon({ className, size }: IconProps) {
  return (
    <svg className={className} {...BASE} {...dimensions(size)}>
      <path d="M12 5v14M6 13l6 6 6-6" />
    </svg>
  );
}

export function MinusIcon({ className, size }: IconProps) {
  return (
    <svg className={className} {...BASE} {...dimensions(size)}>
      <path d="M5 12h14" />
    </svg>
  );
}

export function PencilIcon({ className, size }: IconProps) {
  return (
    <svg className={className} {...BASE} {...dimensions(size)}>
      <path d="M15.5 4.5 19.5 8.5 9 19H5v-4z" />
      <path d="M13 7l4 4" />
    </svg>
  );
}

export function CloseIcon({ className, size }: IconProps) {
  return (
    <svg className={className} {...BASE} {...dimensions(size)}>
      <path d="M6 6l12 12" />
      <path d="M18 6 6 18" />
    </svg>
  );
}

export function PlusIcon({ className, size }: IconProps) {
  return (
    <svg className={className} {...BASE} {...dimensions(size)}>
      <path d="M12 5v14" />
      <path d="M5 12h14" />
    </svg>
  );
}

export function ArrowRightIcon({ className, size }: IconProps) {
  return (
    <svg className={className} {...BASE} {...dimensions(size)}>
      <path d="M5 12h14" />
      <path d="m13 6 6 6-6 6" />
    </svg>
  );
}

export const OpenIcon = ArrowRightIcon;

export function CheckIcon({ className, size }: IconProps) {
  return (
    <svg className={className} {...BASE} {...dimensions(size)}>
      <path d="m5 12 4 4L19 6" />
    </svg>
  );
}

export function DiceIcon({ className, size }: IconProps) {
  return (
    <svg className={className} {...BASE} {...dimensions(size)}>
      <rect x="4" y="4" width="16" height="16" rx="3" />
      <circle cx="9" cy="9" r="1" fill="currentColor" stroke="none" />
      <circle cx="15" cy="15" r="1" fill="currentColor" stroke="none" />
      <circle cx="12" cy="12" r="1" fill="currentColor" stroke="none" />
    </svg>
  );
}

export function ChatIcon({ className, size }: IconProps) {
  return (
    <svg className={className} {...BASE} {...dimensions(size)}>
      <path d="M4 5h16v10H9l-5 4v-4H4V5Z" />
    </svg>
  );
}

export function TrashIcon({ className, size }: IconProps) {
  return (
    <svg className={className} {...BASE} {...dimensions(size)}>
      <path d="M4 7h16M9 7V4h6v3M6 7l1 13h10l1-13M10 11v5M14 11v5" />
    </svg>
  );
}

export function MoreIcon({ className, size }: IconProps) {
  return (
    <svg
      className={className}
      width={size ?? 20}
      height={size ?? 20}
      viewBox="0 0 20 20"
      fill="currentColor"
      aria-hidden="true"
      focusable="false"
    >
      <circle cx="4" cy="10" r="1.6" />
      <circle cx="10" cy="10" r="1.6" />
      <circle cx="16" cy="10" r="1.6" />
    </svg>
  );
}

export function SettingsIcon({ className, size }: IconProps) {
  return (
    <svg className={className} {...BASE} {...dimensions(size)}>
      <circle cx="12" cy="12" r="3" />
      <path d="M19.4 15a1.7 1.7 0 0 0 .3 1.8l.1.1a2 2 0 1 1-2.8 2.8l-.1-.1a1.7 1.7 0 0 0-1.8-.3 1.7 1.7 0 0 0-1 1.5V21a2 2 0 1 1-4 0v-.1a1.7 1.7 0 0 0-1-1.5 1.7 1.7 0 0 0-1.8.3l-.1.1a2 2 0 1 1-2.8-2.8l.1-.1a1.7 1.7 0 0 0 .3-1.8 1.7 1.7 0 0 0-1.5-1H3a2 2 0 1 1 0-4h.1a1.7 1.7 0 0 0 1.5-1 1.7 1.7 0 0 0-.3-1.8l-.1-.1a2 2 0 1 1 2.8-2.8l.1.1a1.7 1.7 0 0 0 1.8.3h.1a1.7 1.7 0 0 0 1-1.5V3a2 2 0 1 1 4 0v.1a1.7 1.7 0 0 0 1 1.5 1.7 1.7 0 0 0 1.8-.3l.1-.1a2 2 0 1 1 2.8 2.8l-.1.1a1.7 1.7 0 0 0-.3 1.8v.1a1.7 1.7 0 0 0 1.5 1H21a2 2 0 1 1 0 4h-.1a1.7 1.7 0 0 0-1.5 1z" />
    </svg>
  );
}

export function InfoIcon({ className, size }: IconProps) {
  return (
    <svg className={className} {...BASE} {...dimensions(size)}>
      <circle cx="12" cy="12" r="9" />
      <path d="M12 11v5" />
      <path d="M12 8h.01" />
    </svg>
  );
}
