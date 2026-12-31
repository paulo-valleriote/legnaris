import type { MessageKey } from '../../../l10n/strings';
import type { PresetHeaderProps, PresetLayoutBlock, PresetTab } from '../types';

export interface PresetHeaderIdentity {
  readonly level: string;
  readonly species: string;
  readonly class: string;
  readonly subclass: string;
  readonly background: string;
}

export interface PresetIdentityHeader {
  readonly identity?: PresetHeaderIdentity;
  readonly name: string;
  readonly subtitle?: string;
  readonly trailing?: string;
  readonly toolbar?: string;
}

export interface PresetStatPill {
  readonly path: string;
  readonly row?: string;
  readonly label?: MessageKey;
  readonly format?: 'challengeRating';
  readonly showWhenEntered?: string;
}

export interface PresetStatPillsPiece {
  readonly kind: 'statPills';
  readonly key: string;
  readonly pills: readonly PresetStatPill[];
  readonly damageBonus?: { readonly strength: string; readonly size: string };
}

export interface PresetPipsPiece {
  readonly kind: 'pips';
  readonly key: string;
  readonly count: string;
  readonly max: string | number;
  readonly heading?: MessageKey;
  readonly label?: MessageKey;
  readonly critical?: boolean;
}

export interface PresetSpellSlotLevel {
  readonly level: number;
  readonly count: string;
  readonly max: string;
}

export interface PresetSpellSlotsPiece {
  readonly kind: 'spellSlots';
  readonly key: string;
  readonly levels: readonly PresetSpellSlotLevel[];
  readonly pact?: { readonly count: string; readonly max: string };
}

export interface PresetAbility {
  readonly score: string;
  readonly modifier: string;
  readonly row?: string;
}

export interface PresetAbilityGridPiece {
  readonly kind: 'abilityGrid';
  readonly key: string;
  readonly section: string;
  readonly abilities: readonly PresetAbility[];
  readonly grouped?: true;
}

export interface PresetSave {
  readonly proficiency: string;
  readonly total: string;
  readonly row?: string;
}

export interface PresetSaveListPiece {
  readonly kind: 'saveList';
  readonly key: string;
  readonly section: string;
  readonly saves: readonly PresetSave[];
}

export interface PresetSkill {
  readonly rank: string;
  readonly total: string;
  readonly ability?: string;
  readonly row?: string;
}

export interface PresetSkillListPiece {
  readonly kind: 'skillList';
  readonly key: string;
  readonly section: string;
  readonly max: string | number;
  readonly skills: readonly PresetSkill[];
}

export interface PresetHitPointsPiece {
  readonly kind: 'hitPoints';
  readonly key: string;
  readonly current: string;
  readonly max: string | number;
  readonly temp?: string;
  readonly downNotice?: MessageKey;
}

export interface PresetConditionFlag {
  readonly path: string;
}

export interface PresetExhaustionTrack {
  readonly level: string;
  readonly max: string | number;
  readonly penalty?: string;
}

export interface PresetConditionsPiece {
  readonly kind: 'conditions';
  readonly key: string;
  readonly conditions: readonly PresetConditionFlag[];
  readonly exhaustion?: PresetExhaustionTrack;
}

export interface PresetConditionsSummaryPiece {
  readonly kind: 'conditionsSummary';
  readonly key: string;
  readonly conditions: readonly PresetConditionFlag[];
}

export interface PresetRecordTablePiece {
  readonly kind: 'recordTable';
  readonly key: string;
  readonly list: string;
  readonly columns?: readonly string[];
  readonly editColumns?: readonly string[];
  readonly editRows?: readonly (readonly string[])[];
  readonly tracks?: readonly string[];
  readonly slots?: readonly number[];
  readonly compact?: true;
  readonly stacked?: true;
  readonly hideWhenEmpty?: true;
  readonly playColumns?: readonly string[];
  readonly nameColumn?: string;
  readonly rollColumn?: string;
  readonly damageColumn?: string;
}

export interface PresetResetBarPiece {
  readonly kind: 'resetBar';
  readonly key: string;
  readonly actions: readonly string[];
}

export interface PresetRollModePiece {
  readonly kind: 'rollMode';
  readonly key: string;
}

export interface PresetXpBarPiece {
  readonly kind: 'xpBar';
  readonly key: string;
  readonly level: string;
  readonly xp: string;
}

export interface PresetTextField {
  readonly path: string;
  readonly group?: MessageKey;
  readonly showWhen?: readonly string[];
  readonly multiline?: boolean;
}

export interface PresetTextFieldsPiece {
  readonly kind: 'textFields';
  readonly key: string;
  readonly fields: readonly PresetTextField[];
}

export interface PresetReadoutItem {
  readonly path: string;
}

export interface PresetReadoutPiece {
  readonly kind: 'readout';
  readonly key: string;
  readonly items: readonly PresetReadoutItem[];
}

export interface PresetFieldsPiece {
  readonly kind: 'fields';
  readonly key: string;
  readonly title: MessageKey;
  readonly fields: readonly PresetTextField[];
  readonly summary?: string;
  readonly open?: boolean;
  readonly openWide?: true;
  readonly bare?: true;
}

export interface PresetDiceFormulasPiece {
  readonly kind: 'diceFormulas';
  readonly key: string;
}

export interface PresetPercentSkill {
  readonly path: string;
}

export interface PresetPercentSkillsPiece {
  readonly kind: 'percentSkills';
  readonly key: string;
  readonly section: string;
  readonly skills: readonly PresetPercentSkill[];
}

export interface PresetWeapon {
  readonly path: string;
}

export interface PresetWeaponsPiece {
  readonly kind: 'weapons';
  readonly key: string;
  readonly section: string;
  readonly weapons: readonly PresetWeapon[];
}

export type PresetPiece =
  | PresetStatPillsPiece
  | PresetPipsPiece
  | PresetSpellSlotsPiece
  | PresetAbilityGridPiece
  | PresetSaveListPiece
  | PresetSkillListPiece
  | PresetHitPointsPiece
  | PresetConditionsPiece
  | PresetConditionsSummaryPiece
  | PresetRecordTablePiece
  | PresetResetBarPiece
  | PresetRollModePiece
  | PresetXpBarPiece
  | PresetTextFieldsPiece
  | PresetFieldsPiece
  | PresetDiceFormulasPiece
  | PresetPercentSkillsPiece
  | PresetWeaponsPiece
  | PresetReadoutPiece;

export type PresetPieceKind = PresetPiece['kind'];

export interface PresetConfig {
  readonly templateId: string;
  readonly header: PresetIdentityHeader;
  readonly pieces: readonly PresetPiece[];
  readonly layout?: readonly PresetLayoutBlock[];
  readonly narrowLayout?: readonly PresetLayoutBlock[];
  readonly narrowBelowWidth?: number;
  readonly tabs?: readonly PresetTab[];
  readonly defaultTab?: string;
  readonly helpBoxed?: MessageKey;
  readonly fieldTabPrimaries?: Readonly<Record<string, string>>;
  readonly unrenderedFields?: readonly string[];
}

export type PresetHeaderLevel = PresetHeaderProps['level'];
