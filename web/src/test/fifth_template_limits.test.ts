import { describe, expect, it } from 'vitest';
import vendoredTemplate from '../landing/fifth_character_template.json';

type Schema = { integer?: boolean; allowed?: number[]; min?: number; max?: number };
type FieldNode = { schema?: Schema; children?: Record<string, FieldNode> };

const fields = (vendoredTemplate as unknown as { data: { fields: Record<string, FieldNode> } }).data
  .fields;

function schemaAt(...path: string[]): Schema {
  let node: FieldNode | undefined = { children: fields };
  for (const key of path) {
    node = node?.children?.[key];
  }
  if (!node?.schema) {
    throw new Error(`no schema at ${path.join('.')}`);
  }
  return node.schema;
}

describe('5E character declared limits in the vendored copy', () => {
  it('Happy path: the primary Hit Die size declares 6, 8, 10 and 12 as the allowed sizes', () => {
    const size = schemaAt('hitDice', 'primary', 'size');
    expect(size.integer).toBe(true);
    expect(size.allowed).toEqual([6, 8, 10, 12]);
    expect(size.min).toBe(6);
    expect(size.max).toBe(12);
  });

  it('Happy path: attribute scores are whole numbers between 1 and 30', () => {
    const strength = schemaAt('abilities', 'strength', 'score');
    expect(strength.integer).toBe(true);
    expect(strength.min).toBe(1);
    expect(strength.max).toBe(30);
  });

  it('Edge: the level is a whole number between 1 and 20', () => {
    const level = schemaAt('identity', 'level');
    expect(level.integer).toBe(true);
    expect(level.min).toBe(1);
    expect(level.max).toBe(20);
  });

  it('Edge: a resource holds up to 100, the Lay On Hands of a level 20 Paladin', () => {
    for (const field of ['max', 'used']) {
      const schema = fields.resources.children?.list as unknown as {
        list: { shape: Record<string, FieldNode> };
      };
      expect(schema.list.shape[field].schema?.max).toBe(100);
    }
  });

  it('Error: a Hit Die size of 7 is not in the declared list', () => {
    expect(schemaAt('hitDice', 'primary', 'size').allowed).not.toContain(7);
  });

  it('Error: current hit points declare the 0 to 1000 bounds, so a value above them is refused', () => {
    const current = schemaAt('combat', 'hp', 'current');
    expect(current.integer).toBe(true);
    expect(current.min).toBe(0);
    expect(current.max).toBe(1000);
  });
});
