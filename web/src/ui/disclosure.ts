import { useCallback, useEffect, useState, type RefObject } from 'react';

export interface Disclosure {
  readonly open: boolean;
  readonly toggle: () => void;
  readonly show: () => void;
  readonly close: (restoreFocus?: boolean) => void;
}

const FIRST_ITEM = 'a[href], button:not(:disabled)';
const FOCUSABLE = 'a[href], button, input, select, textarea, [tabindex]';

export interface DisclosureOptions {
  readonly focusFirst?: boolean;
}

export function useDisclosure(
  triggerRef: RefObject<HTMLButtonElement | null>,
  panelRef: RefObject<HTMLDivElement | null>,
  options: DisclosureOptions = {},
): Disclosure {
  const focusFirst = options.focusFirst ?? true;
  const [open, setOpen] = useState(false);

  const close = useCallback(
    (restoreFocus = false) => {
      setOpen(false);
      if (restoreFocus) {
        triggerRef.current?.focus();
      }
    },
    [triggerRef],
  );

  const toggle = useCallback(() => setOpen((current) => !current), []);
  const show = useCallback(() => setOpen(true), []);

  useEffect(() => {
    if (!open) {
      return undefined;
    }
    const trigger = triggerRef.current;
    if (focusFirst) {
      panelRef.current?.querySelector<HTMLElement>(FIRST_ITEM)?.focus();
    }

    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === 'Escape' && !event.isComposing) {
        event.preventDefault();
        setOpen(false);
        trigger?.focus();
      }
    };
    const onClick = (event: MouseEvent) => {
      const target = event.target;
      if (
        target instanceof Node &&
        (panelRef.current?.contains(target) || trigger?.contains(target))
      ) {
        return;
      }
      setOpen(false);
      if (!(target instanceof Element && target.closest(FOCUSABLE) !== null)) {
        trigger?.focus();
      }
    };
    document.addEventListener('keydown', onKeyDown);
    document.addEventListener('click', onClick);
    return () => {
      document.removeEventListener('keydown', onKeyDown);
      document.removeEventListener('click', onClick);
    };
  }, [open, panelRef, triggerRef, focusFirst]);

  return { open, toggle, show, close };
}
