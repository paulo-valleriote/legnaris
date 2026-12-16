import { describe, expect, it } from 'vitest';
import { valueAtPath } from '../api/models/sheet';
import { FIFTH_DEMO_SHEET, FIFTH_DEMO_TEMPLATE } from '../landing/fifth_demo_character';
import { createDemoRuntime } from '../landing/demo_provider';
import { templateDerivation, templateResetCascade } from '../landing/template_derivation';
import { pendingCount } from '../sheet/sheet_edit';

const DERIVE = templateDerivation(FIFTH_DEMO_TEMPLATE);

const RESOURCE = Object.keys(
  (FIFTH_DEMO_SHEET.data.resources as { list: Record<string, unknown> }).list,
)[0] as string;

function demoData(): Record<string, unknown> {
  return structuredClone(FIFTH_DEMO_SHEET.data) as Record<string, unknown>;
}

function action(id: string) {
  const found = FIFTH_DEMO_TEMPLATE.actions?.find((entry) => entry.id === id);
  if (found === undefined) throw new Error(`missing ${id}`);
  return found;
}

describe('the demo long rest matches the sheet rules (LGN-633)', () => {
  it('Happy path: long rest restores hit points, clears spent spell slots, lowers exhaustion and recharges long-rest resources', () => {
    const data = demoData();
    const max = valueAtPath(data, 'combat.hp.max');
    const set = (path: string, value: unknown) => {
      const parts = path.split('.');
      let node = data as Record<string, unknown>;
      for (const key of parts.slice(0, -1)) node = node[key] as Record<string, unknown>;
      node[parts[parts.length - 1] as string] = value;
    };
    set('combat.hp.current', 5);
    set('exhaustion.level', 2);
    const list = (data.resources as { list: Record<string, Record<string, number>> }).list;
    list[RESOURCE]!.used = 1;

    const cascade = templateResetCascade(FIFTH_DEMO_TEMPLATE, data, 'long_rest');

    expect(valueAtPath(cascade, 'combat.hp.current')).toBe(max);
    expect(valueAtPath(cascade, 'spellcasting.slot1.spent')).toBe(0);
    expect(valueAtPath(cascade, 'exhaustion.level')).toBe(1);
    expect(valueAtPath(cascade, `resources.list.${RESOURCE}.used`)).toBe(0);
  });

  it('Edge: long rest clears death saves', () => {
    const data = demoData();
    const status = data.status as { deathSaves: { successes: number; failures: number } };
    status.deathSaves.successes = 2;
    status.deathSaves.failures = 1;
    const cascade = templateResetCascade(FIFTH_DEMO_TEMPLATE, data, 'long_rest');

    expect(valueAtPath(cascade, 'status.deathSaves.successes')).toBe(0);
    expect(valueAtPath(cascade, 'status.deathSaves.failures')).toBe(0);
  });

  it('Edge: short rest keeps hit points and spell slots, and only resets short-rest resources', () => {
    const data = demoData();
    const set = (path: string, value: unknown) => {
      const parts = path.split('.');
      let node = data as Record<string, unknown>;
      for (const key of parts.slice(0, -1)) node = node[key] as Record<string, unknown>;
      node[parts[parts.length - 1] as string] = value;
    };
    set('combat.hp.current', 5);
    const cascade = templateResetCascade(FIFTH_DEMO_TEMPLATE, data, 'short_rest');

    expect(Object.keys(cascade)).not.toContain('combat');
    expect((cascade.spellcasting as Record<string, unknown>).slot1).toBeUndefined();
    expect(valueAtPath(cascade, 'spellcasting.pact.used')).toBe(0);
  });

  it('Edge: the rest actions are the template actions, with the labels the sheet shows', () => {
    expect(action('long_rest').label).toBe('Long rest');
    expect(action('short_rest').label).toBe('Short rest');
  });
});

describe('the demo rest buttons apply on the open demo, saving nothing (LGN-633)', () => {
  it('Happy path: the preset reset binding applies a rest on the demo and leaves no pending work', async () => {
    const runtime = createDemoRuntime(FIFTH_DEMO_TEMPLATE, FIFTH_DEMO_SHEET, DERIVE);
    const reset = runtime.preset.reset;
    expect(reset).toBeDefined();
    const store = runtime.preset.store;
    store.setPath('combat.hp.current', 5);
    expect(pendingCount(store.getState())).toBeGreaterThan(0);

    const cascade = await reset!.run(action('long_rest'), 'req-1');
    reset!.onApplied(action('long_rest'), cascade);

    expect(valueAtPath(store.getState().data, 'combat.hp.current')).toBe(
      valueAtPath(store.getState().data, 'combat.hp.max'),
    );
    expect(pendingCount(store.getState())).toBe(0);
  });
});
