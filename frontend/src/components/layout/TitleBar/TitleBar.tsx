import { useEffect, useRef, useState, type RefObject } from 'react';

import { Icon } from '../../ui/Icon';
import { useClickOutside } from '../../../hooks/useClickOutside';
import { useLanguage } from '../../../hooks/useLanguage';
import { useAppInfo } from '../../../hooks/useAppInfo';

import {
  Quit,
  WindowIsMaximised,
  WindowMinimise,
  WindowToggleMaximise,
} from '../../../../wailsjs/runtime/runtime';

import '../../ui/IconButton.css';
import './TitleBar.css';

interface MenuItem {
  label?: string;
  hint?: string;
  icon?: string;
  separator?: boolean;
  disabled?: boolean;
  onClick?: () => void;
}

interface TitleBarProps {
  leftOpen: boolean;
  rightOpen: boolean;
  showWorkspaceControls: boolean;

  onToggleLeft: () => void;
  onToggleRight: () => void;
  onNewChart: () => void;
  onGoHome: () => void;
  onOpenSettings: () => void;
  onOpenAbout: () => void;
}

export default function TitleBar({
  leftOpen,
  rightOpen,
  showWorkspaceControls,
  onToggleLeft,
  onToggleRight,
  onNewChart,
  onGoHome,
  onOpenSettings,
  onOpenAbout,
}: TitleBarProps) {
  const { t } = useLanguage();
  const appInfo = useAppInfo();
  const [open, setOpen] = useState<string | null>(null);
  const [maximized, setMaximized] = useState(false);

  const ref = useRef<HTMLDivElement>(null);

  useClickOutside(
    ref as RefObject<HTMLElement>,
    () => setOpen(null),
    open !== null,
  );

  useEffect(() => {
    WindowIsMaximised()
      .then(setMaximized)
      .catch(() => {});
  }, []);

  function toggleMaximize() {
    WindowToggleMaximise();
    setMaximized((value) => !value);
  }

  const menus: Record<string, MenuItem[]> = {
    [t('file')]: [
      {
        label: t('newHorary'),
        hint: 'Ctrl N',
        icon: 'plus',
        onClick: onNewChart,
      },
      { separator: true },
      {
        label: t('settings'),
        icon: 'settings',
        onClick: onOpenSettings,
      },
    ],

    [t('help')]: [
      {
        label: t('aboutProject'),
        icon: 'info',
        onClick: onOpenAbout,
      },
    ],
  };

  return (
    <header className="titlebar" ref={ref}>
      <button
        type="button"
        className="titlebar__brand"
        onClick={onGoHome}
        title={t('goHome')}
      >
        <span className="brand-mark" aria-hidden="true">
          <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 512 512" width="18" height="18" fill="none">
            <defs>
              <linearGradient id="ring" x1="100" y1="390" x2="410" y2="110" gradientUnits="userSpaceOnUse">
                <stop offset="0" stop-color="#5653C9"/>
                <stop offset="0.55" stop-color="#7772EA"/>
                <stop offset="1" stop-color="#A49CFF"/>
              </linearGradient>
              <linearGradient id="orbit" x1="150" y1="330" x2="360" y2="165" gradientUnits="userSpaceOnUse">
                <stop offset="0" stop-color="#8580EE"/>
                <stop offset="1" stop-color="#B2ACFF"/>
              </linearGradient>
              <linearGradient id="star" x1="226" y1="220" x2="288" y2="292" gradientUnits="userSpaceOnUse">
                <stop offset="0" stop-color="#F4D58A"/>
                <stop offset="1" stop-color="#D9A94F"/>
              </linearGradient>
            </defs>

            <circle
              cx="256" cy="256" r="174"
              stroke="url(#ring)"
              stroke-width="15"
              stroke-linecap="round"
              stroke-dasharray="500 42 500 42"
              transform="rotate(-42 256 256)"
            />

            <ellipse
              cx="256" cy="256" rx="119" ry="67"
              transform="rotate(-38 256 256)"
              stroke="url(#orbit)"
              stroke-width="8"
              stroke-linecap="round"
            />

            <path
              d="M256 205
                 C263 237 275 249 307 256
                 C275 263 263 275 256 307
                 C249 275 237 263 205 256
                 C237 249 249 237 256 205Z"
              fill="url(#star)"
            />

            <circle cx="350" cy="187" r="15" fill="#7772EA" stroke="#F7F5FF" stroke-width="7"/>

            <circle cx="160" cy="324" r="6" fill="#DDB45F"/>
          </svg>
        </span>

        <span className="brand-name">{appInfo?.name ?? ''}</span>
      </button>

      <nav className="menubar" aria-label={t('mainMenu')}>
        {Object.entries(menus).map(([name, items]) => (
          <div className="menu" key={name}>
            <button
              type="button"
              className={
                'menu__btn' + (open === name ? ' is-open' : '')
              }
              onClick={() =>
                setOpen(open === name ? null : name)
              }
              onMouseEnter={() => open && setOpen(name)}
            >
              {name}
            </button>

            {open === name && (
              <div className="menu__drop" role="menu">
                {items.map((item, index) =>
                  item.separator ? (
                    <div className="menu__sep" key={index} />
                  ) : (
                    <button
                      type="button"
                      role="menuitem"
                      key={item.label}
                      className="menu__item"
                      disabled={item.disabled}
                      onClick={() => {
                        setOpen(null);
                        item.onClick?.();
                      }}
                    >
                      <span className="menu__icon">
                        {item.icon && (
                          <Icon name={item.icon} size={15} />
                        )}
                      </span>

                      <span className="menu__label">
                        {item.label}
                      </span>

                      {item.hint && (
                        <kbd className="menu__hint">
                          {item.hint}
                        </kbd>
                      )}
                    </button>
                  ),
                )}
              </div>
            )}
          </div>
        ))}
      </nav>

      <div className="titlebar__drag" />

      <div className="titlebar__tools">
        {showWorkspaceControls && (
          <>
            <button
              type="button"
              className={'icon-btn' + (leftOpen ? ' is-on' : '')}
              onClick={onToggleLeft}
              title={t('chartList')}
            >
              <Icon name="sidebarL" />
            </button>

            <button
              type="button"
              className={'icon-btn' + (rightOpen ? ' is-on' : '')}
              onClick={onToggleRight}
              title={t('sidePanel')}
            >
              <Icon name="sidebarR" />
            </button>
          </>
        )}
      </div>

      <div className="winctl">
        <button
          type="button"
          className="winctl__btn"
          aria-label={t('minimize')}
          onClick={WindowMinimise}
        >
          <Icon name="minimize" size={14} />
        </button>

        <button
          type="button"
          className="winctl__btn"
          aria-label={
            maximized ? t('restore') : t('maximize')
          }
          onClick={toggleMaximize}
        >
          <Icon
            name={maximized ? 'restore' : 'maximize'}
            size={14}
          />
        </button>

        <button
          type="button"
          className="winctl__btn winctl__btn--close"
          aria-label={t('close')}
          onClick={Quit}
        >
          <Icon name="close" size={14} />
        </button>
      </div>
    </header>
  );
}
