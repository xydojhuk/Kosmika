import type { ReactNode } from 'react';

const paths: Record<string, ReactNode> = {
  plus: <path d="M8 3v10M3 8h10" />,
  search: <><circle cx="7" cy="7" r="4.2" /><path d="M10.2 10.2 13.5 13.5" /></>,
  chart: <><circle cx="8" cy="8" r="5.6" /><circle cx="8" cy="8" r="2.4" /><path d="M8 2.4v3.2M8 10.4v3.2M2.4 8h3.2M10.4 8h3.2" /></>,
  star: <path d="m8 2.2 1.8 3.7 4 .6-2.9 2.8.7 4L8 11.4 4.4 13.3l.7-4L2.2 6.5l4-.6z" />,
  clock: <><circle cx="8" cy="8" r="5.6" /><path d="M8 4.8V8l2.2 1.4" /></>,
  folder: <path d="M2.4 4.6c0-.7.5-1.2 1.2-1.2h2.5l1.4 1.5h4.9c.7 0 1.2.5 1.2 1.2v5c0 .7-.5 1.2-1.2 1.2H3.6c-.7 0-1.2-.5-1.2-1.2z" />,
  settings: <><circle cx="8" cy="8" r="2.1" /><path d="M8 2v1.6M8 12.4V14M2 8h1.6M12.4 8H14M3.8 3.8l1.1 1.1M11.1 11.1l1.1 1.1M12.2 3.8l-1.1 1.1M4.9 11.1l-1.1 1.1" /></>,
  sidebarL: <><rect x="2.4" y="3" width="11.2" height="10" rx="1.6" /><path d="M6.2 3v10" /></>,
  sidebarR: <><rect x="2.4" y="3" width="11.2" height="10" rx="1.6" /><path d="M9.8 3v10" /></>,
  chevron: <path d="m6 4 4 4-4 4" />,
  chevronDown: <path d="m4 6 4 4 4-4" />,
  more: <><circle cx="3.6" cy="8" r=".6" /><circle cx="8" cy="8" r=".6" /><circle cx="12.4" cy="8" r=".6" /></>,
  download: <path d="M8 2.6v7.2M4.9 7 8 10.1 11.1 7M3 13h10" />,
  upload: <path d="M8 10.2V3M4.9 5.8 8 2.7l3.1 3.1M3 13h10" />,
  info: <><circle cx="8" cy="8" r="5.6" /><path d="M8 7.3v3.4M8 5.2v.1" /></>,
  calendar: <><rect x="2.6" y="3.4" width="10.8" height="9.8" rx="1.6" /><path d="M2.6 6.6h10.8M5.6 2.2v2.4M10.4 2.2v2.4" /></>,
  pin: <path d="M8 14s4.4-3.9 4.4-7.3A4.4 4.4 0 0 0 3.6 6.7C3.6 10.1 8 14 8 14z M8 7.8v.1" />,
  house: <path d="M2.6 7.6 8 3l5.4 4.6M4 6.8v6h8v-6" />,
  book: <path d="M3 3.4c0-.5.4-.9.9-.9h8.2v10H4a1 1 0 0 0-1 1zM3 13.5V3.4" />,
  note: <path d="M4 2.6h6l2.4 2.4v8.4H4zM9.8 2.6V5h2.6M6 8h4M6 10.4h4" />,
  trash: <path d="M3.4 4.6h9.2M6.4 4.6V3h3.2v1.6M4.6 4.6l.5 8.4h5.8l.5-8.4" />,
  close: <path d="m4 4 8 8M12 4l-8 8" />,
  minimize: <path d="M3.5 8h9" />,
  maximize: <rect x="3.6" y="3.6" width="8.8" height="8.8" rx="1" />,
  restore: (<><rect x="5.2" y="2.8" width="8" height="8" rx="1" /><path d="M10.8 5.2H3v8h8V5.2" /></>),
  check: <path d="m3.6 8.4 2.9 2.9 5.9-6.2" />,
  link: <path d="M6.8 9.2a2.6 2.6 0 0 0 3.7 0l2-2a2.6 2.6 0 0 0-3.7-3.7l-.6.6M9.2 6.8a2.6 2.6 0 0 0-3.7 0l-2 2a2.6 2.6 0 0 0 3.7 3.7l.6-.6" />,
  moon: <path d="M12.8 9.6A5.4 5.4 0 0 1 6.4 3.2a5.4 5.4 0 1 0 6.4 6.4z" />,
  palette: <><path d="M8 2.4a5.6 5.6 0 1 0 0 11.2c.9 0 1.3-.7 1-1.4-.3-.7 0-1.4.8-1.4h1.2a2.4 2.4 0 0 0 2.4-2.4A5.6 5.6 0 0 0 8 2.4z" /><path d="M5 7.6v.1M7.4 5.4v.1M10.2 6.2v.1" /></>,
  globe: <><circle cx="8" cy="8" r="5.6" /><path d="M2.4 8h11.2M8 2.4c1.6 1.6 2.4 3.5 2.4 5.6S9.6 12 8 13.6C6.4 12 5.6 10.1 5.6 8S6.4 4 8 2.4z" /></>,
  file: (<path d="M4 2.5h5l3 3v8H4z M9 2.5v3h3 M6 8h4 M6 10.5h4" />),
};

interface IconProps {
  name: keyof typeof paths | string;
  size?: number;
  className?: string;
}

export function Icon({ name, size = 16, className }: IconProps) {
  return (
    <svg
      className={className}
      width={size}
      height={size}
      viewBox="0 0 16 16"
      fill="none"
      stroke="currentColor"
      strokeWidth={1.3}
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      {paths[name]}
    </svg>
  );
}
