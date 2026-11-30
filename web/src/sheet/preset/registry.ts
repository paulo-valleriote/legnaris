import type { TemplateDetail } from '../../api/models/template';
import { presetFromConfig } from './compose/adapter';
import { fifthCharacterConfig } from './compose/configs/fifth_character';
import { fifthStatBlockConfig } from './compose/configs/fifth_stat_block';
import { horrorConfig } from './compose/configs/horror';
import type { PresetConfig } from './compose/types';
import type { SheetPreset } from './types';

export const PRESET_CONFIGS: readonly PresetConfig[] = [
  fifthCharacterConfig,
  fifthStatBlockConfig,
  horrorConfig,
];

export function presetFor(
  template: TemplateDetail,
  configs: readonly PresetConfig[] = PRESET_CONFIGS,
): SheetPreset | undefined {
  const config = configs.find((entry) => entry.templateId === template.id);
  return config === undefined ? undefined : presetFromConfig(config);
}
