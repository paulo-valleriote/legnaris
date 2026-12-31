import { useEffect, useId, useRef, useState } from 'react';
import type { KeyboardEvent, ReactNode } from 'react';
import { message } from '../l10n/strings';
import { Button } from './button';
import { MoreIcon } from './icons';
import './sheet_more_menu.css';

export interface SheetMenuAction {
  readonly id: string;
  readonly label: string;
  readonly disabled: boolean;
  readonly danger?: boolean;
  readonly onSelect: () => void;
}

export interface SheetMoreMenuProps {
  readonly actions: readonly SheetMenuAction[];
  readonly busy: boolean;
  readonly extraItems?: ReactNode;
  readonly label?: string;
}

export function SheetMoreMenu({ actions, busy, extraItems, label }: SheetMoreMenuProps) {
  const menuId = useId();
  const name = label ?? message('sheet.more');
  const [open, setOpen] = useState(false);
  const triggerRef = useRef<HTMLButtonElement>(null);
  const itemRefs = useRef<Array<HTMLButtonElement | null>>([]);

  useEffect(() => {
    if (!open) {
      return undefined;
    }

    const onPointerDown = (event: PointerEvent) => {
      const target = event.target;
      if (target instanceof Node && triggerRef.current?.parentElement?.contains(target) === true) {
        return;
      }
      setOpen(false);
    };

    document.addEventListener('pointerdown', onPointerDown);
    return () => document.removeEventListener('pointerdown', onPointerDown);
  }, [open]);

  useEffect(() => {
    if (open) {
      itemRefs.current[0]?.focus();
    }
  }, [open]);

  const close = (restoreFocus: boolean) => {
    setOpen(false);
    if (restoreFocus) {
      triggerRef.current?.focus();
    }
  };

  useEffect(() => {
    const trigger = triggerRef.current;
    if (trigger === null) {
      return undefined;
    }

    const onKeyDown = (event: globalThis.KeyboardEvent) => {
      if (
        event.key === 'ArrowDown' ||
        event.key === 'Enter' ||
        event.key === ' ' ||
        event.key === 'ArrowUp'
      ) {
        event.preventDefault();
        setOpen(true);
      }
    };

    trigger.addEventListener('keydown', onKeyDown);
    return () => trigger.removeEventListener('keydown', onKeyDown);
  }, []);

  if (actions.length === 0) {
    return null;
  }

  const navigate = (event: KeyboardEvent<HTMLDivElement>) => {
    const items = Array.from(
      event.currentTarget.querySelectorAll<HTMLButtonElement>(
        '[role="menuitem"]:not(:disabled), [role="menuitemradio"]:not(:disabled)',
      ),
    );
    const current = items.indexOf(document.activeElement as HTMLButtonElement);

    if (event.key === 'Escape') {
      event.preventDefault();
      close(true);
      return;
    }
    if (event.key === 'Tab') {
      setOpen(false);
      return;
    }
    if (items.length === 0) {
      return;
    }
    if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
      event.preventDefault();
      const step = event.key === 'ArrowDown' ? 1 : -1;
      const next = current === -1 ? 0 : (current + step + items.length) % items.length;
      items[next]?.focus();
    } else if (event.key === 'Home' || event.key === 'End') {
      event.preventDefault();
      items[event.key === 'Home' ? 0 : items.length - 1]?.focus();
    }
  };

  return (
    <div className="lg-sheet__more">
      <Button
        ref={triggerRef}
        variant="ghost"
        size="sm"
        icon={<MoreIcon />}
        name={name}
        {...(label === undefined
          ? {}
          : { children: <span className="lg-visually-hidden">{label}</span> })}
        ariaHasPopup="menu"
        ariaExpanded={open}
        ariaControls={menuId}
        disabled={busy}
        loading={busy}
        onClick={() => setOpen((value) => !value)}
      />
      {open ? (
        <div
          className="lg-sheet__more-menu"
          id={menuId}
          role="menu"
          aria-label={name}
          tabIndex={-1}
          onKeyDown={navigate}
          onClick={(event) => {
            if (event.target instanceof Element && event.target.closest('[role="menuitemradio"]')) {
              close(true);
            }
          }}
        >
          {actions.map((action, index) => (
            <button
              key={action.id}
              ref={(element) => {
                itemRefs.current[index] = element;
              }}
              className={
                action.danger === true
                  ? 'lg-sheet__more-item lg-sheet__more-item--danger'
                  : 'lg-sheet__more-item'
              }
              type="button"
              role="menuitem"
              disabled={action.disabled}
              onClick={() => {
                close(true);
                action.onSelect();
              }}
            >
              {action.label}
            </button>
          ))}
          {extraItems}
        </div>
      ) : null}
    </div>
  );
}
