import { useEffect, useMemo, useState } from 'react';
import { CancelTransitCalendar, StartTransitCalendar, TransitProgress } from '../../../wailsjs/go/main/App';
import { transits } from '../../../wailsjs/go/models';
import type { Calendar, Orbs, Profile } from './types';

interface Result {
  request: transits.Request;
  progress: number;
  calendar?: Calendar;
  problem?: string;
  cacheWarning?: boolean;
}

export function useCalendar(profile: Profile | undefined, year: number, orbs: Orbs) {
  const [attempt, retry] = useState(0);
  const [result, setResult] = useState<Result>();
  const [stopped, stop] = useState<transits.Request>();
  const time = profile?.time.length === 5 ? `${profile.time}:00` : profile?.time;
  const request = useMemo(() => profile && new transits.Request({ profile: { ...profile, time }, year, orbs }), [
    profile?.id, profile?.date, time, profile?.latitude, profile?.longitude,
    profile?.timezone, profile?.calendarZone, profile?.houseSystem, profile?.fold, year, orbs, attempt,
  ]);
  const cancelled = Boolean(request && stopped === request);

  useEffect(() => {
    if (!request || cancelled) {
      setResult(undefined);
      return;
    }
    let active = true;
    let id: number | undefined;
    let timer: number;
        let pollDelay = 16;
    const release = () => {
      if (id !== undefined) void CancelTransitCalendar(id).catch(() => {});
      id = undefined;
    };
    const fail = () => {
      release();
      if (active) setResult({ request, progress: 0, problem: 'calculationFailed' });
    };
    async function poll(job: number, current: transits.Request) {
      try {
        const status = await TransitProgress(job);
        if (!active) return;
        setResult({ request: current, progress: status.progress, calendar: status.calendar,
          problem: status.error, cacheWarning: status.cacheWarning });
        if (!status.calendar && !status.error) {
                  const delay = status.progress === 100 ? 16 : pollDelay;
                  pollDelay = Math.min(pollDelay * 2, 125);
                  timer = window.setTimeout(() => poll(job, current), delay);
                }
        else id = undefined;
      } catch {
        fail();
      }
    }
    setResult({ request, progress: 0 });
    StartTransitCalendar(request).then(job => {
      id = job;
      if (active) void poll(job, request);
      else release();
    }).catch(fail);
    return () => {
      active = false;
      window.clearTimeout(timer);
      release();
    };
  }, [request, cancelled]);

  return {
    result: result?.request === request && !cancelled ? result : undefined,
    cancelled,
    cancel: () => stop(request),
    restart: () => retry(value => value + 1),
  };
}
