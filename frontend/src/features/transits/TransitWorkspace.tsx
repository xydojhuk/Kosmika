import { useEffect, useState } from 'react';
import { DeleteTransitProfile, SaveTransitProfile, TransitProfiles } from '../../../wailsjs/go/main/App';
import { useLanguage } from '../../hooks/useLanguage';
import { useSettings } from '../../hooks/useSettings';
import { Icon } from '../../components/ui/Icon';
import Modal from '../../components/ui/Modal';
import CalendarView from './CalendarView';
import ProfileModal from './ProfileModal';
import OrbModal from './OrbModal';
import { useCalendar } from './useCalendar';
import type { Profile } from './types';
import './TransitWorkspace.css';

const labels = {
  ru: {
    profiles: 'Профили', add: 'Создать профиль', edit: 'Изменить', remove: 'Удалить', confirm: 'Удалить профиль?',
    warning: 'Профиль и его сохранённые календари будут удалены с этого устройства.',
    heading: 'Ваш календарь транзитов', intro: 'Создайте профиль с датой, временем и местом рождения. Расчёты и данные останутся на этом устройстве.',
    loading: 'Загрузка профилей…', working: 'Расчёт транзитов', cancel: 'Отмена', stopped: 'Расчёт отменён', retry: 'Повторить',
    failed: 'Не удалось рассчитать календарь. Проверьте данные профиля.', storage: 'Не удалось открыть хранилище профилей.',
    deleteFailed: 'Не удалось удалить профиль.', cache: 'Не удалось сохранить календарь в кеше.', zone: 'Часовой пояс недоступен. Измените профиль.',
  },
  en: {
    profiles: 'Profiles', add: 'Create profile', edit: 'Edit', remove: 'Delete', confirm: 'Delete profile?',
    warning: 'The profile and its saved calendars will be removed from this device.',
    heading: 'Your transit calendar', intro: 'Create a profile with your birth date, time and place. All calculations and data stay on this device.',
    loading: 'Loading profiles…', working: 'Calculating transits', cancel: 'Cancel', stopped: 'Calculation cancelled', retry: 'Retry',
    failed: 'Could not calculate the calendar. Check the profile details.', storage: 'Could not open profile storage.',
    deleteFailed: 'Could not delete the profile.', cache: 'Could not cache the calendar.', zone: 'Time zone unavailable. Edit the profile.',
  },
};

function validZone(zone: string) {
  try {
    new Intl.DateTimeFormat('en', { timeZone: zone });
    return true;
  } catch {
    return false;
  }
}

export default function TransitWorkspace() {
  const { language } = useLanguage();
  const t = labels[language];
  const { transitOrbs, setTransitOrbs } = useSettings();
  const [profiles, setProfiles] = useState<Profile[]>();
  const [selected, select] = useState('');
  const [storageError, setStorageError] = useState(false);
  const [reload, setReload] = useState(0);
  const [modal, setModal] = useState<'add' | 'edit' | 'remove' | 'orbs' | null>(null);
  const [deleting, setDeleting] = useState(false);
  const [deleteError, setDeleteError] = useState(false);
  const [period, setPeriod] = useState(() => {
    const now = new Date();
    return { year: now.getFullYear(), month: now.getMonth() + 1 };
  });
  const profile = profiles?.find(p => p.id === selected) ?? profiles?.[0];
  const zone = profile?.calendarZone ?? 'UTC';
  const zoneOK = validZone(zone);
  const { result, cancelled, cancel, restart } = useCalendar(zoneOK ? profile : undefined, period.year, transitOrbs);

  useEffect(() => {
    let active = true;
    setStorageError(false);
    TransitProfiles().then(list => {
      if (active) setProfiles(list ?? []);
    }).catch(() => { if (active) setStorageError(true); });
    return () => { active = false; };
  }, [reload]);

  async function save(next: Profile) {
    if (!validZone(next.calendarZone)) throw new Error('invalidZone');
    try {
      await SaveTransitProfile(next);
    } catch (error) {
      throw error instanceof Error ? error : new Error(String(error));
    }
    setProfiles(list => list?.some(p => p.id === next.id)
      ? list.map(p => p.id === next.id ? next : p) : [...(list ?? []), next]);
    select(next.id);
    setModal(null);
  }

  async function remove() {
    if (!profile || deleting) return;
    setDeleting(true);
    try {
      await DeleteTransitProfile(profile.id);
      setProfiles(list => list?.filter(p => p.id !== profile.id));
      select('');
      setModal(null);
    } catch {
      setDeleteError(true);
    } finally {
      setDeleting(false);
    }
  }

  const create = <button type="button" className="tp-add" onClick={() => setModal('add')}>
    <Icon name="plus" />{t.add}
  </button>;
  const panel = <section className="tp-profiles" aria-label={t.profiles}>
    <h3>{t.profiles}</h3>
    {profiles?.map(p => <button type="button" key={p.id} className="tp-select" aria-pressed={p.id === profile?.id}
      onClick={() => select(p.id)}><Icon name="chart" /><span>{p.name}</span></button>)}
    {profile && <div className="tp-actions">
      <button type="button" onClick={() => setModal('edit')}>{t.edit}</button>
      <button type="button" onClick={() => { setDeleteError(false); setModal('remove'); }}><Icon name="trash" size={14} />{t.remove}</button>
    </div>}
    {profiles && create}
    {result?.cacheWarning && <p role="status">{t.cache}</p>}
  </section>;
  const placeholder = <div className="tp-placeholder" role="status">
    <Icon name="calendar" size={32} />
    {storageError ? <>{t.storage}<button type="button" onClick={() => setReload(n => n + 1)}>{t.retry}</button></>
      : !profiles ? t.loading : !profile ? <><h2>{t.heading}</h2><p>{t.intro}</p>{create}</>
      : !zoneOK ? t.zone : result?.problem || cancelled ? <>{cancelled ? t.stopped : t.failed}
        <button type="button" onClick={restart}>{t.retry}</button></>
      : <>{t.working} · {result?.progress ?? 0}%
        <progress aria-label={t.working} value={result?.progress ?? 0} max={100} />
        <button type="button" onClick={cancel}>{t.cancel}</button></>}
  </div>;

  return (
    <>
      <CalendarView calendar={result?.calendar ?? null} zone={zoneOK ? zone : 'UTC'} {...period}
        onPeriod={(year, month) => setPeriod({ year, month })} onOrbs={() => setModal('orbs')}
        profiles={panel} placeholder={placeholder} />
      {(modal === 'add' || modal === 'edit') && <ProfileModal profile={modal === 'edit' ? profile : undefined}
        onSave={save} onClose={() => setModal(null)} />}
      {modal === 'orbs' && <OrbModal orbs={transitOrbs} onClose={() => setModal(null)}
        onSave={orbs => { setTransitOrbs(orbs); setModal(null); }} />}
      {modal === 'remove' && <Modal title={t.confirm} onClose={() => { if (!deleting) setModal(null); }}>
        <div className="tp-confirm">
          <strong>{profile?.name}</strong><p>{t.warning}</p>
          {deleteError && <p role="alert">{t.deleteFailed}</p>}
          <div className="tp-actions">
            <button type="button" autoFocus disabled={deleting} onClick={() => setModal(null)}>{t.cancel}</button>
            <button type="button" disabled={deleting} onClick={remove}>{t.remove}</button>
          </div>
        </div>
      </Modal>}
    </>
  );
}
