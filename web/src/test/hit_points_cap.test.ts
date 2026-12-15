import { describe, expect, it } from 'vitest';
import { valueAtPath } from '../api/models/sheet';
import { FIFTH_DEMO_SHEET, FIFTH_DEMO_TEMPLATE } from '../landing/fifth_demo_character';
import { createDemoEditStore } from '../landing/demo_store';
import { templateDerivation } from '../landing/template_derivation';
import { capHitPoints, capsFromResult } from '../sheet/hit_points_cap';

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

describe('the hit point ceiling (LGN-653)', () => {
  it('Happy path: a current value above the maximum becomes the maximum', () => {
    const data = { combat: { hp: { current: 999, max: 24 } } };

    expect(capHitPoints(data)).toEqual(new Map([['combat.hp.current', 24]]));
    expect(data.combat.hp.current).toBe(24);
  });

  it('Edge: a value at or under the maximum is left alone', () => {
    const data = { combat: { hp: { current: 24, max: 24 } } };

    expect(capHitPoints(data).size).toBe(0);
    expect(data.combat.hp.current).toBe(24);
  });

  it('Edge: a missing or zero maximum caps nothing', () => {
    const data = { combat: { hp: { current: 40, max: 0 } } };

    expect(capHitPoints(data).size).toBe(0);
    expect(data.combat.hp.current).toBe(40);
  });

  it('Edge: the stat block shape (hitPoints.current and hitPoints.maximum) is capped too', () => {
    const data = { hitPoints: { current: 50, maximum: 30 } };

    expect(capHitPoints(data)).toEqual(new Map([['hitPoints.current', 30]]));
    expect(data.hitPoints.current).toBe(30);
  });

  it('Happy path: a sent value above the maximum that came back at it is reported', () => {
    const sent = { combat: { hp: { current: 999 } } };
    const saved = { combat: { hp: { current: 24, max: 24 } } };

    expect(capsFromResult((path) => valueAtPath(sent, path), saved)).toEqual(
      new Map([['combat.hp.current', 24]]),
    );
  });

  it('Edge: a server that kept the sent value reports nothing', () => {
    const sent = { combat: { hp: { current: 999 } } };
    const saved = { combat: { hp: { current: 999, max: 24 } } };

    expect(capsFromResult((path) => valueAtPath(sent, path), saved).size).toBe(0);
  });

  it('Edge: a maximum that dropped below the current value is reported when the server lowers it', () => {
    const before = { combat: { hp: { current: 20 } } };
    const saved = { combat: { hp: { current: 18, max: 18 } } };

    expect(capsFromResult((path) => valueAtPath(before, path), saved)).toEqual(
      new Map([['combat.hp.current', 18]]),
    );
  });
});

describe('the demo applies the hit point ceiling to typed values (LGN-653)', () => {
  it('Happy path: typing a current value above the maximum shows the maximum with a notice', () => {
    const store = openDemo();
    const max = read(store, 'combat.hp.max') as number;

    store.setPath('combat.hp.current', 999);

    expect(read(store, 'combat.hp.current')).toBe(max);
    expect(store.getState().capped?.get('combat.hp.current')).toBe(max);
  });

  it('Edge: a value at or under the maximum shows no notice', () => {
    const store = openDemo();
    const max = read(store, 'combat.hp.max') as number;

    store.setPath('combat.hp.current', max - 1);

    expect(read(store, 'combat.hp.current')).toBe(max - 1);
    expect(store.getState().capped?.size ?? 0).toBe(0);
  });

  it('Edge: a derived maximum that falls on preview lowers the current value with a notice', async () => {
    const store = openDemo();
    const before = read(store, 'combat.hp.max') as number;

    store.setPath('abilities.constitution.score', 3);
    await store.preview();

    const max = read(store, 'combat.hp.max') as number;
    expect(max).toBeLessThan(before);
    expect(read(store, 'combat.hp.current')).toBe(max);
    expect(store.getState().capped?.get('combat.hp.current')).toBe(max);
  });

  it('Edge: the notice describes only the latest write', () => {
    const store = openDemo();

    store.setPath('combat.hp.current', 999);
    store.setPath('identity.name', 'Ysolde');

    expect(store.getState().capped?.size ?? 0).toBe(0);
  });
});
