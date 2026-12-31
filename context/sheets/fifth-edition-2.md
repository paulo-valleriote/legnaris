# Sheets: Fifth-edition Templates, continued

Part of [Sheets](../sheets.md).

- **Generation metadata (5E)** — both Templates declare per-kind prompt guidance; the 5E
  Character text is generated from the declared rules rather than copied values. The character
  asks for an SRD class and, at level 3 or higher, its subclass, an original name, level 1 with 0
  XP when the concept states none, a Hit Point base equal to the Hit Die size and per level half
  the die plus one, and text at most about 300 runes. It also says that experience, mastery, a
  title or flavor never raises the level, that the subclass stays empty below level 3, that
  exactly two save proficiencies are set from the class's two saving throws (listed per class),
  that the proficiency bonus follows the level, and that the sheet stays compact; the stat block
  asks for an SRD or original creature and takes the challenge rating from the concept against a CR scale by party level (LGN-619). The
  `fifth` Game system supplies the brief, the allowed class, subclass, species, background and
  condition names, the two saving throws for each class, and a denylist of product and setting
  terms (including `race`); boot rejects an unknown or unaccepted guidance kind and empty text.
  Record lists carry `MaxRecords`: the character caps attacks at 6, inventory at 20, features and
  feats at 15, spells at 30 and resources at 6; the stat block caps traits, actions, bonus actions,
  reactions and legendary actions at 6 each and resources at 4. A cap is 1–capacity, and 0 means
  no generation cap. The character's class, subclass, species and background leaves use generation
  enums from the allowed names, `identity.level` and `status.xp` prefer their defaults, the Hit Die
  size is generated as one of 6, 8, 10 or 12, and spell slot totals and the Pact Magic count are
  generated with a zero minimum. Its class/subclass rule binds the class, subclass and level paths
  with the subclass available from level 3, and requires the class enum to equal the allowed
  classes in order and the subclass enum to equal the allowed subclasses plus the empty option.
  The save-proficiency rule lists the six `saves.<ability>.prof` flags and requires exactly two on.
  The proficiency-bonus rule declares the `identity.proficiencyBonus` path, base 2 and step 4, and
  the generated guidance turns it into the level bands. Hit points are generated from
  `combat.hp.base` (1–20) and `combat.hp.perLevel` (0–20) on the character, and `hitPoints.count`
  (1–20) and `hitPoints.size` (4–20) on the stat block. Boot rejects a bad enum value or rule
  shape, a class/subclass enum that drifts from the Game system, a save rule that does not ask for
  one to all of its distinct flagged paths, a proficiency rule without a bounded level or number
  path, and a class-save table that does not cover every class with two distinct abilities.

The character's Record Sections use the generic list contract in [records](records.md): one Record Row per
`<list>.<id>`, a flat shape and the per-Record exclusive groups. The Template Section dice are the
three d20 checks only; `attacks.list` carries its own Row default.

The three d20 Sections declare Section dice, not per-Row defaults: `abilities`
`1d20 + @.mod + exhaustion.penalty`, `saves` and `skills` `1d20 + @.total + exhaustion.penalty`.
The character's initiative and death save Rows declare Row dice: `1d20 + @.total +
exhaustion.penalty` and `1d20 + exhaustion.penalty`. Every expression stays inside the
64-character cap. Only the character's `hitDice` Section and the stat block's `hitPoints.maximum`
Row are marked as non-d20 tests. Both Templates use only SRD terms in labels, keys and names.

`fifth_character_v1` plays through the composable config in
`web/src/sheet/preset/compose/configs/fifth_character.ts`, registered in `PRESET_CONFIGS`. The
identity header binds the name and, on the owner's sheet screen, level, species, class, subclass and
background (see the play header in [presentation-2](presentation-2.md), LGN-759). The review and the demo
keep the name and class subtitle header, both editable, with no resting
underline, a solid hover/focus underline, a pencil hint on the same hover/focus and a visible
focus ring; one stat-pill row carries class, subclass,
species, background and level, another carries armor class, initiative, speed, proficiency bonus
and Passive Perception; the hit-point track binds `combat.hp.current`, `.max` and `.temp`; the
ability grid, save list and 18-skill list bind their score/modifier, proficiency/total and
rank/total leaves with an explicit `row`, so each roll reads the Exhaustion-penalised Section
expression from its own Row. The conditions piece carries every SRD condition and the Exhaustion
pips (level of 6 with the derived penalty); pips draw death save successes and failures out of 3,
the primary Hit Die and the four extra pools from their `spent` leaves, and the nine spell levels
and Pact Magic from `spent`/`total` and `used`/`count`; Record tables draw attacks, inventory,
features, spells and resources; the Reset bar binds `long_rest` and `short_rest`; and the Roll mode
bar drives the next roll. The wide layout keeps identity, vitals and hit points above four columns
(abilities; saves and skills; status and rest pips; spell slots) with the Record tables below;
the narrow layout flattens the same Sections in reading order. A test decodes the golden with `parseTemplateDetail`
and asserts `configPathErrors` is empty.

`fifth_stat_block_v1` keeps the seven shared Sections as a prefix and appends `experience`,
`hitPoints`, `initiative`, `speed`, `details`, `traits`, `actions`, `bonusActions`, `reactions`,
`legendaryActions` and `resources`; `fifth_character_v1` appends its own Record Sections listed in [fifth-edition](fifth-edition.md).

- **Experience (stat block)** — `experience.xp` is the SRD XP of `identity.challengeRating` by
  `lookup` over the whole table: CR 0 gives 10, the fractional CRs `0.125`, `0.25` and `0.5`
  give 25, 50 and 100, and every whole CR 1–30 gives its table value.
  `experience.zero` (numeric 0/1 flag) makes the XP 0 but is honoured only at CR 0;
  `experience.inLair` (numeric 0/1 flag) replaces the XP with the XP of CR + 1 only when the CR
  is a whole number from 1 to 29, so a fractional CR and CR 30 keep the table value.
- **Hit points (stat block)** — `hitPoints.count` (N, 1–20) and `hitPoints.size` (M, 4–20) are
  entered, `hitPoints.conBonus` = N × Con modifier is derived and
  `hitPoints.maximum` = `floor(N × (M + 1) / 2)` + `hitPoints.conBonus`; `hitPoints.current`
  and `hitPoints.temp` are entered. A new stat block starts with `current` = `maximum`; an edit
  follows the same full/damaged rule as the character, and an explicit `current` edit is kept as
  sent. Import keeps the current value. The
  `hitPoints.maximum` Row rolls
  `{hitPoints.count}d{hitPoints.size} + hitPoints.conBonus` and is marked a non-d20 test, so the
  Roll offers no mode even for d20 dice. The generation accept path sets
  `hitPoints.current` to `hitPoints.maximum` when the model leaves it at zero and keeps an
  entered positive current.
- **Initiative and speed (stat block)** — `initiative.modifier` is a state field the code sets from
  Dexterity (LGN-646): the Dexterity modifier, plus the CR proficiency bonus when a record mentions
  an Initiative bonus. The model does not write it. The derived `initiative.score` = 10 + modifier
  is never imported; its Roll is `1d20 + initiative.modifier + exhaustion.penalty`. The delivered
  check still requires the modifier to equal the Dexterity modifier or Dexterity plus the CR
  proficiency bonus, allowing a special modifier when a record mentions an Initiative bonus. `speed.walk|fly|swim|climb|burrow` are
  entered as printed (walk defaults to 30) and each derived `<speed>Total` is
  `entered > 0 ? entered − 5 × exhaustion.level : 0`, so a printed speed has no floor while an
  unprinted 0 stays 0; the Strength-requirement penalty is character only.
- **Conditions (stat block, LGN-690)** — a top-level `conditions` section holds the 14 SRD conditions of
  the character (`conditions.<key>`, numeric 0/1 flags in the same order). They are never generated.
- **Save DC (stat block, LGN-690)** — `actions.<record>.saveStrength|…|saveCharisma` is an exclusive
  `saveAbility` group of 0/1 choices (none by default) and `saveMisc` is a whole number −20…20. The derived
  `saveDC` = 8 + proficiency bonus + the modifier of the action's `actionAbility` (0 when none) + `saveMisc`,
  and 0 when no save ability is chosen. The proficiency bonus counts whether or not `proficient` is set. The
  save flags and `saveNone` (LGN-691) are generatable, so the model picks one per action; `saveMisc` is not, like
  the to-hit `misc`, which the model never writes. The attack roll and `toHit` are unchanged.
  A Sheet stored before the change has no such leaves and they stay absent in its stored data: a missing `conditions` flag
  reads off (the web counts only a number other than 0 as on), and a missing Record save field is read as its seed in the
  formula environment only (`recordEngineEnv`; a missing member of an exclusive group is 0 when another member is present).
  The Record and the stored data are never rewritten apart from the derived value.
- **Records (stat block)** — `traits`, `bonusActions`, `reactions` and `legendaryActions` are
  name-and-text Record lists. `actions` holds a name, an `actionAbility` exclusive group of
  numeric choices (one per ability), the `proficient` flag, `misc`, a derived
  `toHit` = ability modifier + PB if proficient + misc, damage and notes; its Records roll
  `1d20 + @.toHit + exhaustion.penalty` as a d20 test. The generation accept path rewrites a
  named weapon action's damage to the catalog die (the versatile die when the notes use it) and
  the selected ability modifier; a custom action without an ability selection keeps its text.
  `resources` holds a name, `max`, `used`,
  the derived `remaining` = max − used and a recharge text, so Legendary Resistance, X/Day and
  Recharge 5-6 are entered as printed. `details.resistances|immunities|senses|languages` are
  text. Every Record list holds at most 50 Records.

Both Templates also stay usable end to end through the generic form: every Section draws with
its title, a `flag` leaf draws as a toggle, a skill rank draws as a number entry, each Record list
draws as its table, and the Rows marked not a d20 test offer no Roll mode. The character's Edit
form still draws the Reset action bar with `Long rest` and `Short rest`. Their wire contract is
pinned by
`testdata/templates/fifth_character_v1.json` and `fifth_stat_block_v1.json`, full
`GET /templates/:id` bodies that a Go test compares to the registry's DTO and the web suite
decodes with `parseTemplateDetail`; a DTO change moves the goldens deliberately. Their ids,
names, labels, option and column labels and action labels stay SRD-only.

A whole-number field refuses a fraction on the screen too (LGN-654): the ability score keeps the typed fraction so the store refuses it with `<label> must be a whole number.`, Preview and Save block, and the notice sits under the field. The vendored template copy now matches the server's whole-number declarations.

**Stat block status panel and columns (LGN-692).** The 5E Stat Block (`web/src/sheet/preset/compose/configs/fifth_stat_block.ts`) sets `header.trailing: 'rollMode'`, so Roll mode sits in the header as on the character. Desktop: a status board (`statusBoard`) holds the `combat` pills (CR, armor class, initiative, walk, fly, swim, climb, burrow, proficiency, passive Perception) and then `hitPoints`; below it two columns, left `abilities`, `saves`, `skills`, right `actions`, `bonusActions`, `reactions`, `legendaryActions`, `resources`, `conditions`, `traits`, `details`. The setup groups and `identity` follow after every other section so their fields stay reachable until the edit-only setup (LGN-694). Phone: the status board, then the lists in the same order as the right column, then the left column, then the setup groups. Pill options in `compose/types.ts`: `label` is a short l10n key (`preset.vitals.*`, the Template label is not renamed), `format: 'challengeRating'` reads 1/8, 1/4 and 1/2 (`compose/challenge_rating.ts`), and `showWhenEntered` draws the pill only while the entered speed above it is above 0, so a speed that exhaustion takes to 0 stays visible. Walk always shows.

**Stat block setup in Edit sheet (LGN-694).** The seven setup groups (`identity`, `combatSetup`, `movementSetup`, `hitPointsSetup`, `savesSetup`, `skillsSetup`, `diceFormulas`) are not drawn in play or on the read-only campaign sheet; they sit in a layout block with `editOnly: true` (`PresetLayoutBlock` in `web/src/sheet/preset/types.ts`), last in `layout` in two columns (`proportions: [1, 1]`) and last in `narrowLayout` as one column. `play_view.tsx` drops an edit-only block unless `editing && !readOnly`, so the generation review (editing and review) shows it. Their config pieces keep `openWide` (open on wide sheets, closed on phones). `config_paths.ts` still counts them, because the layout keys are read from both layouts whatever the mode. Focus: a blur whose element is still connected clears the remembered field after the microtask, so a field left on purpose never takes focus back; a field removed with the groups is restored when they return. The width used for the first paint is measured synchronously (`useLayoutEffect`, when the element has a width), so a sheet narrowed by the chat never flashes the wide layout. Focus restore picks a tab stop (`TAB_STOP`), not the non-tab sign toggle.
