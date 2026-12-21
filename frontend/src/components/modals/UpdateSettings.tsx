import { useEffect, useState } from 'react';
import { CancelUpdate, CheckForUpdates, GetUpdateStatus, InstallUpdate } from '../../../wailsjs/go/main/App';
import { useLanguage } from '../../hooks/useLanguage';
import type { TranslationKey } from '../../locales';
import { Icon } from '../ui/Icon';

type Status = Awaited<ReturnType<typeof GetUpdateStatus>>;

const messages: Record<string, TranslationKey> = {
  idle: 'updateIdle',
  checking: 'updateChecking',
  current: 'updateCurrent',
  available: 'updateAvailable',
  downloading: 'updateDownloading',
  verifying: 'updateVerifying',
  installing: 'updateInstalling',
  restart: 'updateRestart',
  error: 'updateError',
};

const actions = { check: CheckForUpdates, install: InstallUpdate, cancel: CancelUpdate };

export default function UpdateSettings() {
  const { t } = useLanguage();
  const [status, setStatus] = useState<Status | null>(null);
  const [pollError, setPollError] = useState('');
  const [actionError, setActionError] = useState('');
  const [pending, setPending] = useState<keyof typeof actions | null>(null);

  useEffect(() => {
    let cancelled = false;
    let timeoutId: number | undefined;

    async function pollStatus() {
      try {
        const next = await GetUpdateStatus();
        if (cancelled) return;
        setStatus(next);
        setPollError('');
      } catch (error) {
        if (cancelled) return;
        setPollError(String(error));
      }
      timeoutId = window.setTimeout(pollStatus, 400);
    }

    void pollStatus();
    return () => {
      cancelled = true;
      window.clearTimeout(timeoutId);
    };
  }, []);

  async function run(action: keyof typeof actions) {
    setPending(action);
    setActionError('');
    try {
      await actions[action]();
    } catch (error) {
      setActionError(String(error));
    } finally {
      // A download can be cancelled while InstallUpdate is still pending.
      setPending(current => current === action ? null : current);
    }
  }

  const state = status?.state ?? '';
  const canCheck = ['idle', 'current', 'available', 'error'].includes(state);
  const downloading = state === 'downloading';
  const showWarning = ['available', 'downloading', 'verifying', 'installing'].includes(state);
  const progress = Math.round(status?.progress ?? 0);
  const details = pollError || actionError || (state === 'error' && status?.error);
  const message = pollError ? 'updateStatusError' : actionError ? 'updateError'
    : status ? messages[state] ?? 'updateError' : 'updateLoading';

  return (
    <section className="setting updates" aria-label={t('updates')}>
      <span className="setting__icon"><Icon name="download" /></span>
      <div className="setting__text">
        <div className="setting__title">{t('updates')}</div>
        <div className="updates__versions">
          <span>{t('currentVersion')}: {status?.current || '—'}</span>
          {status?.available && <span>{t('availableVersion')}: {status.available}</span>}
        </div>
        <div role="status" className={details || state === 'error' ? 'updates__error' : undefined}>
          {t(message)}
        </div>
        {details && (
          <details className="updates__details">
            <summary>{t('updateDetails')}</summary>
            <div className="updates__plain-text" lang="en">{details}</div>
          </details>
        )}
        {downloading && (
          <div>
            <progress aria-label={t('updateDownloading')} max={100} value={progress} />
            {progress}%
          </div>
        )}
        {status?.notes && (
          <div className="updates__notes">
            <strong>{t('updateNotes')}</strong>
            <div className="updates__plain-text" dir="auto">{status.notes}</div>
          </div>
        )}
        {showWarning && <p className="updates__warning">{t('updateWarning')}</p>}
        {(canCheck || downloading) && (
          <div className="updates__actions">
            {canCheck && (
              <button type="button" disabled={!!pending || !!pollError} onClick={() => run('check')}>
                {t('checkUpdates')}
              </button>
            )}
            {state === 'available' && (
              <button type="button" className="updates__install" disabled={!!pending || !!pollError} onClick={() => run('install')}>
                {t('installUpdate')}
              </button>
            )}
            {downloading && (
              <button type="button" disabled={pending === 'cancel'} onClick={() => run('cancel')}>
                {t('cancelUpdate')}
              </button>
            )}
          </div>
        )}
      </div>
    </section>
  );
}
