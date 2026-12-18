import { useEffect, useId, useRef, useState, type KeyboardEvent } from 'react';
import { InfoIcon } from './icons';

export interface InfoTipProps {
  readonly label: string;
  readonly text: string;
  readonly className?: string;
}

export function InfoTip({ label, text, className }: InfoTipProps) {
  const id = useId();
  const tipId = `${id}-tip`;
  const [hovered, setHovered] = useState(false);
  const [focused, setFocused] = useState(false);
  const [pinned, setPinned] = useState(false);
  const [dismissed, setDismissed] = useState(false);
  const root = useRef<HTMLSpanElement>(null);
  const open = !dismissed && (hovered || focused || pinned);

  useEffect(() => {
    if (!pinned) {
      return undefined;
    }
    const close = (event: PointerEvent) => {
      if (!root.current?.contains(event.target as Node)) {
        setPinned(false);
      }
    };
    document.addEventListener('pointerdown', close);
    return () => document.removeEventListener('pointerdown', close);
  }, [pinned]);

  const onKeyDown = (event: KeyboardEvent<HTMLButtonElement>) => {
    if (event.key === 'Escape' && open) {
      event.stopPropagation();
      setPinned(false);
      setDismissed(true);
    }
  };

  return (
    <span
      ref={root}
      className={`lg-info-tip${className === undefined ? '' : ` ${className}`}`}
      onPointerEnter={() => {
        setDismissed(false);
        setHovered(true);
      }}
      onPointerLeave={() => setHovered(false)}
    >
      <button
        type="button"
        className="lg-info-tip__button"
        aria-label={label}
        aria-describedby={tipId}
        aria-expanded={open}
        onFocus={() => {
          setDismissed(false);
          setFocused(true);
        }}
        onBlur={() => {
          setFocused(false);
          setPinned(false);
        }}
        onClick={() => {
          if (open) {
            setPinned(false);
            setDismissed(true);
            return;
          }
          setDismissed(false);
          setPinned(true);
        }}
        onKeyDown={onKeyDown}
      >
        <InfoIcon />
      </button>
      <span id={tipId} role="tooltip" className="lg-info-tip__bubble" hidden={!open}>
        {text}
      </span>
    </span>
  );
}
