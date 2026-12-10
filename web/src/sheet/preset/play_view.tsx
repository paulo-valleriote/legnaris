import { Fragment, type ComponentType } from 'react';
import { useNarrowViewport } from '../inline_edit';
import { PendingChangesCard } from './pending_card';
import { usePresetContext } from './preset_context';
import type { PresetLayoutBlock, SheetPreset } from './types';
import './preset.css';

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
    const className = ['lg-preset__columns', columnsClassName]
      .filter((entry): entry is string => entry !== undefined)
      .join(' ');
    return (
      <div className={className}>
        {block.columns.map((column, position) => (
          <div className="lg-preset__column" key={`column-${position}`}>
            <SectionList keys={column} components={components} />
          </div>
        ))}
      </div>
    );
  }

  return (
    <div className="lg-preset__block">
      <SectionList keys={block.sections} components={components} />
    </div>
  );
}

export function PresetPlayView({ preset }: { readonly preset: SheetPreset }) {
  const { editing, readOnly } = usePresetContext();
  const narrow = useNarrowViewport();
  const components = sectionComponents(preset);
  const layout = narrow && preset.narrowLayout !== undefined ? preset.narrowLayout : preset.layout;

  return (
    <div className={`lg-preset${editing ? '' : ' lg-preset--locked'}`} data-testid="sheet-play">
      {readOnly ? null : <PendingChangesCard />}
      {layout === undefined ? (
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
