import { useEffect, useRef, type KeyboardEvent, type ReactNode } from 'react';

const MORE_END_TOLERANCE = 2;

export interface TabBarTab {
  readonly id: string;
  readonly label: string;
  readonly count?: number;
  readonly countLabel?: string;
}

export interface TabBarProps {
  readonly label: string;
  readonly tabs: readonly TabBarTab[];
  readonly activeId: string;
  readonly idPrefix: string;
  readonly onSelect: (id: string) => void;
  readonly className?: string;
}

export interface TabPanelProps {
  readonly idPrefix: string;
  readonly tabId: string;
  readonly active: boolean;
  readonly children: ReactNode;
  readonly className?: string;
}

export function tabDomId(idPrefix: string, tabId: string): string {
  return `${idPrefix}-tab-${tabId}`;
}

export function panelDomId(idPrefix: string, tabId: string): string {
  return `${idPrefix}-panel-${tabId}`;
}

export function nextTabIndex(current: number, count: number, key: string): number | undefined {
  if (count === 0) {
    return undefined;
  }
  switch (key) {
    case 'ArrowRight':
      return (current + 1) % count;
    case 'ArrowLeft':
      return (current - 1 + count) % count;
    case 'Home':
      return 0;
    case 'End':
      return count - 1;
    default:
      return undefined;
  }
}

export function TabBar({ label, tabs, activeId, idPrefix, onSelect, className }: TabBarProps) {
  const buttons = useRef<Array<HTMLButtonElement | null>>([]);
  const selectedIndex = tabs.findIndex((tab) => tab.id === activeId);
  const bar = useRef<HTMLDivElement>(null);
  const placed = useRef(false);

  useEffect(() => {
    const element = bar.current;
    if (element === null) {
      return undefined;
    }
    const update = () => {
      const hidden = element.scrollWidth - element.clientWidth - element.scrollLeft;
      if (hidden > MORE_END_TOLERANCE) {
        element.dataset.more = 'end';
      } else {
        delete element.dataset.more;
      }
    };
    update();
    element.addEventListener('scroll', update, { passive: true });
    window.addEventListener('resize', update);
    return () => {
      element.removeEventListener('scroll', update);
      window.removeEventListener('resize', update);
    };
  }, [tabs.length]);

  useEffect(() => {
    const selected = buttons.current[selectedIndex];
    if (
      selected === undefined ||
      selected === null ||
      typeof selected.scrollIntoView !== 'function'
    ) {
      return;
    }
    if (!placed.current) {
      placed.current = true;
      const box = bar.current;
      const past =
        selected.getBoundingClientRect().right - (box?.getBoundingClientRect().right ?? 0);
      if (box !== null && past > 0) {
        box.scrollLeft += past;
      }
      return;
    }
    selected.scrollIntoView({ block: 'nearest', inline: 'nearest' });
  }, [activeId, selectedIndex]);

  const onKeyDown = (event: KeyboardEvent<HTMLButtonElement>, index: number) => {
    const next = nextTabIndex(index, tabs.length, event.key);
    const tab = next === undefined ? undefined : tabs[next];
    if (next === undefined || tab === undefined) {
      return;
    }
    event.preventDefault();
    buttons.current[next]?.focus();
    onSelect(tab.id);
  };

  return (
    <div
      ref={bar}
      role="tablist"
      aria-label={label}
      className={['lg-tab-bar', className].filter((entry) => !!entry).join(' ')}
    >
      {tabs.map((tab, index) => {
        const selected = tab.id === activeId;
        const showCount = tab.count !== undefined && tab.count > 0;
        return (
          <button
            key={tab.id}
            ref={(element) => {
              buttons.current[index] = element;
            }}
            id={tabDomId(idPrefix, tab.id)}
            type="button"
            role="tab"
            aria-selected={selected}
            aria-controls={panelDomId(idPrefix, tab.id)}
            tabIndex={selected ? 0 : -1}
            className="lg-tab-bar__tab"
            onClick={() => onSelect(tab.id)}
            onKeyDown={(event) => onKeyDown(event, index)}
          >
            <span className="lg-tab-bar__label">{tab.label}</span>
            {showCount ? (
              <>
                <span
                  className="lg-tab-bar__count"
                  aria-hidden={tab.countLabel === undefined ? undefined : true}
                >
                  {tab.count}
                </span>
                {tab.countLabel === undefined ? null : (
                  <>
                    {' '}
                    <span className="lg-tab-bar__hidden">{tab.countLabel}</span>
                  </>
                )}
              </>
            ) : null}
          </button>
        );
      })}
    </div>
  );
}

export function TabPanel({ idPrefix, tabId, active, children, className }: TabPanelProps) {
  return (
    <div
      role="tabpanel"
      id={panelDomId(idPrefix, tabId)}
      aria-labelledby={tabDomId(idPrefix, tabId)}
      hidden={!active}
      className={['lg-tab-panel', className].filter((entry) => !!entry).join(' ')}
    >
      {children}
    </div>
  );
}
