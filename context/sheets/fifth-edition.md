# Sheets: Fifth-edition Templates

Part of [Sheets](../sheets.md).

### Fifth-edition Templates

`fifth_character_v1` and `fifth_stat_block_v1` share every field path below, so a later story
extends a Template without renaming a shared part. Both are `active` Templates of the `fifth` Game
system, carry `identity.name` as their Name leaf, and use the same static Section order: `identity`,
`abilities`, `saves`, `skills`, `exhaustion`, `passive`, `armor`. The character adds `hitDice`,
`spellcasting`, `combat`, `status` and `coins` after `armor`, then its Record Sections `attacks`,
`inventory`, `features`, `spells` and `resources`.

- **Identity** — `identity.name` (text, generatable); `identity.class`, `identity.subclass`,
  `identity.species` and `identity.background` (editable text, capped at 60 like the name,
  character only) are generatable with generation enums, and the subclass enum carries the empty
  option; `identity.level` (1–20, character only) or
  `identity.challengeRating` (0–30, fractional CRs entered as `0.125`, `0.25`, `0.5`) and the
  derived `identity.proficiencyBonus`. The character bonus is `2 + floor((level - 1) / 4)`; the
  stat block bonus is `2 + floor((max(CR, 1) - 1) / 4)`, so CR 0 and every fractional CR give +2.
  `identity.conceptNotes` (text, editable, 600 runes, character only) keeps the concept's role,
  history and cited items outside the fixed equipment package; it complements class, subclass,
  species and background, is written by the builder from `build.conceptNotes` and survives
  export/import with the rest of the data map.
  `identity.jackOfAllTrades` is a numeric 0/1 flag on the character only.
  `identity.size`, `identity.creatureType`, `identity.languages`, `identity.tools`,
  `identity.training` and `identity.pendingChoices` are editable text fields on the character;
  the builder fills them and the accept path keeps them because they are declared in the Template.
  The public landing demo uses `fifthDemoCharacterConfig`, the shared preset without the
  `identity.pendingChoices` field, so the demo stays a finished character while the real sheet
  keeps the choices.
  Known difference: the demo hides `identity.pendingChoices` because it is a finished character;
  the real sheet fills that field only for AI drafts with unresolved choices.
- **Abilities** — `abilities.<ability>.score` is entered (default 10) and
  `abilities.<ability>.mod` is `floor((score - 10) / 2)`.
- **Saves** — `saves.<ability>.prof` (numeric 0/1 flag), `.misc` (entered) and `.total`
  = modifier + prof × proficiency bonus + misc.
- **Skills** — all 18 SRD skills as `skills.<skill>.rank` (entered 0/1/2, never under `config`),
  `.misc` and `.total` = modifier + rank × proficiency bonus + misc. On the character,
  `identity.jackOfAllTrades` adds `floor(PB / 2)` to a rank-0 skill only; expertise (rank 2)
  doubles the bonus and never stacks with the half bonus. The stat block has no such flag.
- **Exhaustion** — `exhaustion.level` (entered 0–6) and the derived `exhaustion.penalty`
  = `-2 × level`. The penalty appears only inside the dice expression of the ability checks,
  saves and skills (`1d20 + @.mod` / `@.total + exhaustion.penalty`); no displayed total and no
  Passive Perception includes it.
- **Passive Perception** — `passive.perception` = 10 + `skills.perception.total` + the exclusive
  choice `perceptionChoice` (`choiceNone` is the default, `choiceAdvantage` +5,
  `choiceDisadvantage` −5). The choice never sets a Roll mode and the Section declares no dice.
- **Armor class** — the exclusive `armorChoice` group with `choiceNone` as the default,
  `choiceLight`, `choiceMedium`, `choiceHeavy`, `choiceBarbarian`, `choiceMonk` and, on the stat
  block, `choiceNatural`; plus `armor.base`, the numeric 0/1 `armor.shield` flag and `armor.misc`.
  `armor.armorClass` is the chosen base: none 10 + Dex, light base + Dex, medium base + min(Dex, 2)
  (a negative Dex still applies), heavy base, Barbarian 10 + Dex + Con, Monk 10 + Dex + Wis,
  natural base + Dex. The Shield adds +2 to every choice, except that a Monk with a Shield drops
  the Wisdom and uses 10 + Dex + 2; `armor.misc` stacks on top. The setup draws `armor.base` only
  while light, medium, heavy or natural armor is chosen, the choices the formula reads it for
  (LGN-600); none, Barbarian and Monk hide it and keep its value for when it applies again.
- **Hit Dice** — character only. `hitDice.primary.size` enters the class Hit Die size (4–12,
  default 8), `hitDice.primary.count` = `max(0, level − the extra counts)`, and each pool enters a
  `spent` behind a derived `remaining` = `max(0, count − spent)`: `hitDice.primary.spent`, and
  `hitDice.d6|d8|d10|d12.spent` for the multiclass `extra` counts (default 0, never generatable).
  Every pool rolls one die plus the Constitution modifier with ` min 1`:
  `1d{hitDice.primary.size} + abilities.constitution.mod min 1` for the primary pool (it reads the
  entered size) and `1d6|d8|d10|d12 + abilities.constitution.mod min 1` for an extra pool. The
  `hitDice` Section is marked as not a d20 test, so no Hit Die Row offers a Roll mode.
- **Spellcasting** — character only. The six `spellcasting.ability<Ability>` leaves are the
  exclusive `spellcastingAbility` group of numeric 0/1 flags; `spellcasting.abilityMod` selects the
  chosen ability's modifier, `spellcasting.attack` = ability modifier + PB and
  `spellcasting.saveDC` = 8 + ability modifier + PB. The spell attack Row rolls
  `1d20 + @ + exhaustion.penalty` and stays a d20 test; the save DC never includes Exhaustion.
  `spellcasting.preparedLimit` enters the prepared-spell limit. Levels 1–9 are `spellcasting.slotN`
  with an entered `total` and `spent` behind `remaining` = `max(0, total − spent)`; Pact Magic is
  `spellcasting.pact` with an entered `count`, `level` and `used` behind
  `remaining` = `max(0, count − used)`. Every spent and used entry stays an editable number leaf so
  a later rest action can zero it.
- **Combat (character)** — `combat.initiative.alert` (numeric 0/1 flag), `.misc` and `.total`
  = Dex mod + Alert × PB + misc; its Row dice is `1d20 + @.total + exhaustion.penalty`, and Jack
  of All Trades never applies. `combat.speed.base` and `.total` = base − 5 × Exhaustion − 10 when
  `armor.choiceHeavy` is chosen and the Strength score is below
  `combat.armorStrengthRequirement` (default 0 means no requirement, and a requirement left on
  other armor is ignored); there is no floor. `combat.hp.base`, `.perLevel`, `.misc`, `.current`
  and `.temp` are entered and `.max` = base + Con mod × level + per-level × level + misc.
  A new character starts with `current` = `max`; on an edit, a sheet that was full follows the new
  maximum, while a damaged sheet keeps its current value (and is clamped if the new maximum is
  lower). An edit that sends `current` explicitly is kept as sent (damage, healing or 0).
  Imported data keeps its current value, including 0. `combat.carryingCapacity` = Strength × 15.
- **Status (character)** — `status.xp` is entered independently of `identity.level`;
  `status.heroicInspiration` is a numeric 0/1 flag; `status.conditions.<condition>` has one
  numeric 0/1 flag for every SRD condition except Exhaustion, each label carrying its rule text;
  `status.deathSaves.successes` and `.failures` are entered 0–3 with the rule text on the Row, and
  the Row dice is `1d20 + exhaustion.penalty` because a death save is a d20 test.
- **Coins (character)** — `coins.cp`, `.sp`, `.ep`, `.gp` and `.pp` are entered, default 0, and
  stay outside the Inventory weight total.
- **Attacks (character Records)** — `attacks.list` (capacity 10) with `name`, the exclusive
  `attackAbility` group `abilityStrength` (the default), `abilityDexterity`, `abilityConstitution`,
  `abilityIntelligence`, `abilityWisdom` and `abilityCharisma`, the numeric 0/1 `proficient` flag,
  `misc`, `damage` (text) and `notes`. The derived `toHit` is the chosen ability modifier +
  `proficient` × PB + `misc`, and `damageBonus` is the chosen ability modifier, so damage adds it
  while its dice stay text; a damage roll button shows the die its formula rolls (`dieShapeFor`, LGN-632). The list Row default is `1d20 + @.toHit + exhaustion.penalty`, and the
  Exhaustion penalty never enters the displayed `toHit`.
- **Inventory (character Records)** — `inventory.items` (capacity 100) with `name`, `quantity`
  (default 1), `weight`, the numeric 0/1 `attuned` flag and `notes`, plus the derived Record
  `lineWeight` = quantity × weight. `inventory.totalWeight` sums those Record values and
  `inventory.attuned` counts the non-zero `attuned` flags; an empty list gives 0, a quantity of 0
  adds nothing, and attunement is shown, never blocked. Coins stay static leaves outside the list,
  so they never enter the total.
  A new row's formula fields that come to 0 (`lineWeight`) show 0 at once on the real sheet and the demo, without recalculating anything else and without being sent on save (LGN-634). In record lists only `notes` and `text` columns are multi-line textareas that start one line tall and grow with their content; other text columns stay single-line inputs. Below 40rem the text columns take the full row width so long names and notes stay readable at 320 px.
- **Features and feats (character Records)** — `features.list` (capacity 50) with `name`, `source`
  and `text`, all text.
- **Spells (character Records)** — `spells.list` (capacity 100) with `name`, `level` (0 for a
  cantrip), the numeric 0/1 `prepared`, `concentration` and `ritual` flags, and `notes`.
- **Resources (character Records)** — `resources.list` (capacity 20) with `name`, `max`, `used` and
  the exclusive `resourceRecharge` group `rechargeShort`, `rechargeLong` and `rechargeNone` (the
  default). `max` and `used` take 0 to 100 (Lay On Hands is 5 per Paladin level). The rests zero `used` by recharge kind: the long rest sets it to
  `record_used * record_rechargeNone` and the short rest to
  `record_used * (1 - record_rechargeShort)`.
- **Rests (character)** — two Reset actions. `long_rest` sets `combat.hp.current` to
  `combat.hp.max`, zeroes `spent` in `hitDice.primary` and each `hitDice.d6|d8|d10|d12` pool, in
  every `spellcasting.slot1..slot9` and in `spellcasting.pact.used`, zeroes both
  `status.deathSaves` counters and `used` on every `resources.list` Record whose recharge is short
  or long, and lowers `exhaustion.level` by one with a floor of 0. `short_rest` zeroes
  `spellcasting.pact.used` and `used` on short-recharge Resources only. The list assignments read
  their own Record: `record_used * record_rechargeNone` for the long rest and
  `record_used * (1 - record_rechargeShort)` for the short rest. Every expression reads the stored
  Sheet before the action, and spending a Hit Point Die stays a Roll where the player enters the
  HP gained and the die spent.
