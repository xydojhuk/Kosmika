import { useLayoutEffect, useRef } from 'react';

export const actions = {
  ru: { save: 'Сохранить', cancel: 'Отмена' },
  en: { save: 'Save', cancel: 'Cancel' },
};

export function useModalForm() {
  const ref = useRef<HTMLFormElement>(null);

  useLayoutEffect(() => {
    const form = ref.current;
    const dialog = form?.closest<HTMLElement>('[role="dialog"]');
    if (!form || !dialog) return;

    const previous = document.activeElement;
    form.querySelector('input')?.focus();

    const cycleFocus = (event: KeyboardEvent) => {
      if (event.key !== 'Tab') return;
      const controls = dialog.querySelectorAll<HTMLElement>('button:enabled, input:enabled, select:enabled');
      const first = controls[0];
      const last = controls[controls.length - 1];
      if (!dialog.contains(document.activeElement) || document.activeElement === (event.shiftKey ? first : last)) {
        event.preventDefault();
        (event.shiftKey ? last : first)?.focus();
      }
    };

    document.addEventListener('keydown', cycleFocus);
    return () => {
      document.removeEventListener('keydown', cycleFocus);
      if (previous instanceof HTMLElement) previous.focus();
    };
  }, []);

  return ref;
}
