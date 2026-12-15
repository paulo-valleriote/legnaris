import { describe, expect, it } from 'vitest';
import { valueAtPath } from '../api/models/sheet';
import { FIFTH_DEMO_SHEET, FIFTH_DEMO_TEMPLATE } from '../landing/fifth_demo_character';
import { createDemoEditStore } from '../landing/demo_store';
import { templateDerivation } from '../landing/template_derivation';
import { pendingCount } from '../sheet/sheet_edit';
import { orderedRecords } from '../engine/row_identity';

function openDemo() {
  return createDemoEditStore(
    FIFTH_DEMO_TEMPLATE,
    FIFTH_DEMO_SHEET,
    templateDerivation(FIFTH_DEMO_TEMPLATE),
  );
}

function read(store: ReturnType<typeof openDemo>, path: string): unknown {
  return valueAtPath(store.getState().data, path);
}

describe('the demo edit store', () => {
  it('Happy path: it seeds the 5E character with no pending work', () => {
    const store = openDemo();

    expect(read(store, 'identity.name')).toBe('Ysolde Ashgrave');
    expect(read(store, 'abilities.wisdom.score')).toBe(16);
    expect(read(store, 'abilities.wisdom.mod')).toBe(3);
    expect(read(store, 'saves.wisdom.total')).toBe(5);
    expect(store.getState().editedPaths.size).toBe(0);
    expect(pendingCount(store.getState())).toBe(0);
    expect(store.getState().defaults).not.toBe(store.getState().data);
  });

  it('Happy path: editing an ability score recomputes every derived value locally', async () => {
    const store = openDemo();

    store.setPath('abilities.wisdom.score', 18);
    await store.preview();

    expect(read(store, 'abilities.wisdom.score')).toBe(18);
    expect(read(store, 'abilities.wisdom.mod')).toBe(4);
    expect(read(store, 'saves.wisdom.total')).toBe(6);
    expect(read(store, 'spellcasting.saveDC')).toBe(14);
    expect(read(store, 'passive.perception')).toBe(14);
    expect(store.getState().editedPaths).toEqual(new Set(['abilities.wisdom.score']));
  });

  it('Edge: the derived writes never join the edited paths', async () => {
    const store = openDemo();

    store.setPath('abilities.dexterity.score', 18);
    await store.preview();

    expect(read(store, 'abilities.dexterity.mod')).toBe(4);
    expect(read(store, 'combat.initiative.total')).toBe(4);
    expect(store.getState().editedPaths.has('abilities.dexterity.mod')).toBe(false);
    expect(store.getState().editedPaths.has('combat.initiative.total')).toBe(false);
  });

  it('Edge: an out-of-range attribute stays visible but is flagged', () => {
    const store = openDemo();

    store.setPath('abilities.strength.score', 999);

    expect(read(store, 'abilities.strength.score')).toBe(999);
    expect(store.getState().invalidPaths.get('abilities.strength.score')).toBe(
      'Strength must be between 1 and 30.',
    );
  });

  it('Edge: a non-editable path is refused', () => {
    const store = openDemo();

    store.setPath('abilities.wisdom.mod', 9);

    expect(read(store, 'abilities.wisdom.mod')).toBe(3);
    expect(store.getState().editedPaths.size).toBe(0);
  });

  it('Happy path: a level change feeds the proficiency bonus and its dependents', async () => {
    const store = openDemo();

    store.setPath('identity.level', 5);
    await store.preview();

    expect(read(store, 'identity.proficiencyBonus')).toBe(3);
    expect(read(store, 'saves.wisdom.total')).toBe(6);
    expect(read(store, 'skills.insight.total')).toBe(6);
    expect(read(store, 'spellcasting.attack')).toBe(6);
    expect(read(store, 'spellcasting.saveDC')).toBe(14);
  });

  it('Happy path: hit points change without touching the derived values', () => {
    const store = openDemo();

    store.setPath('combat.hp.current', 19);

    expect(read(store, 'combat.hp.current')).toBe(19);
    expect(read(store, 'abilities.wisdom.mod')).toBe(3);
    expect(store.getState().editedPaths).toEqual(new Set(['combat.hp.current']));
  });

  it('Edge: a hit point change back to the stored value removes the edited path', () => {
    const store = openDemo();

    store.setPath('combat.hp.current', 19);
    store.setPath('combat.hp.current', 24);

    expect(read(store, 'combat.hp.current')).toBe(24);
    expect(store.getState().editedPaths.size).toBe(0);
    expect(store.getPendingDelta()).toEqual({});
    expect(pendingCount(store.getState())).toBe(0);
  });

  it('Happy path: a dice override lands in the demo block and marks dice pending', () => {
    const store = openDemo();

    store.setDice('row', 'abilities.wisdom.score', '1d20 + 2');

    expect(store.getState().dice.row['abilities.wisdom.score']).toBe('1d20 + 2');
    expect(store.getPendingDice()).toEqual({
      section: {},
      row: { 'abilities.wisdom.score': '1d20 + 2' },
    });
  });

  it('Happy path: save commits the local baseline and clears the pending work', async () => {
    const store = openDemo();
    store.setPath('abilities.wisdom.score', 18);

    await store.save();

    expect(store.getState().editedPaths.size).toBe(0);
    expect(pendingCount(store.getState())).toBe(0);
    expect(valueAtPath(store.getState().defaults, 'abilities.wisdom.score')).toBe(18);
    expect(read(store, 'abilities.wisdom.mod')).toBe(4);
  });

  it('Edge: the demo never throttles repeated saves', async () => {
    const store = openDemo();

    for (let hitPoints = 20; hitPoints < 25; hitPoints += 1) {
      store.setPath('combat.hp.current', hitPoints);
      await store.save();
    }

    expect(read(store, 'combat.hp.current')).toBe(24);
    expect(pendingCount(store.getState())).toBe(0);
  });

  it('Happy path: preview settles locally, applies the derived values and keeps the edit pending', async () => {
    const store = openDemo();
    store.setPath('abilities.wisdom.score', 18);
    const before = store.getState().data;

    await store.preview();

    expect(store.getState().data).not.toBe(before);
    expect(read(store, 'abilities.wisdom.mod')).toBe(4);
    expect(store.getState().previewedRevision).toBe(store.getState().revision);
    expect(store.getState().previewError).toBeUndefined();
    expect(store.getState().previewMarks?.recalculated.has('abilities.wisdom.mod')).toBe(true);
    expect(store.getState().previewMarks?.modified.has('abilities.wisdom.score')).toBe(true);
    expect(pendingCount(store.getState())).toBe(1);
  });

  it('Happy path: a derived value waits for Preview after a level edit (LGN-636)', async () => {
    const store = openDemo();

    store.setPath('abilities.wisdom.score', 18);

    expect(read(store, 'abilities.wisdom.mod')).toBe(3);
    expect(read(store, 'saves.wisdom.total')).toBe(5);
    expect(store.getState().previewMarks).toBeUndefined();

    await store.preview();

    expect(read(store, 'abilities.wisdom.mod')).toBe(4);
    expect(read(store, 'saves.wisdom.total')).toBe(6);
  });

  it('Happy path: exhaustion 2 lowers the speed only on Preview, as the real sheet does (LGN-636)', async () => {
    const store = openDemo();
    const before = read(store, 'combat.speed.total');

    store.setPath('exhaustion.level', 2);

    expect(read(store, 'combat.speed.total')).toBe(before);
    expect(store.getState().previewMarks).toBeUndefined();

    await store.preview();

    expect(read(store, 'combat.speed.total')).not.toBe(before);
    expect(store.getState().previewMarks?.recalculated.has('combat.speed.total')).toBe(true);
  });

  it('Happy path: save applies the derived values and clears the pending work (LGN-636)', async () => {
    const store = openDemo();
    store.setPath('abilities.wisdom.score', 18);

    await store.save();

    expect(read(store, 'abilities.wisdom.mod')).toBe(4);
    expect(store.getState().defaults).toEqual(store.getState().data);
    expect(pendingCount(store.getState())).toBe(0);
  });

  it('Edge: discard after Preview returns the derived values to the saved baseline (LGN-636)', async () => {
    const store = openDemo();
    store.setPath('abilities.wisdom.score', 18);
    await store.preview();

    store.discard();

    expect(read(store, 'abilities.wisdom.score')).toBe(16);
    expect(read(store, 'abilities.wisdom.mod')).toBe(3);
    expect(pendingCount(store.getState())).toBe(0);
  });

  it('Happy path: discard returns to the seed and clears the pending work', () => {
    const store = openDemo();
    store.setPath('abilities.wisdom.score', 18);
    store.setDice('row', 'abilities.wisdom.score', '1d20');

    store.discard();

    expect(read(store, 'abilities.wisdom.score')).toBe(16);
    expect(read(store, 'abilities.wisdom.mod')).toBe(3);
    expect(store.getState().editedPaths.size).toBe(0);
    expect(store.getState().dice).toEqual({ section: {}, row: {} });
    expect(pendingCount(store.getState())).toBe(0);
  });

  it('Happy path: a list row keeps its text edit and joins the pending work', () => {
    const store = openDemo();

    store.setPath('attacks.list.r00000000000000000000000000000001.name', 'Renamed attack');

    expect(read(store, 'attacks.list.r00000000000000000000000000000001.name')).toBe(
      'Renamed attack',
    );
    expect(store.getState().editedPaths).toEqual(
      new Set(['attacks.list.r00000000000000000000000000000001.name']),
    );
  });

  it('Happy path: a row quantity recomputes the line weight and the total weight', async () => {
    const store = openDemo();

    expect(read(store, 'inventory.totalWeight')).toBe(57);

    store.setPath('inventory.items.r00000000000000000000000000000006.quantity', 100);
    await store.preview();

    expect(read(store, 'inventory.items.r00000000000000000000000000000006.lineWeight')).toBe(5);
    expect(read(store, 'inventory.totalWeight')).toBe(61);
    expect(store.getState().editedPaths.has('inventory.totalWeight')).toBe(false);
  });

  it('Happy path: an attack Misc recomputes its to-hit', async () => {
    const store = openDemo();
    const path = 'attacks.list.r00000000000000000000000000000001';
    const before = read(store, `${path}.toHit`);

    store.setPath(`${path}.misc`, 5);
    await store.preview();

    expect(read(store, `${path}.misc`)).toBe(5);
    expect(read(store, `${path}.toHit`)).toBe(Number(before) + 5);
  });

  it('Happy path: an attack ability select writes every sibling and the to-hit follows', async () => {
    const store = openDemo();
    const path = 'attacks.list.r00000000000000000000000000000001';
    const before = Number(read(store, `${path}.toHit`));

    store.setExclusive(`${path}.abilityDexterity`, [
      `${path}.abilityStrength`,
      `${path}.abilityDexterity`,
    ]);
    await store.preview();

    expect(read(store, `${path}.abilityStrength`)).toBe(0);
    expect(read(store, `${path}.abilityDexterity`)).toBe(1);
    expect(read(store, `${path}.toHit`)).not.toBe(before);
  });

  it('Happy path: the attuned count follows the rows', async () => {
    const store = openDemo();

    store.setPath('inventory.items.r00000000000000000000000000000002.attuned', 1);
    await store.preview();
    store.setPath('inventory.items.r00000000000000000000000000000003.attuned', 1);
    await store.preview();

    expect(read(store, 'inventory.attuned')).toBe(2);
  });

  it('Edge: restore reads no local record and dispose leaves the state alone', async () => {
    const store = openDemo();

    await store.restore();
    store.dispose();

    expect(read(store, 'abilities.wisdom.score')).toBe(16);
    expect(pendingCount(store.getState())).toBe(0);
  });

  it('Edge: a fresh store never inherits the previous one', () => {
    const first = openDemo();
    first.setPath('abilities.wisdom.score', 18);

    const second = openDemo();

    expect(read(second, 'abilities.wisdom.score')).toBe(16);
    expect(read(second, 'abilities.wisdom.mod')).toBe(3);
  });
});

describe('the demo record lists (LGN-634)', () => {
  const ATTACKS = 'attacks.list';

  function records(store: ReturnType<typeof openDemo>): string[] {
    return orderedRecords(ATTACKS, store.getState().data).map((entry) => entry.id);
  }

  it('Happy path: add, move and remove rows in the attacks list', () => {
    const store = openDemo();
    const countBefore = records(store).length;

    const added = store.addRecord?.(ATTACKS);
    expect(added).toBeDefined();
    expect(records(store)).toHaveLength(countBefore + 1);

    expect(store.moveRecord?.(ATTACKS, added as string, -1)).toBeDefined();
    expect(records(store).at(-2)).toBe(added);

    store.removeRecord?.(ATTACKS, added as string);
    expect(records(store)).toHaveLength(countBefore);
  });

  it('Happy path: a new inventory row shows a line weight of 0 and leaves the total alone (LGN-634 P3)', () => {
    const store = openDemo();
    const totalBefore = valueAtPath(store.getState().data, 'inventory.totalWeight');

    const added = store.addRecord?.('inventory.items') as string;

    expect(valueAtPath(store.getState().data, `inventory.items.${added}.lineWeight`)).toBe(0);
    expect(valueAtPath(store.getState().data, 'inventory.totalWeight')).toBe(totalBefore);
  });

  it('Edge: moving the first row up does nothing', () => {
    const store = openDemo();
    const first = records(store)[0];
    expect(store.moveRecord?.(ATTACKS, first, -1)).toBeUndefined();
  });
});

describe('the demo derive seam', () => {
  it('Happy path: a supplied derive writes its values on the seed and every edit', () => {
    const derive = () => new Map([['abilities.wisdom.mod', 9]]);
    const store = createDemoEditStore(FIFTH_DEMO_TEMPLATE, FIFTH_DEMO_SHEET, derive);

    expect(valueAtPath(store.getState().data, 'abilities.wisdom.mod')).toBe(9);

    store.setPath('abilities.wisdom.score', 18);

    expect(valueAtPath(store.getState().data, 'abilities.wisdom.mod')).toBe(9);
    expect(store.getState().editedPaths).toEqual(new Set(['abilities.wisdom.score']));
  });

  it('Edge: an empty derivation keeps the stored saves.wisdom after an ability edit', () => {
    const store = createDemoEditStore(FIFTH_DEMO_TEMPLATE, FIFTH_DEMO_SHEET, () => new Map());

    store.setPath('abilities.wisdom.score', 18);

    expect(valueAtPath(store.getState().data, 'abilities.wisdom.score')).toBe(18);
    expect(valueAtPath(store.getState().data, 'abilities.wisdom.mod')).toBe(3);
    expect(valueAtPath(store.getState().data, 'saves.wisdom.total')).toBe(5);
    expect(store.getState().editedPaths).toEqual(new Set(['abilities.wisdom.score']));
  });

  it('Happy path: the template derivation recomputes the 5E modifiers and their dependents', async () => {
    const store = openDemo();

    store.setPath('abilities.wisdom.score', 18);
    await store.preview();

    expect(valueAtPath(store.getState().data, 'abilities.wisdom.mod')).toBe(4);
    expect(valueAtPath(store.getState().data, 'saves.wisdom.total')).toBe(6);
    expect(valueAtPath(store.getState().data, 'spellcasting.saveDC')).toBe(14);
  });
});
