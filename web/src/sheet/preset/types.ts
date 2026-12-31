import type { ComponentType } from 'react';
import type { MessageKey } from '../../l10n/strings';
import type { FieldTabDeclaration } from './compose/piece_paths';

export interface PresetSection {
  readonly key: string;
  readonly Component: ComponentType;
}

export interface PresetSectionBlock {
  readonly sections: readonly string[];
  readonly statusBoard?: true;
  readonly panel?: true;
  readonly editOnly?: true;
}

export interface PresetColumnsBlock {
  readonly columns: readonly (readonly string[])[];
  readonly panel?: true;
  readonly proportions?: readonly number[];
  readonly editOnly?: true;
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
  readonly fieldTabs?: readonly FieldTabDeclaration[];
  readonly fieldTabPrimaries?: Readonly<Record<string, string>>;
  readonly templateId: string;
  readonly Header: ComponentType<PresetHeaderProps>;
  readonly Toolbar?: ComponentType;
  readonly PlayHeader?: ComponentType<PresetHeaderProps>;
  readonly PlayControls?: ComponentType;
  readonly sections: readonly PresetSection[];
  readonly layout?: readonly PresetLayoutBlock[];
  readonly narrowLayout?: readonly PresetLayoutBlock[];
  readonly narrowBelowWidth?: number;
  readonly tabs?: readonly PresetTab[];
  readonly defaultTab?: string;
  readonly columnsClassName?: string;
  readonly helpBoxed?: MessageKey;
  readonly hasRollMode?: boolean;
}
