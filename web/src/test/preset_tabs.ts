import { fireEvent, screen } from '@testing-library/react';
import { fifthCharacterConfig } from '../sheet/preset/compose/configs/fifth_character';
import type { PresetLayoutBlock } from '../sheet/preset/types';
import { message } from '../l10n/strings';

function blockSections(block: PresetLayoutBlock): readonly string[] {
  return 'columns' in block ? block.columns.flat() : block.sections;
}

export function tabLabelHolding(pieceKey: string): string | undefined {
  const tab = fifthCharacterConfig.tabs?.find((entry) =>
    entry.blocks.some((block) => blockSections(block).includes(pieceKey)),
  );
  return tab === undefined ? undefined : message(tab.label);
}

export function openTabHolding(path: string): void {
  const root = path.split('.')[0] ?? path;
  const label = tabLabelHolding(root);
  if (label === undefined) {
    return;
  }
  const button = screen.queryByRole('tab', { name: label });
  if (button !== null && button.getAttribute('aria-selected') !== 'true') {
    fireEvent.click(button);
  }
}

export function openTab(label: string): void {
  const button = screen.getByRole('tab', { name: (name) => name.startsWith(label) });
  if (button.getAttribute('aria-selected') !== 'true') {
    fireEvent.click(button);
  }
}

export function fieldElement(path: string): HTMLElement {
  const find = () => document.querySelector<HTMLElement>(`[data-field-path="${path}"]`);
  let found = find();
  if (found === null) {
    openTabHolding(path);
    found = find();
  }
  if (found === null) {
    throw new Error(`missing field ${path}`);
  }
  return found;
}
