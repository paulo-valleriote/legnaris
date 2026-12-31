import { fieldTabDeclarations } from './piece_paths';
import type { ComponentType } from 'react';
import type { PresetHeaderProps, SheetPreset } from '../types';
import { AbilityGrid } from './ability_grid';
import { Conditions, ConditionsSummary } from './conditions';
import { DiceFormulas } from './dice_formulas';
import { FieldsGroup } from './fields_group';
import { HitPointsTrack } from './hit_points_track';
import { IdentityHeader } from './identity_header';
import { PercentSkills } from './percent_skills';
import { PlayIdentity } from './play_identity';
import { Pips } from './pips';
import { RecordTable } from './record_table';
import { ResetBar } from './reset_bar';
import { Readout } from './readout';
import { RollModeBar } from './roll_mode_bar';
import { SpellSlots } from './spell_slots';
import { SaveList } from './save_list';
import { SkillList } from './skill_list';
import { StatPills } from './stat_pills';
import { TextFields } from './text_fields';
import { Weapons } from './weapons';
import { XpBar } from './xp_bar';
import type {
  PresetAbilityGridPiece,
  PresetPercentSkillsPiece,
  PresetWeaponsPiece,
  PresetConfig,
  PresetFieldsPiece,
  PresetPiece,
  PresetPipsPiece,
  PresetSaveListPiece,
  PresetSkillListPiece,
  PresetConditionsPiece,
  PresetConditionsSummaryPiece,
  PresetHitPointsPiece,
  PresetReadoutPiece,
  PresetRecordTablePiece,
  PresetResetBarPiece,
  PresetRollModePiece,
  PresetSpellSlotsPiece,
  PresetStatPillsPiece,
  PresetTextFieldsPiece,
  PresetXpBarPiece,
} from './types';

function headerComponent(config: PresetConfig): ComponentType<PresetHeaderProps> {
  const trailingPiece = config.pieces.find((piece) => piece.key === config.header.trailing);
  const Trailing = trailingPiece === undefined ? undefined : pieceComponent(trailingPiece);
  return function ConfigHeader({ level }: PresetHeaderProps) {
    return (
      <IdentityHeader
        header={config.header}
        level={level}
        trailing={Trailing === undefined ? undefined : <Trailing />}
      />
    );
  };
}

function playHeaderComponent(config: PresetConfig): ComponentType<PresetHeaderProps> | undefined {
  const { identity, name } = config.header;
  if (identity === undefined) {
    return undefined;
  }
  return function ConfigPlayHeader({ level }: PresetHeaderProps) {
    return <PlayIdentity namePath={name} identity={identity} level={level} />;
  };
}

function playControlsComponent(config: PresetConfig): ComponentType | undefined {
  if (config.header.identity === undefined) {
    return undefined;
  }
  const piece = config.pieces.find((entry) => entry.key === config.header.trailing);
  return piece === undefined ? undefined : pieceComponent(piece);
}

function statPillsComponent(piece: PresetStatPillsPiece): ComponentType {
  return function StatPillsSection() {
    return <StatPills piece={piece} />;
  };
}

function spellSlotsComponent(piece: PresetSpellSlotsPiece): ComponentType {
  return function SpellSlotsSection() {
    return <SpellSlots piece={piece} />;
  };
}

function pipsComponent(piece: PresetPipsPiece): ComponentType {
  return function PipsSection() {
    return <Pips piece={piece} />;
  };
}

function abilityGridComponent(piece: PresetAbilityGridPiece): ComponentType {
  return function AbilityGridSection() {
    return <AbilityGrid piece={piece} />;
  };
}

function saveListComponent(piece: PresetSaveListPiece): ComponentType {
  return function SaveListSection() {
    return <SaveList piece={piece} />;
  };
}

function skillListComponent(piece: PresetSkillListPiece): ComponentType {
  return function SkillListSection() {
    return <SkillList piece={piece} />;
  };
}

function hitPointsComponent(piece: PresetHitPointsPiece): ComponentType {
  return function HitPointsSection() {
    return <HitPointsTrack piece={piece} />;
  };
}

function conditionsComponent(piece: PresetConditionsPiece): ComponentType {
  return function ConditionsSection() {
    return <Conditions piece={piece} />;
  };
}

function conditionsSummaryComponent(piece: PresetConditionsSummaryPiece): ComponentType {
  return function ConditionsSummarySection() {
    return <ConditionsSummary piece={piece} />;
  };
}

function readoutComponent(piece: PresetReadoutPiece): ComponentType {
  return function ReadoutSection() {
    return <Readout piece={piece} />;
  };
}

function recordTableComponent(piece: PresetRecordTablePiece): ComponentType {
  return function RecordTableSection() {
    return <RecordTable piece={piece} />;
  };
}

function resetBarComponent(piece: PresetResetBarPiece): ComponentType {
  return function ResetBarSection() {
    return <ResetBar piece={piece} />;
  };
}

function rollModeComponent(piece: PresetRollModePiece): ComponentType {
  return function RollModeSection() {
    return <RollModeBar piece={piece} />;
  };
}

function xpBarComponent(piece: PresetXpBarPiece): ComponentType {
  return function XpBarSection() {
    return <XpBar piece={piece} />;
  };
}

function textFieldsComponent(piece: PresetTextFieldsPiece): ComponentType {
  return function TextFieldsSection() {
    return <TextFields piece={piece} />;
  };
}

function fieldsComponent(piece: PresetFieldsPiece): ComponentType {
  return function FieldsSection() {
    return <FieldsGroup piece={piece} />;
  };
}

function percentSkillsComponent(piece: PresetPercentSkillsPiece): ComponentType {
  return function PercentSkillsSection() {
    return <PercentSkills piece={piece} />;
  };
}

function weaponsComponent(piece: PresetWeaponsPiece): ComponentType {
  return function WeaponsSection() {
    return <Weapons piece={piece} />;
  };
}

function pieceComponent(piece: PresetPiece): ComponentType {
  switch (piece.kind) {
    case 'statPills':
      return statPillsComponent(piece);
    case 'pips':
      return pipsComponent(piece);
    case 'spellSlots':
      return spellSlotsComponent(piece);
    case 'abilityGrid':
      return abilityGridComponent(piece);
    case 'saveList':
      return saveListComponent(piece);
    case 'skillList':
      return skillListComponent(piece);
    case 'hitPoints':
      return hitPointsComponent(piece);
    case 'conditions':
      return conditionsComponent(piece);
    case 'conditionsSummary':
      return conditionsSummaryComponent(piece);
    case 'readout':
      return readoutComponent(piece);
    case 'recordTable':
      return recordTableComponent(piece);
    case 'resetBar':
      return resetBarComponent(piece);
    case 'rollMode':
      return rollModeComponent(piece);
    case 'xpBar':
      return xpBarComponent(piece);
    case 'textFields':
      return textFieldsComponent(piece);
    case 'fields':
      return fieldsComponent(piece);
    case 'diceFormulas':
      return DiceFormulas;
    case 'percentSkills':
      return percentSkillsComponent(piece);
    case 'weapons':
      return weaponsComponent(piece);
  }
}

function toolbarComponent(config: PresetConfig): ComponentType | undefined {
  const piece = config.pieces.find((entry) => entry.key === config.header.toolbar);
  return piece === undefined ? undefined : pieceComponent(piece);
}

export function presetFromConfig(config: PresetConfig): SheetPreset {
  const Toolbar = toolbarComponent(config);
  const PlayHeader = playHeaderComponent(config);
  const PlayControls = playControlsComponent(config);
  return {
    templateId: config.templateId,
    Header: headerComponent(config),
    ...(Toolbar === undefined ? {} : { Toolbar }),
    ...(PlayHeader === undefined ? {} : { PlayHeader }),
    ...(PlayControls === undefined ? {} : { PlayControls }),
    sections: config.pieces
      .filter(
        (piece) => piece.key !== config.header.trailing && piece.key !== config.header.toolbar,
      )
      .map((piece) => ({ key: piece.key, Component: pieceComponent(piece) })),
    ...(config.layout === undefined ? {} : { layout: config.layout }),
    ...(config.narrowLayout === undefined ? {} : { narrowLayout: config.narrowLayout }),
    ...(config.narrowBelowWidth === undefined ? {} : { narrowBelowWidth: config.narrowBelowWidth }),
    ...(config.tabs === undefined ? {} : { tabs: config.tabs }),
    ...(config.tabs === undefined
      ? {}
      : { fieldTabs: fieldTabDeclarations(config.tabs, config.pieces) }),
    ...(config.fieldTabPrimaries === undefined
      ? {}
      : { fieldTabPrimaries: config.fieldTabPrimaries }),
    ...(config.defaultTab === undefined ? {} : { defaultTab: config.defaultTab }),
    columnsClassName: 'lg-preset__columns--compose',
    ...(config.helpBoxed === undefined ? {} : { helpBoxed: config.helpBoxed }),
    hasRollMode: config.pieces.some((piece) => piece.kind === 'rollMode'),
  };
}
