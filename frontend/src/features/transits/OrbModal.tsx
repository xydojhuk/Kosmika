import { useState, type FormEvent } from 'react';
import Modal from '../../components/ui/Modal';
import { useLanguage } from '../../hooks/useLanguage';
import { actions, useModalForm } from './forms';
import { aspects, type Orbs } from './types';
import './forms.css';

const labels = {
  ru: {
    title: 'Орбисы аспектов',
    hint: 'Для каждого аспекта укажи орбис от 0°01′ до 5°00′.',
    degrees: 'Градусы', minutes: 'Минуты',
    reset: 'По умолчанию (1°00′)',
    error: 'Укажи целые градусы и минуты (0–59) в пределах от 0°01′ до 5°00′.',
  },
  en: {
    title: 'Aspect orbs',
    hint: 'Set an orb between 0°01′ and 5°00′ for each aspect.',
    degrees: 'Degrees', minutes: 'Minutes',
    reset: 'Restore defaults (1°00′)',
    error: 'Enter whole degrees and minutes (0–59) in the range 0°01′ to 5°00′.',
  },
};

interface Props {
  orbs: Orbs;
  onSave: (o: Orbs) => void;
  onClose: () => void;
}

function splitOrb(value: number) {
  return { degrees: String(Math.floor(value / 60)), minutes: String(value % 60).padStart(2, '0') };
}

export default function OrbModal({ orbs, onSave, onClose }: Props) {
  const { language, aspectName } = useLanguage();
  const text = labels[language];
  const form = useModalForm();
  const [rows, setRows] = useState(() => aspects.map(aspect => splitOrb(orbs[aspect])));
  const [invalid, setInvalid] = useState<number | null>(null);

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const next = { ...orbs };
    for (const [index, aspect] of aspects.entries()) {
      const row = rows[index];
      const degrees = Number(row.degrees);
      const minutes = Number(row.minutes);
      const total = degrees * 60 + minutes;
      const badDegrees = !row.degrees || !Number.isInteger(degrees) || degrees < 0 || degrees > 5;
      if (badDegrees || !row.minutes || !Number.isInteger(minutes) || minutes < 0 || minutes > 59 || total < 1 || total > 300) {
        setInvalid(index);
        const field = badDegrees ? 'degrees' : 'minutes';
        form.current?.querySelector<HTMLInputElement>(`[name="${aspect}-${field}"]`)?.focus();
        return;
      }
      next[aspect] = total;
    }
    onSave(next);
  }

  return (
    <Modal title={text.title} onClose={onClose}>
      <form ref={form} className="transit-form" lang={language} onSubmit={submit} noValidate>
        <p className="transit-form__hint">{text.hint}</p>
        <div className="transit-orbs">
          {aspects.map((aspect, index) => (
            <div className="transit-orbs__row" key={aspect}>
              <strong>{aspectName(aspect)}</strong>
              {(['degrees', 'minutes'] as const).map(unit => (
                <label key={unit}>
                  <input
                    type="number" name={`${aspect}-${unit}`} min={0} max={unit === 'degrees' ? 5 : 59}
                    step={1} required inputMode="numeric" value={rows[index][unit]}
                    aria-label={`${aspectName(aspect)}: ${text[unit]}`}
                    aria-invalid={invalid === index}
                    onChange={event => {
                      const value = event.target.value;
                      setRows(rows.map((row, i) => i === index ? { ...row, [unit]: value } : row));
                      setInvalid(null);
                    }}
                  />
                  <span aria-hidden="true">{unit === 'degrees' ? '°' : '′'}</span>
                </label>
              ))}
            </div>
          ))}
        </div>
        {invalid !== null && (
          <p className="transit-form__error" role="alert">{aspectName(aspects[invalid])}: {text.error}</p>
        )}
        <div className="transit-form__actions">
          <button type="button" className="transit-form__reset" onClick={() => {
            setRows(aspects.map(() => splitOrb(60)));
            setInvalid(null);
          }}>{text.reset}</button>
          <button type="button" onClick={onClose}>{actions[language].cancel}</button>
          <button type="submit">{actions[language].save}</button>
        </div>
      </form>
    </Modal>
  );
}
