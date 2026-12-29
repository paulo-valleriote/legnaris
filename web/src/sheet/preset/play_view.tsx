import {
  Fragment,
  useEffect,
  useLayoutEffect,
  useMemo,
  useRef,
  useState,
  type ComponentType,
  type RefObject,
  type CSSProperties,
  type ReactNode,
} from 'react';
import { message, messageWith } from '../../l10n/strings';
import { TabBar, TabPanel } from '../../ui/tab_bar';
import { useNarrowViewport } from '../inline_edit';
import { PendingChangesCard } from './pending_card';
import { usePresetContext } from './preset_context';
import type { PresetLayoutBlock, PresetTab, SheetPreset } from './types';
import './preset.css';

const TAB_ID_PREFIX = 'sheet-tabs';

function resolveTab(
  tabs: readonly PresetTab[],
  activeTab: string | undefined,
  defaultTab: string | undefined,
): PresetTab | undefined {
  return (
    tabs.find((tab) => tab.id === activeTab) ?? tabs.find((tab) => tab.id === defaultTab) ?? tabs[0]
  );
}

function oneColumn(blocks: readonly PresetLayoutBlock[]): readonly PresetLayoutBlock[] {
  return blocks.map((block): PresetLayoutBlock => {
    if (!('columns' in block)) {
      return block;
    }
    const sections = block.columns.flat();
    return {
      sections,
      ...(block.panel === true ? { panel: true as const } : {}),
      ...(block.editOnly === true ? { editOnly: true as const } : {}),
    };
  });
}

function visibleBlocks(
  blocks: readonly PresetLayoutBlock[],
  editable: boolean,
): readonly PresetLayoutBlock[] {
  return blocks.filter((block) => block.editOnly !== true || editable);
}

function sectionComponents(preset: SheetPreset): ReadonlyMap<string, ComponentType> {
  return new Map(preset.sections.map(({ key, Component }) => [key, Component]));
}

function SectionList({
  keys,
  components,
}: {
  readonly keys: readonly string[];
  readonly components: ReadonlyMap<string, ComponentType>;
}) {
  return (
    <>
      {keys.map((key) => {
        const Component = components.get(key);
        return (
          <Fragment key={key}>
            {Component === undefined ? null : (
              <div className="lg-preset__section" data-preset-section={key}>
                <Component />
              </div>
            )}
          </Fragment>
        );
      })}
    </>
  );
}

function proportionStyle(proportions: readonly number[] | undefined): CSSProperties | undefined {
  if (proportions === undefined) {
    return undefined;
  }
  return {
    '--lg-columns-fractions': proportions.map((fraction) => `minmax(0, ${fraction}fr)`).join(' '),
  } as CSSProperties;
}

function LayoutBlock({
  block,
  components,
  columnsClassName,
}: {
  readonly block: PresetLayoutBlock;
  readonly components: ReadonlyMap<string, ComponentType>;
  readonly columnsClassName?: string;
}) {
  if ('columns' in block) {
    const className = [
      'lg-preset__columns',
      columnsClassName,
      block.proportions === undefined ? undefined : 'lg-preset__columns--proportioned',
    ]
      .filter((entry): entry is string => entry !== undefined)
      .join(' ');
    const columns = (
      <div className={className} style={proportionStyle(block.proportions)}>
        {block.columns.map((column, position) => (
          <div className="lg-preset__column" key={`column-${position}`}>
            <SectionList keys={column} components={components} />
          </div>
        ))}
      </div>
    );
    return block.panel === true ? <div className="lg-preset__panel">{columns}</div> : columns;
  }

  if (block.statusBoard === true) {
    return (
      <div className="lg-preset__status" data-testid="sheet-status-board">
        <SectionList keys={block.sections} components={components} />
      </div>
    );
  }

  return (
    <div className={block.panel === true ? 'lg-preset__panel' : 'lg-preset__block'}>
      <SectionList keys={block.sections} components={components} />
    </div>
  );
}

interface PresetPlayViewProps {
  readonly preset: SheetPreset;
  readonly activeTab?: string;
  readonly onSelectTab?: (id: string) => void;
  readonly tabCounts?: ReadonlyMap<string, number>;
}

const FOCUS_IDENTITY_ATTRIBUTES = [
  'data-edit-path',
  'data-field-path',
  'data-cell-path',
  'data-record-key',
  'data-row-key',
] as const;

const TAB_STOP =
  'input, select, textarea, button:not([tabindex="-1"]), [tabindex]:not([tabindex="-1"])';

function focusIdentity(element: Element): string | undefined {
  const owner = element.closest(FOCUS_IDENTITY_ATTRIBUTES.map((name) => `[${name}]`).join(','));
  if (owner === null) {
    return undefined;
  }
  const name = FOCUS_IDENTITY_ATTRIBUTES.find((attribute) => owner.hasAttribute(attribute));
  return name === undefined
    ? undefined
    : `[${name}="${CSS.escape(owner.getAttribute(name) ?? '')}"]`;
}

function restoreFocus(identity: string | undefined): void {
  if (identity === undefined || document.activeElement !== document.body) {
    return;
  }
  const owner = document.querySelector<HTMLElement>(identity);
  const target = owner?.matches(TAB_STOP) ? owner : owner?.querySelector<HTMLElement>(TAB_STOP);
  target?.focus();
}

const NARROW_HYSTERESIS_PX = 24;

function useSheetNarrow(
  ref: RefObject<HTMLElement | null>,
  threshold: number | undefined,
  viewportNarrow: boolean,
): boolean {
  const [narrowed, setNarrowed] = useState<boolean | undefined>(undefined);
  useLayoutEffect(() => {
    const element = ref.current;
    if (threshold === undefined || element === null) {
      return;
    }
    const apply = (width: number) =>
      setNarrowed((previous) => width < threshold + (previous === true ? NARROW_HYSTERESIS_PX : 0));
    const measured = element.getBoundingClientRect().width;
    if (measured > 0) {
      apply(measured);
    }
    if (typeof ResizeObserver === 'undefined') {
      return;
    }
    const observer = new ResizeObserver(([entry]) => {
      if (entry === undefined) {
        return;
      }
      apply(entry.contentRect.width);
    });
    observer.observe(element);
    return () => observer.disconnect();
  }, [ref, threshold]);
  return narrowed ?? viewportNarrow;
}

export function PresetPlayView({ preset, activeTab, onSelectTab, tabCounts }: PresetPlayViewProps) {
  const { editing, readOnly, review } = usePresetContext();
  const viewportNarrow = useNarrowViewport();
  const rootRef = useRef<HTMLDivElement>(null);
  const narrow = useSheetNarrow(rootRef, preset.narrowBelowWidth, viewportNarrow);
  const components = sectionComponents(preset);
  const editable = editing && !readOnly;
  const layout = useMemo(() => {
    const chosen =
      narrow && preset.narrowLayout !== undefined ? preset.narrowLayout : preset.layout;
    return chosen === undefined ? undefined : visibleBlocks(chosen, editable);
  }, [narrow, preset, editable]);
  const tabs = preset.tabs;
  const [ownTab, setOwnTab] = useState<string | undefined>(undefined);
  const selectTab = (id: string) => {
    setOwnTab(id);
    onSelectTab?.(id);
  };
  const focused = useRef<string | undefined>(undefined);
  useLayoutEffect(() => {
    restoreFocus(focused.current);
  }, [layout]);

  return (
    <div
      ref={rootRef}
      className={`lg-preset${editing ? '' : ' lg-preset--locked'}`}
      data-testid="sheet-play"
      onFocus={(event) => {
        focused.current = focusIdentity(event.target);
      }}
      onBlur={(event) => {
        const target = event.target;
        queueMicrotask(() => {
          if (target.isConnected && !(rootRef.current?.contains(document.activeElement) ?? false)) {
            focused.current = undefined;
          }
        });
      }}
    >
      {tabs === undefined && !readOnly && !review ? <PendingChangesCard /> : null}
      {tabs !== undefined ? (
        <TabbedBody
          tabs={tabs}
          activeTab={activeTab ?? ownTab}
          defaultTab={preset.defaultTab}
          onSelectTab={selectTab}
          tabCounts={tabCounts}
          narrow={narrow}
          components={components}
          columnsClassName={preset.columnsClassName}
          pendingCard={readOnly || review ? null : <PendingChangesCard />}
          editable={editable}
        />
      ) : layout === undefined ? (
        <SectionList keys={preset.sections.map(({ key }) => key)} components={components} />
      ) : (
        <div className="lg-preset__body">
          {layout.map((block, index) => (
            <LayoutBlock
              key={index}
              block={block}
              components={components}
              columnsClassName={preset.columnsClassName}
            />
          ))}
        </div>
      )}
    </div>
  );
}

function TabbedBody({
  tabs,
  activeTab,
  defaultTab,
  onSelectTab,
  tabCounts,
  narrow,
  components,
  columnsClassName,
  pendingCard,
  editable,
}: {
  readonly tabs: readonly PresetTab[];
  readonly activeTab?: string;
  readonly defaultTab?: string;
  readonly onSelectTab?: (id: string) => void;
  readonly tabCounts?: ReadonlyMap<string, number>;
  readonly narrow: boolean;
  readonly components: ReadonlyMap<string, ComponentType>;
  readonly columnsClassName?: string;
  readonly pendingCard: ReactNode;
  readonly editable: boolean;
}) {
  const bandRef = useRef<HTMLDivElement>(null);
  useEffect(() => {
    const band = bandRef.current;
    if (band === null || typeof ResizeObserver === 'undefined') {
      return;
    }
    const apply = () =>
      document.documentElement.style.setProperty(
        '--lg-preset-band-height',
        `${band.getBoundingClientRect().height}px`,
      );
    apply();
    const observer = new ResizeObserver(apply);
    observer.observe(band);
    return () => {
      observer.disconnect();
      document.documentElement.style.removeProperty('--lg-preset-band-height');
    };
  }, []);
  const current = resolveTab(tabs, activeTab, defaultTab);
  if (current === undefined) {
    return null;
  }
  const blocks = visibleBlocks(narrow ? oneColumn(current.blocks) : current.blocks, editable);

  return (
    <>
      <div className="lg-preset__band" ref={bandRef}>
        <TabBar
          label={message('sheet.tabs.label')}
          tabs={tabs.map((tab) => {
            const label = message(tab.label);
            const count = tabCounts?.get(tab.id) ?? 0;
            return {
              id: tab.id,
              label,
              count,
              countLabel:
                count > 0 ? messageWith('sheet.tabRecalculated', { label, count }) : undefined,
            };
          })}
          activeId={current.id}
          idPrefix={TAB_ID_PREFIX}
          onSelect={(id) => onSelectTab?.(id)}
        />
        {pendingCard}
      </div>
      {tabs.map((tab) => (
        <TabPanel
          key={tab.id}
          idPrefix={TAB_ID_PREFIX}
          tabId={tab.id}
          active={tab.id === current.id}
          className="lg-preset__tab-panel"
        >
          {tab.id === current.id ? (
            <div className="lg-preset__body">
              {blocks.map((block, index) => (
                <LayoutBlock
                  key={index}
                  block={block}
                  components={components}
                  columnsClassName={columnsClassName}
                />
              ))}
            </div>
          ) : null}
        </TabPanel>
      ))}
    </>
  );
}
