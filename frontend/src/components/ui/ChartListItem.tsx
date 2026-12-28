import { useId, useLayoutEffect, useMemo, useRef, useState, type FormEvent, type KeyboardEvent } from 'react';
import { useLanguage } from '../../hooks/useLanguage';
import { formatDate } from '../../lib/format';
import type { ChartListProps, ChartSummary } from '../../types/app';
import { Icon } from './Icon';

interface Props extends Omit<ChartListProps, 'charts' | 'onNewChart'> {
  chart: ChartSummary;
  active?: boolean;
}

type Action = 'rename' | 'delete';

interface DialogProps {
  action: Action;
  label: string;
  name: string;
  onClose: () => void;
  onConfirm: (name: string) => Promise<void>;
}

function ChartDialog({ action, label, name, onClose, onConfirm }: DialogProps) {
  const { t } = useLanguage();
  const dialog = useRef<HTMLDialogElement>(null);
  const input = useRef<HTMLInputElement>(null);
  const pending = useRef(false);
  const [value, setValue] = useState(name);
  const [busy, setBusy] = useState(false);
  const [failed, setFailed] = useState(false);
  const deleting = action === 'delete';
  const title = t(deleting ? 'confirmDeleteChart' : 'renameChart');
  const description = useId();

  useLayoutEffect(() => {
    const element = dialog.current!;
    element.showModal();
    input.current?.select();
    return () => {
      element.close();
      const row = element.closest('.chart-row');
      if (!deleting || !row) return;
      const neighbor = row.nextElementSibling ?? row.previousElementSibling;
      const panel = row.closest<HTMLElement>('[role=tabpanel]');
      queueMicrotask(() => {
        if (row.isConnected) return;
        const target = neighbor?.isConnected ? neighbor.querySelector<HTMLButtonElement>('.chart-actions') : null;
        (target ?? panel)?.focus();
      });
    };
  }, [deleting]);

  async function confirm(event: FormEvent) {
    event.preventDefault();
    if (pending.current || (!deleting && !value.trim())) return;
    pending.current = true;
    setBusy(true);
    setFailed(false);
    try {
      await onConfirm(value.trim());
      onClose();
    } catch {
      pending.current = false;
      setBusy(false);
      setFailed(true);
    }
  }

  return (
    <dialog
      className="chart-dialog"
      ref={dialog}
      aria-label={title}
      aria-describedby={description}
      aria-busy={busy}
      onCancel={event => {
        event.preventDefault();
        if (!pending.current) onClose();
      }}
    >
      <form className="horary-form" onSubmit={confirm}>
        <h2>{title}</h2>
        <div id={description}>
          <strong>{label}</strong>
          {deleting && <div>{t('deleteChartWarning')}</div>}
        </div>
        {!deleting && (
          <label className="horary-field">
            <span>{t('chartName')}</span>
            <input ref={input} name="chartName" value={value} onChange={e => setValue(e.target.value)} disabled={busy} required />
          </label>
        )}
        {failed && <div className="horary-form__error" role="alert">{t(deleting ? 'chartDeleteFailed' : 'chartRenameFailed')}</div>}
        <div className="horary-form__footer">
          <button type="button" className="horary-button horary-button--secondary" disabled={busy} onClick={onClose}>
            {t('cancel')}
          </button>
          <button
            type="submit"
            className={'horary-button horary-button--primary' + (deleting ? ' chart-dialog__delete' : '')}
            disabled={busy || (!deleting && !value.trim())}
          >
            {t(deleting ? 'deleteChart' : 'saveChartName')}
          </button>
        </div>
      </form>
    </dialog>
  );
}

export default function ChartListItem({
  chart, active, openingId, onOpenChart, onCancelOpen, onRenameChart, onDeleteChart,
}: Props) {
  const { t, language } = useLanguage();
  const { id, request } = chart;
  const home = active === undefined;
  const name = chart.name?.trim() || request.city || t('horaryChart');
  const date = useMemo(() => formatDate(request.date, language), [request.date, language]);
  const details = [chart.name?.trim() && request.city, date, request.time].filter(Boolean).join(' · ');
  const label = `${name} · ${details}`;
  const menuLabel = `${t('chartActions')}: ${label}`;
  const menuId = useId();
  const trigger = useRef<HTMLButtonElement>(null);
  const menu = useRef<HTMLDivElement>(null);
  const [firstItem, setFirstItem] = useState<number | null>(null);
  const [action, setAction] = useState<Action | null>(null);

  useLayoutEffect(() => {
    if (firstItem === null) return;
    const button = trigger.current!;
    const popup = menu.current!;
    const rect = button.getBoundingClientRect();
    popup.style.left = `${Math.max(4, rect.right - popup.offsetWidth)}px`;
    popup.style.top = `${rect.bottom + popup.offsetHeight + 4 <= window.innerHeight
      ? rect.bottom + 4 : Math.max(4, rect.top - popup.offsetHeight - 4)}px`;
    popup.querySelectorAll('button')[firstItem].focus({ preventScroll: true });

    function outside(event: PointerEvent) {
      if (!popup.contains(event.target as Node) && !button.contains(event.target as Node)) setFirstItem(null);
    }
    function hide() { setFirstItem(null); }
    document.addEventListener('pointerdown', outside, true);
    window.addEventListener('resize', hide);
    window.addEventListener('scroll', hide, true);
    return () => {
      document.removeEventListener('pointerdown', outside, true);
      window.removeEventListener('resize', hide);
      window.removeEventListener('scroll', hide, true);
    };
  }, [firstItem]);

  function showMenu(index: number) {
    onCancelOpen();
    setFirstItem(index);
  }

  function closeMenu() {
    setFirstItem(null);
    trigger.current?.focus({ preventScroll: true });
  }

  function handleMenuKey(event: KeyboardEvent<HTMLDivElement>) {
    const items = event.currentTarget.querySelectorAll('button');
    const index = Array.from(items).indexOf(document.activeElement as HTMLButtonElement);
    let next: number;
    switch (event.key) {
      case 'ArrowDown': next = (index + 1) % items.length; break;
      case 'ArrowUp': next = (index + items.length - 1) % items.length; break;
      case 'Home': next = 0; break;
      case 'End': next = items.length - 1; break;
      case 'Escape': event.preventDefault(); closeMenu(); return;
      case 'Tab': closeMenu(); return;
      default: return;
    }
    event.preventDefault();
    items[next].focus();
  }

  function choose(next: Action) {
    closeMenu();
    setAction(next);
  }

  return (
    <div className="chart-row" data-chart-id={id}>
      <button
        type="button"
        className={home ? 'home__item' : 'side-item' + (active ? ' is-active' : '')}
        aria-current={active || undefined}
        aria-busy={openingId === id}
        title={label}
        onClick={() => onOpenChart(id)}
      >
        <span className={home ? 'home__item-icon' : 'side-item__icon'}>
          <Icon name={home ? 'file' : 'chart'} />
        </span>
        <span className={home ? 'home__item-info' : 'side-item__text'}>
          <span className={home ? 'home__item-name' : 'side-item__title'}>{name}</span>
          <small className={home ? undefined : 'side-item__sub'}>{details}</small>
        </span>
      </button>
      <button
        type="button"
        className="chart-actions"
        ref={trigger}
        aria-label={menuLabel}
        title={t('chartActions')}
        aria-haspopup="menu"
        aria-expanded={firstItem !== null}
        aria-controls={firstItem !== null ? menuId : undefined}
        onClick={() => firstItem === null ? showMenu(0) : closeMenu()}
        onKeyDown={event => {
          if (event.key !== 'ArrowDown' && event.key !== 'ArrowUp') return;
          event.preventDefault();
          showMenu(event.key === 'ArrowDown' ? 0 : 1);
        }}
      >
        <Icon name="more" size={18} />
      </button>
      {firstItem !== null && (
        <div className="chart-menu" role="menu" aria-label={menuLabel} id={menuId} ref={menu} onKeyDown={handleMenuKey}
          onBlur={event => {
            if (event.relatedTarget && event.relatedTarget !== trigger.current && !event.currentTarget.contains(event.relatedTarget)) setFirstItem(null);
          }}
        >
          <button type="button" role="menuitem" tabIndex={-1} onClick={() => choose('rename')}>
            <Icon name="note" />{t('renameChart')}
          </button>
          <button type="button" role="menuitem" tabIndex={-1} onClick={() => choose('delete')}>
            <Icon name="trash" />{t('deleteChart')}
          </button>
        </div>
      )}
      {action && (
        <ChartDialog
          action={action}
          name={name}
          label={label}
          onClose={() => setAction(null)}
          onConfirm={next => action === 'rename' ? onRenameChart(id, next) : onDeleteChart(id)}
        />
      )}
    </div>
  );
}
