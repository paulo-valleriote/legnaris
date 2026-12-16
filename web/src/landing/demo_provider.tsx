import { useEffect, useRef, useState } from 'react';
import type { ReactNode } from 'react';
import type { Sheet } from '../api/models/sheet';
import type { TemplateDetail } from '../api/models/template';
import { buildSections, rowKey } from '../engine/field_grouping';
import { fieldLabelFromFields } from '../sheet/dice_label';
import { createDiceStore } from '../sheet/dice_store';
import { DiceProvider } from '../sheet/dice_row';
import type { DiceContextValue } from '../sheet/dice_row';
import {
  checkExpression,
  checkSectionExpression,
  diceSchemaFromFields,
  diceSectionRows,
  templateDiceDefaults,
  templateDiceMarking,
} from '../sheet/dice_view';
import type { PresetContextValue, PresetResetBinding } from '../sheet/preset/preset_context';
import { PresetProvider } from '../sheet/preset/preset_context';
import type { DemoDerivation } from './demo_store';
import { templateResetCascade } from './template_derivation';
import { createDemoEditStore } from './demo_store';

type DemoPresetValue = Pick<PresetContextValue, 'store' | 'template' | 'sheet' | 'dice' | 'reset'>;

interface DemoRuntime {
  readonly preset: DemoPresetValue;
  readonly dice: DiceContextValue;
}

export function createDemoRuntime(
  template: TemplateDetail,
  sheet: Sheet,
  derive: DemoDerivation,
): DemoRuntime {
  const store = createDemoEditStore(template, sheet, derive);
  const reset: PresetResetBinding = {
    run: (action) =>
      Promise.resolve(templateResetCascade(template, store.getState().data, action.id)),
    onApplied: (_action, cascade) => {
      store.applyReset(cascade);
    },
    refresh: () => Promise.resolve(),
  };
  const sections = buildSections(template.fields);
  const schema = diceSchemaFromFields(template.fields);
  const sectionRows = diceSectionRows(template.fields);
  const check = (target: 'row' | 'section', key: string, expression: string) =>
    target === 'row'
      ? checkExpression(expression, schema, key)
      : checkSectionExpression(expression, schema, sectionRows.get(key) ?? []);
  const diceStore = createDiceStore({ edit: store, check });
  const dice: DiceContextValue = {
    store: diceStore,
    schema,
    check,
    defaults: templateDiceDefaults(template.dice, template.fields),
    rowKeys: new Set(sections.flatMap((section) => section.rows.map(rowKey))),
    sectionRows,
    notD20: templateDiceMarking(template.dice, template.fields),
    labelForPath: fieldLabelFromFields(template.fields),
    savedValues: () => store.getState().data,
    draftValues: () => store.getPendingDelta(),
  };

  return {
    preset: { store, template, sheet, dice, reset },
    dice,
  };
}

export function DemoProvider({
  children,
  onInteract,
  template,
  sheet,
  derive,
  editing = true,
}: {
  readonly children: ReactNode;
  readonly onInteract?: () => void;
  readonly template: TemplateDetail;
  readonly sheet: Sheet;
  readonly derive: DemoDerivation;
  readonly editing?: boolean;
}) {
  const [runtime] = useState(() => createDemoRuntime(template, sheet, derive));
  const onInteractRef = useRef(onInteract);

  useEffect(() => {
    onInteractRef.current = onInteract;
  }, [onInteract]);

  useEffect(() => {
    const store = runtime.preset.store;
    let revision = store.getState().revision;
    return store.subscribe(() => {
      const next = store.getState().revision;
      if (next !== revision) {
        revision = next;
        onInteractRef.current?.();
      }
    });
  }, [runtime]);

  return (
    <PresetProvider {...runtime.preset} groupHeadingLevel={3} editing={editing}>
      <DiceProvider value={runtime.dice} onRoll={onInteract}>
        {children}
      </DiceProvider>
    </PresetProvider>
  );
}
