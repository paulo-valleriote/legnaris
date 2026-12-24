import { useEffect, useId, useMemo, useRef, useState } from 'react';
import type { CSSProperties, KeyboardEvent, ReactNode, RefObject } from 'react';
import { ErrorState, LoadingState } from './state';
import type { SwitcherGroup, SwitcherRow } from './switcher_rows';
import { filterGroups, flattenRows, nextIndex } from './switcher_rows';
import './switcher.css';

export type SwitcherStatus = 'loading' | 'ready' | 'failed';

export interface SwitcherCopy {
  readonly searchLabel: string;
  readonly listLabel: string;
  readonly loading: string;
  readonly failed: string;
  readonly partial: string;
  readonly noMatch: string;
  readonly retry: string;
}

export interface SwitcherPanelProps {
  readonly listboxId: string;
  readonly groups: readonly SwitcherGroup[];
  readonly status: SwitcherStatus;
  readonly partial?: boolean;
  readonly copy: SwitcherCopy;
  readonly onRetry: () => void;
  readonly onChoose: (row: SwitcherRow) => void;
  readonly rootRef?: RefObject<HTMLDivElement | null>;
  readonly style?: CSSProperties;
  readonly className?: string;
  readonly pinned?: SwitcherGroup;
  readonly searchable?: boolean;
  readonly autoFocusSearch?: boolean;
}

const NAVIGATION_KEYS = ['ArrowDown', 'ArrowUp', 'Home', 'End'];

function classes(...names: Array<string | false | undefined>): string {
  return names.filter((name): name is string => typeof name === 'string').join(' ');
}

function rowIdAt(target: EventTarget | null): string | undefined {
  if (!(target instanceof Element)) {
    return undefined;
  }
  return target.closest<HTMLElement>('[data-row-id]')?.dataset['rowId'];
}

function RowLabel({ row }: { readonly row: SwitcherRow }): ReactNode {
  return (
    <>
      <span className="lg-switcher__label" title={row.label}>
        {row.label}
      </span>
      {row.detail === undefined ? null : (
        <span className="lg-switcher__detail" title={row.detail}>
          {row.detail}
        </span>
      )}
    </>
  );
}

export function SwitcherPanel({
  listboxId,
  groups,
  status,
  partial = false,
  copy,
  onRetry,
  onChoose,
  rootRef,
  style,
  className,
  pinned,
  searchable = true,
  autoFocusSearch = true,
}: SwitcherPanelProps) {
  const baseId = useId();
  const inputRef = useRef<HTMLInputElement>(null);
  const listRef = useRef<HTMLDivElement>(null);
  const pointerMoved = useRef(false);
  const [query, setQuery] = useState('');
  const [activeRowId, setActiveRowId] = useState<string | undefined>(undefined);

  useEffect(() => {
    if (autoFocusSearch && searchable) {
      inputRef.current?.focus();
    } else {
      listRef.current?.focus({ preventScroll: true });
    }
  }, [autoFocusSearch, searchable]);

  const visible = useMemo(() => filterGroups(groups, query), [groups, query]);
  const pinnedGroups = useMemo(() => (pinned === undefined ? [] : [pinned]), [pinned]);
  const rows = useMemo(() => flattenRows([...visible, ...pinnedGroups]), [visible, pinnedGroups]);
  const explicitIndex = rows.findIndex((row) => row.id === activeRowId);
  const currentIndex = rows.findIndex((row) => row.current);
  const visibleRows = flattenRows(visible).length;
  const defaultIndex = currentIndex === -1 && visibleRows > 0 ? 0 : currentIndex;
  const activeIndex = explicitIndex === -1 ? defaultIndex : explicitIndex;
  const active = activeIndex === -1 ? undefined : rows[activeIndex];

  const optionId = (index: number) => `${baseId}-option-${index}`;
  const activeId = active?.id;

  useEffect(() => {
    if (activeId === undefined || pointerMoved.current) {
      pointerMoved.current = false;
      return;
    }
    const options = listRef.current?.querySelectorAll<HTMLElement>('[data-row-id]') ?? [];
    for (const option of options) {
      if (option.dataset['rowId'] === activeId) {
        option.scrollIntoView?.({ block: 'nearest' });
      }
    }
  }, [activeId, query]);

  const onKeyDown = (event: KeyboardEvent<HTMLElement>) => {
    if (event.nativeEvent.isComposing) {
      return;
    }
    if (event.key === 'Enter') {
      if (active === undefined) {
        return;
      }
      event.preventDefault();
      onChoose(active);
      return;
    }
    if (!NAVIGATION_KEYS.includes(event.key) || rows.length === 0) {
      return;
    }
    event.preventDefault();
    setActiveRowId(rows[nextIndex(activeIndex, rows.length, event.key)]?.id);
  };

  const indexOf = new Map(rows.map((row, index) => [row.id, index]));
  const renderRow = (row: SwitcherRow) => {
    const index = indexOf.get(row.id) ?? -1;
    const isActive = index === activeIndex;
    return (
      <button
        key={row.id}
        type="button"
        tabIndex={-1}
        data-row-id={row.id}
        id={optionId(index)}
        role="option"
        aria-selected={row.current}
        aria-current={row.current ? 'true' : undefined}
        className={classes(
          'lg-switcher__option',
          isActive && 'lg-switcher__option--active',
          row.current && 'lg-switcher__option--current',
        )}
        onClick={() => onChoose(row)}
      >
        <RowLabel row={row} />
      </button>
    );
  };
  const nothingListed =
    status === 'ready' && visibleRows === 0 && (pinned === undefined || query.trim() !== '');

  return (
    <div ref={rootRef} className={classes('lg-switcher', className)} style={style}>
      {searchable ? (
        <input
          ref={inputRef}
          type="text"
          role="combobox"
          className="lg-switcher__search"
          aria-label={copy.searchLabel}
          placeholder={copy.searchLabel}
          aria-autocomplete="list"
          aria-expanded="true"
          aria-controls={listboxId}
          aria-activedescendant={active === undefined ? undefined : optionId(activeIndex)}
          autoComplete="off"
          spellCheck={false}
          value={query}
          onChange={(event) => {
            setQuery(event.target.value);
            setActiveRowId(undefined);
          }}
          onKeyDown={onKeyDown}
        />
      ) : null}
      {status === 'loading' ? (
        <LoadingState className="lg-switcher__status" label={copy.loading} />
      ) : null}
      {status === 'failed' ? (
        <ErrorState
          className="lg-switcher__status"
          message={copy.failed}
          onRetry={onRetry}
          retryLabel={copy.retry}
        />
      ) : null}
      {nothingListed ? (
        <p className="lg-switcher__status lg-switcher__empty">{copy.noMatch}</p>
      ) : null}
      <div
        ref={listRef}
        id={listboxId}
        role="listbox"
        tabIndex={-1}
        aria-label={copy.listLabel}
        aria-activedescendant={active === undefined ? undefined : optionId(activeIndex)}
        className="lg-switcher__list"
        onKeyDown={onKeyDown}
        onMouseMove={(event) => {
          const id = rowIdAt(event.target);
          if (id !== undefined && id !== active?.id) {
            pointerMoved.current = true;
            setActiveRowId(id);
          }
        }}
      >
        {visible.map((group, groupIndex) => {
          const headingId = `${baseId}-group-${groupIndex}`;
          return (
            <div key={group.id} role="group" aria-labelledby={headingId}>
              <div id={headingId} role="presentation" className="lg-switcher__group">
                {group.title}
              </div>
              {group.rows.map(renderRow)}
            </div>
          );
        })}
        {pinned !== undefined && pinned.rows.length > 0 ? (
          <div
            role="group"
            aria-label={pinned.title}
            className={classes(
              'lg-switcher__pinned',
              visibleRows > 0 && 'lg-switcher__pinned--ruled',
            )}
          >
            {pinned.rows.map(renderRow)}
          </div>
        ) : null}
      </div>
      {status === 'ready' && partial ? (
        <ErrorState
          className="lg-switcher__status"
          message={copy.partial}
          onRetry={onRetry}
          retryLabel={copy.retry}
        />
      ) : null}
    </div>
  );
}
