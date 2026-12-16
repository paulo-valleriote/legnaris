import type { ComponentType } from 'react';
import type { MessageKey } from '../../l10n/strings';

export interface PresetSection {
  readonly key: string;
  readonly Component: ComponentType;
}

export interface PresetSectionBlock {
  readonly sections: readonly string[];
}

export interface PresetColumnsBlock {
  readonly columns: readonly (readonly string[])[];
}

export type PresetLayoutBlock = PresetSectionBlock | PresetColumnsBlock;

export interface PresetTab {
  readonly id: string;
  readonly label: MessageKey;
  readonly blocks: readonly PresetLayoutBlock[];
}

export interface PresetHeaderProps {
  readonly level?: 1 | 2;
}

export interface SheetPreset {
  readonly templateId: string;
  readonly Header: ComponentType<PresetHeaderProps>;
  readonly sections: readonly PresetSection[];
  readonly layout?: readonly PresetLayoutBlock[];
  readonly narrowLayout?: readonly PresetLayoutBlock[];
  readonly tabs?: readonly PresetTab[];
  readonly defaultTab?: string;
  readonly columnsClassName?: string;
  readonly helpBoxed?: MessageKey;
  readonly hasRollMode?: boolean;
}
