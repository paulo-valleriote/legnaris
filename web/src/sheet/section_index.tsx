import type { ReactNode } from 'react';
import { PinStar } from '../engine/pin_star';
import { message, messageWith } from '../l10n/strings';
import { Button } from '../ui/button';
import { TabBar, TabPanel, type TabBarTab } from '../ui/tab_bar';
import { useAnnounce } from './arrange_frames';
import './section_index.css';

export const SECTION_TAB_PREFIX = 'sheet-sections';

export interface SectionLink {
  readonly key: string;
  readonly label: string;
  readonly changed?: number;
}

export interface SectionIndexProps {
  readonly links: readonly SectionLink[];
  readonly activeKey: string | undefined;
  readonly onSelect: (key: string) => void;
  readonly onlyPinned: boolean;
  readonly pinnedCount: number;
  readonly onSetOnlyPinned: (onlyPinned: boolean) => void;
  readonly onEditPins: () => void;
}

function tabsOf(links: readonly SectionLink[]): TabBarTab[] {
  return links.map((link) => {
    const count = link.changed ?? 0;
    return {
      id: link.key,
      label: link.label,
      count,
      countLabel:
        count > 0 ? messageWith('sheet.tabRecalculated', { label: link.label, count }) : undefined,
    };
  });
}

export function SectionIndex({
  links,
  activeKey,
  onSelect,
  onlyPinned,
  pinnedCount,
  onSetOnlyPinned,
  onEditPins,
}: SectionIndexProps) {
  const announce = useAnnounce();

  const toggleFilter = (): void => {
    const next = !onlyPinned;
    onSetOnlyPinned(next);
    announce(
      next
        ? messageWith('sheet.pinnedShowing', { count: pinnedCount })
        : message('sheet.pinnedShowingAll'),
    );
  };

  return (
    <div className="lg-sectionbar" data-testid="section-strip">
      <div className="lg-sectionbar__inner">
        <button
          type="button"
          className="lg-sectionbar__filter"
          aria-pressed={onlyPinned}
          onClick={toggleFilter}
        >
          <PinStar className="lg-sectionbar__star" />
          <span className="lg-sectionbar__filter-text">{message('sheet.pinnedOnly')}</span>
        </button>
        {links.length > 1 && activeKey !== undefined ? (
          <TabBar
            label={message('sheet.sections')}
            tabs={tabsOf(links)}
            activeId={activeKey}
            idPrefix={SECTION_TAB_PREFIX}
            onSelect={onSelect}
            className="lg-sectionbar__tabs"
          />
        ) : null}
        {onlyPinned && pinnedCount > 0 ? (
          <Button
            variant="outline"
            size="sm"
            className="lg-sectionbar__action"
            label={message('sheet.editPins')}
            onClick={onEditPins}
          />
        ) : null}
      </div>
    </div>
  );
}

export function SectionTools({ children }: { readonly children: ReactNode }) {
  return <div className="lg-sectionbar__trailing">{children}</div>;
}

export interface SectionPanelsProps {
  readonly enabled: boolean;
  readonly links: readonly SectionLink[];
  readonly activeKey: string | undefined;
  readonly children: ReactNode;
}

export function SectionPanels({ enabled, links, activeKey, children }: SectionPanelsProps) {
  if (!enabled || links.length === 0) {
    return <>{children}</>;
  }
  return (
    <>
      {links.map((link) => (
        <TabPanel
          key={link.key}
          idPrefix={SECTION_TAB_PREFIX}
          tabId={link.key}
          active={link.key === activeKey}
          className="lg-sectionbar__panel"
        >
          {link.key === activeKey ? children : null}
        </TabPanel>
      ))}
    </>
  );
}
