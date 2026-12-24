import { useCallback, useEffect, useState, type RefObject } from 'react';

export interface Disclosure {
  readonly open: boolean;
  readonly toggle: () => void;
  readonly close: (restoreFocus?: boolean) => void;
}

const FIRST_ITEM = 'a[href], button:not(:disabled)';
const FOCUSABLE = 'a[href], button, input, select, textarea, [tabindex]';

export function useDisclosure(
  triggerRef: RefObject<HTMLButtonElement | null>,
  panelRef: RefObject<HTMLDivElement | null>,
): Disclosure {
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

  useEffect(() => {
    if (!open) {
      return undefined;
    }
    const panel = panelRef.current;
    const trigger = triggerRef.current;
    panel?.querySelector<HTMLElement>(FIRST_ITEM)?.focus();

    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === 'Escape') {
        event.preventDefault();
        setOpen(false);
        trigger?.focus();
      }
    };
    const onClick = (event: MouseEvent) => {
      const target = event.target;
      if (target instanceof Node && (panel?.contains(target) || trigger?.contains(target))) {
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
  }, [open, panelRef, triggerRef]);

  return { open, toggle, close };
}
