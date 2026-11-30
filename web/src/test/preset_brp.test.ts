import { describe, expect, it } from 'vitest';
import { brpOutcome, damageBonus } from '../sheet/preset/compose/brp';
import { configPathErrors } from '../sheet/preset/compose/config_paths';
import { horrorConfig } from '../sheet/preset/compose/configs/horror';
import { horrorTemplate } from './horror_fixtures';

describe('BRP roll-under (LGN-453)', () => {
  it('Happy path: a roll under a twentieth of the skill is critical and under a fifth is special', () => {
    expect(brpOutcome(1, 50).tone).toBe('critical');
    expect(brpOutcome(3, 50).tone).toBe('critical');
    expect(brpOutcome(4, 50).tone).toBe('special');
    expect(brpOutcome(10, 50).tone).toBe('special');
  });

  it('Happy path: at or under the skill is success and above it is failure', () => {
    expect(brpOutcome(11, 50).tone).toBe('success');
    expect(brpOutcome(50, 50).tone).toBe('success');
    expect(brpOutcome(51, 50).tone).toBe('failure');
    expect(brpOutcome(98, 50).tone).toBe('failure');
  });

  it('Edge: 99 and 00 are a fumble whatever the skill', () => {
    expect(brpOutcome(99, 100).tone).toBe('fumble');
    expect(brpOutcome(100, 100).tone).toBe('fumble');
  });

  it('Edge: a skill of zero can only fail or fumble', () => {
    expect(brpOutcome(1, 0).tone).toBe('failure');
    expect(brpOutcome(99, 0).tone).toBe('fumble');
  });

  it('Happy path: the damage bonus follows the STR+SIZ bands', () => {
    expect(damageBonus(12)).toBe('-1D6');
    expect(damageBonus(13)).toBe('-1D4');
    expect(damageBonus(17)).toBe('0');
    expect(damageBonus(25)).toBe('+1D4');
    expect(damageBonus(33)).toBe('+1D6');
    expect(damageBonus(41)).toBe('+2D6');
    expect(damageBonus(105)).toBe('+6D6');
    expect(damageBonus(121)).toBe('+7D6');
  });

  it('Happy path: the horror preset config only names paths the template has', () => {
    expect(configPathErrors(horrorConfig, horrorTemplate())).toEqual([]);
  });
});
