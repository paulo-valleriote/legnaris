import { useState } from 'react';
import { message, messageWith } from '../l10n/strings';
import type { MessageKey } from '../l10n/strings';

export const STRENGTH_MIN = 8;
export const STRENGTH_MAX = 20;
export const HP_MAX = 24;
export const SLOTS_MAX = 4;

const STRENGTH_START = 12;
export const HP_START = 17;
export const SLOTS_START = 3;
const PROFICIENCY_BONUS = 2;
const CARRY_PER_POINT = 15;

export interface Derived {
  readonly modifier: number;
  readonly attack: number;
  readonly carry: number;
}

export function deriveFromStrength(strength: number): Derived {
  const modifier = Math.floor((strength - 10) / 2);
  return {
    modifier,
    attack: modifier + PROFICIENCY_BONUS,
    carry: strength * CARRY_PER_POINT,
  };
}

export function signed(value: number): string {
  return value >= 0 ? `+${value}` : `${value}`;
}

export function heroTitleLines(title: string): readonly [string, string] {
  const splitAt = title.indexOf('. ') + 1;
  if (splitAt <= 0) {
    return [title, ''];
  }
  return [title.slice(0, splitAt), title.slice(splitAt + 1)];
}

interface Ability {
  readonly id: string;
  readonly name: MessageKey;
  readonly abbr: MessageKey;
  readonly score: number;
}

const ABILITIES: readonly Ability[] = [
  {
    id: 'str',
    name: 'landing.heroSheetStrength',
    abbr: 'sheet.play.ability.strength',
    score: STRENGTH_START,
  },
  {
    id: 'dex',
    name: 'landing.heroSheetDexterity',
    abbr: 'sheet.play.ability.dexterity',
    score: 10,
  },
  {
    id: 'con',
    name: 'landing.heroSheetConstitution',
    abbr: 'sheet.play.ability.constitution',
    score: 14,
  },
  {
    id: 'int',
    name: 'landing.heroSheetIntelligence',
    abbr: 'sheet.play.ability.intelligence',
    score: 11,
  },
  { id: 'wis', name: 'landing.heroSheetWisdom', abbr: 'sheet.play.ability.wisdom', score: 16 },
  {
    id: 'cha',
    name: 'landing.heroSheetCharisma',
    abbr: 'sheet.play.ability.charisma',
    score: 13,
  },
];

interface DerivedRow {
  readonly id: string;
  readonly label: MessageKey;
  readonly value: string;
}

interface DerivedFlash {
  readonly changed: readonly string[];
  readonly counts: Readonly<Record<string, number>>;
}

function derivedRows(strength: number): readonly DerivedRow[] {
  const derived = deriveFromStrength(strength);
  return [
    { id: 'save', label: 'landing.heroSheetStrengthSave', value: signed(derived.modifier) },
    { id: 'athletics', label: 'landing.heroSheetAthletics', value: signed(derived.modifier) },
    { id: 'attack', label: 'landing.heroSheetAttack', value: signed(derived.attack) },
    {
      id: 'carry',
      label: 'landing.heroSheetCarry',
      value: messageWith('landing.heroSheetCarryValue', { count: derived.carry }),
    },
  ];
}

export function changedRowIds(from: number, to: number): readonly string[] {
  const previous = new Map(derivedRows(from).map((row) => [row.id, row.value]));
  return derivedRows(to)
    .filter((row) => previous.get(row.id) !== row.value)
    .map((row) => row.id);
}

function clamp(value: number, min: number, max: number): number {
  return Math.min(max, Math.max(min, value));
}

export function HeroSheet() {
  const [strength, setStrength] = useState(STRENGTH_START);
  const [hitPoints, setHitPoints] = useState(HP_START);
  const [slots, setSlots] = useState(SLOTS_START);
  const [flash, setFlash] = useState<DerivedFlash>({ changed: [], counts: {} });
  const [announcement, setAnnouncement] = useState('');

  const rows = derivedRows(strength);

  const announce = (nextHitPoints: number, nextSlots: number) => {
    setAnnouncement(
      messageWith('landing.heroSheetAnnounce', {
        hp: nextHitPoints,
        max: HP_MAX,
        slots: nextSlots,
        slotsMax: SLOTS_MAX,
      }),
    );
  };

  const stepStrength = (delta: number) => {
    const next = clamp(strength + delta, STRENGTH_MIN, STRENGTH_MAX);
    if (next === strength) {
      return;
    }
    const changed = changedRowIds(strength, next);
    setStrength(next);
    setFlash((current) => {
      const counts = { ...current.counts };
      for (const id of changed) {
        counts[id] = (counts[id] ?? 0) + 1;
      }
      return { changed, counts };
    });
  };

  const lowerStrength = () => stepStrength(-1);

  const raiseStrength = () => stepStrength(1);

  const changeHitPoints = (delta: number) => {
    const next = clamp(hitPoints + delta, 0, HP_MAX);
    if (next === hitPoints) {
      return;
    }
    setHitPoints(next);
    announce(next, slots);
  };

  const spendSlot = () => {
    if (slots <= 0) {
      return;
    }
    const next = slots - 1;
    setSlots(next);
    announce(hitPoints, next);
  };

  const longRest = () => {
    setHitPoints(HP_MAX);
    setSlots(SLOTS_MAX);
    announce(HP_MAX, SLOTS_MAX);
  };

  const hitPointPercent = (hitPoints / HP_MAX) * 100;

  return (
    <div
      className="lg-hero-sheet"
      role="group"
      aria-label={message('landing.heroSheetLabel')}
      data-testid="landing-hero-sheet"
    >
      <div className="lg-hero-sheet__column">
        <p className="lg-hero-sheet__character">
          <span className="lg-hero-sheet__name">{message('landing.heroSheetCharacter')}</span>
          <span className="lg-hero-sheet__level">{message('landing.heroSheetLevel')}</span>
        </p>
        <ul
          className="lg-hero-sheet__abilities"
          aria-label={message('landing.heroSheetAbilitiesLabel')}
        >
          {ABILITIES.map((ability) => {
            const score = ability.id === 'str' ? strength : ability.score;
            const modifier = deriveFromStrength(score).modifier;
            return (
              <li
                className={`lg-hero-sheet__ability${
                  ability.id === 'str' ? ' lg-hero-sheet__ability--selected' : ''
                }`}
                key={ability.id}
                aria-label={messageWith('landing.heroSheetAbilityValue', {
                  ability: message(ability.name),
                  score,
                  modifier: signed(modifier),
                })}
                data-testid={`landing-hero-sheet-ability-${ability.id}`}
                data-selected={ability.id === 'str' ? 'true' : undefined}
              >
                <span className="lg-hero-sheet__ability-label" aria-hidden="true">
                  {message(ability.abbr)}
                </span>
                <span className="lg-hero-sheet__ability-score" aria-hidden="true">
                  {score}
                </span>
                <span className="lg-hero-sheet__ability-modifier" aria-hidden="true">
                  {signed(modifier)}
                </span>
              </li>
            );
          })}
        </ul>
        <div className="lg-hero-sheet__stepper">
          <button
            type="button"
            className="lg-hero-sheet__step"
            aria-label={message('landing.heroSheetLower')}
            aria-disabled={strength <= STRENGTH_MIN || undefined}
            onClick={lowerStrength}
          >
            {message('landing.heroSheetLowerGlyph')}
          </button>
          <button
            type="button"
            className="lg-hero-sheet__step"
            aria-label={message('landing.heroSheetRaise')}
            aria-disabled={strength >= STRENGTH_MAX || undefined}
            onClick={raiseStrength}
          >
            {message('landing.heroSheetRaiseGlyph')}
          </button>
          <span className="lg-hero-sheet__hint">{message('landing.heroSheetHint')}</span>
        </div>
      </div>

      <div className="lg-hero-sheet__column">
        <h2 className="lg-hero-sheet__follows">{message('landing.heroSheetFollows')}</h2>
        <dl
          className="lg-hero-sheet__rows"
          aria-live="polite"
          data-testid="landing-hero-sheet-follows"
        >
          {rows.map((row) => (
            <div className="lg-hero-sheet__row" key={row.id}>
              <dt className="lg-hero-sheet__row-label">{message(row.label)}</dt>
              <dd
                className={`lg-hero-sheet__row-value${
                  flash.changed.includes(row.id) ? ' lg-hero-sheet__row-value--flash' : ''
                }`}
                key={`${row.id}-${flash.counts[row.id] ?? 0}`}
                data-testid={`landing-hero-sheet-${row.id}`}
              >
                {row.value}
              </dd>
            </div>
          ))}
        </dl>
      </div>

      <div className="lg-hero-sheet__column">
        <h2 className="lg-hero-sheet__hp-title">{message('sheet.play.hitPoints')}</h2>
        <p className="lg-hero-sheet__hp-line">
          <span className="lg-hero-sheet__hp-value" data-testid="landing-hero-sheet-hp">
            {hitPoints}
          </span>
          <span className="lg-hero-sheet__hp-total">
            {messageWith('landing.heroSheetHitPointsOf', { max: HP_MAX })}
          </span>
        </p>
        <div className="lg-hero-sheet__hp-bar" aria-hidden="true">
          <div className="lg-hero-sheet__hp-fill" style={{ width: `${hitPointPercent}%` }} />
        </div>
        <div className="lg-hero-sheet__hp-actions">
          <button
            type="button"
            className="lg-hero-sheet__hp-button lg-hero-sheet__hp-button--down"
            aria-label={message('landing.heroSheetDamage5')}
            aria-disabled={hitPoints <= 0 || undefined}
            onClick={() => changeHitPoints(-5)}
          >
            {message('sheet.play.damage5Short')}
          </button>
          <button
            type="button"
            className="lg-hero-sheet__hp-button lg-hero-sheet__hp-button--down"
            aria-label={message('landing.heroSheetDamage1')}
            aria-disabled={hitPoints <= 0 || undefined}
            onClick={() => changeHitPoints(-1)}
          >
            {message('sheet.play.damage1Short')}
          </button>
          <button
            type="button"
            className="lg-hero-sheet__hp-button lg-hero-sheet__hp-button--up"
            aria-label={message('landing.heroSheetHeal1')}
            aria-disabled={hitPoints >= HP_MAX || undefined}
            onClick={() => changeHitPoints(1)}
          >
            {message('sheet.play.heal1Short')}
          </button>
          <button
            type="button"
            className="lg-hero-sheet__hp-button lg-hero-sheet__hp-button--up"
            aria-label={message('landing.heroSheetHeal5')}
            aria-disabled={hitPoints >= HP_MAX || undefined}
            onClick={() => changeHitPoints(5)}
          >
            {message('sheet.play.heal5Short')}
          </button>
        </div>
        <div className="lg-hero-sheet__slots">
          <div className="lg-hero-sheet__slots-group">
            <span className="lg-hero-sheet__slots-label">{message('sheet.play.spellSlots')}</span>
            <button
              type="button"
              className="lg-hero-sheet__pips"
              aria-label={messageWith('landing.heroSheetSlotSpend', {
                slots,
                slotsMax: SLOTS_MAX,
              })}
              aria-disabled={slots <= 0 || undefined}
              onClick={spendSlot}
            >
              {Array.from({ length: SLOTS_MAX }, (_value, index) => (
                <span
                  className={`lg-hero-sheet__pip${
                    index < slots ? ' lg-hero-sheet__pip--filled' : ''
                  }`}
                  key={index}
                  data-testid="landing-hero-sheet-pip"
                  data-filled={index < slots ? 'true' : 'false'}
                  aria-hidden="true"
                />
              ))}
            </button>
          </div>
          <button type="button" className="lg-hero-sheet__rest" onClick={longRest}>
            {message('landing.heroSheetLongRest')}
          </button>
        </div>
        <p className="lg-landing__visually-hidden" role="status" aria-live="polite">
          {announcement}
        </p>
      </div>
    </div>
  );
}
