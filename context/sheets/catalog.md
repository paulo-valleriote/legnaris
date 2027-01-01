# Sheets: Content catalog

Part of [Sheets](../sheets.md).

### Content catalog

The Content catalog also holds `challenge.json` (LGN-640, part 1): the XP by challenge rating, the proficiency bonus ranges, the XP budget per character by level, and the per-CR stat bands from the 331 SRD 5.2.1 stat blocks. `LoadChallenge` validates it; `ChallengeRatingForParty` and `ExplicitChallengeRating` choose a CR in code. The rule, the data's source hash and the regeneration steps are in [generation](../generation/rules.md) under "SRD challenge rating data and rules (LGN-640)".

The `fifth` Game system also has a versioned Content catalog, distinct from the Template catalog:
the openly licensed names and mechanical data a Template may reference. It lives in
`backend/internal/sheet/catalog`, embeds one JSON file per entity type under
`data/srd-5.2.1+1/`, and is loaded and validated at boot. Version `srd-5.2.1+1` ships the 12
classes, the 12 subclasses, 9 species, 8 lineages, 4 backgrounds, 17 feats, 28 eldritch
invocations, 10 Metamagic options, all 339 spells (levels 0-9) and the equipment catalog (38
weapons, 13 armor, 79 gear and 25 tools); the class, subclass, species and background names in
`game_system.go` derive from it, and `catalog_test.go` checks the counts, ids, levels and
cross-references. A subclass carries its class, its features by level and its always-prepared spells
by class level, with an option for the Circle of the Land spell lists; feature text is not stored.
A species carries its creature type, allowed sizes, speed, traits by level and options (such as the
Draconic Ancestors or Giant Ancestries); a lineage carries its species, traits, spellcasting ability
choices, granted spells with always-prepared/free-cast/swap metadata, an optional device and optional
darkvision, speed or damage resistance. A background carries its three ability scores and the
+2/+1 or +1/+1/+1 increase modes, its Origin feat by id and option (such as Magic Initiate's
Cleric or Wizard list), two skills, a fixed or chosen tool proficiency and the two starting
equipment packages. A feat carries its category, minimum level, prerequisites, repeatable flag,
ability choices/increase and structured mechanics (for example Magic Initiate's spell lists and
spell counts, the Fighting Style conditions, Grappler's benefits and each Epic Boon's benefit);
feat text is not stored. An eldritch invocation carries its Warlock level, prerequisites,
repeatability and mechanics (spell and whether it targets only the caster, damage die/type,
at-will/free cast, numeric bonuses, pact grants and familiar benefits); a Charisma-derived count
carries its explicit minimum. A Metamagic option carries its Sorcery Point cost and mechanics,
including the minimum for a Charisma-derived target or reroll count. Neither stores the feature
paragraph. A spell carries its level, school, class list with the spell level per class, casting
time, optional modes and trigger, range (self, touch, feet or miles), components (V/S/M, plus the
material name, cost in copper pieces and whether it is a minimum, per-item cost, wear requirement
and consumption; multi-component materials carry their own component list with quantity and
per-component consumption), duration with an up-to flag, concentration and ritual. The `classes`
field keeps the per-spell header; where the printed class lists disagree (Phantasmal Force),
`class_list_conflict` records the header and class-list sides. `attack_roll` is present and true
only for the nine damage cantrips that use an attack roll; its absence means false, so invocation
prerequisites can distinguish attacks from saves.
Damage, save, area and scaling are not stored. Every spell, equipment item and feat carries tags
from a closed vocabulary of 22 tags in two axes (10 function and 12 theme), loaded and validated at
boot; each entity has 1-3 function tags and 1-2 theme tags, with no free text and no tag that only
repeats a field. `common` is the exclusive fallback for an entity with no specific theme; it never
combines with another theme. C3 reads only specific themes from a concept; C6 filters spells by
specific themes and fills by function. Common is not a concept or filter theme, and no tag chips or
user tag validation ship in this slice. The `review/tags.txt` sample summarizes the vocabulary,
coverage, common/acid counts, 25 examples and borderline assignments. A test keeps every spell name
cited by the other catalog entities present in `spells.json`. Prepared and granted
spells are stored by SRD name until the spells entity
type supplies ids and the cross-reference. Equipment carries exact costs in copper pieces and weights
in ounces, with a note when a weight applies only to the full container (Waterskin). A weapon carries
its category, kind, damage/type, structured properties (range,
ammunition, versatile, reach, exception), mastery and cost/weight. Armor carries its category, AC
base or shield bonus, Dex cap, Strength, Stealth, don/doff and cost/weight. Gear carries its category,
variants, ammunition bundle quantities/units and pack contents. Tools carry their category, ability,
variants and cost/weight. Magic items, mounts, vehicles and lifestyle expenses are out of scope. A
resource carries either `max_by_level` or
`max_ability`/`max_minimum` (Bardic Inspiration is the Charisma modifier, minimum 1), plus an
explicit `{short_rest, long_rest}` amount (`none`, `one_use` or `all_uses`) and an optional
`limit` (Action Surge is `once_per_turn`). Special recoveries
are separate `recoveries` entries with level, target, trigger, amount, frequency and optional
slot cap, so an exception never replaces the base recharge (Font of Inspiration, Superior
Inspiration, Sorcerous Restoration, Pact Magic, Arcane Recovery). Weapon training restrictions are
explicit objects, not a free-text note. `catalog/review/` keeps the human review sample per entity
type. Later entity types append files to the same version; an incompatible data change starts
`srd-5.2.1+2`. The source, license and per-type provenance live in
[catalog provenance](../catalog-provenance.md).

Every catalog entry also draws the Template's `license` (`own`, `cc-by-4.0`, `orc`) as a static
label — `Original`, `CC BY 4.0` or `ORC` — through `web/src/catalog/license_badge.tsx`, at 11 px
uppercase in a pill of `--lg-color-border-strong`; `own` uses the weaker border and
`--lg-color-text-subtle`. The label sits beside the name on the same line and wraps below it when
narrow. The card stays one button and carries no link: its accessible name is
`5E Character, CC BY 4.0`, and the id and the compatibility line are decorative, so the license is
known before the Template opens. The create-sheet dialog adds one line, `License: [label] ·
Read the license`, linking to `/srd` for `cc-by-4.0`, `/legal#orc` for `orc` and `/legal#original`
for `own`. A payload without `license` (an older capture) draws no label.
`Registry.TemplateStatesByGameSystem` returns every Template id of a Game system with its state,
without cloning; Campaign scope resolution filters that list with `Available` so Drafts appear
only in development and Retired Templates always do.

Every web view that draws a Template name draws its notice beside it through
`web/src/catalog/template_name.tsx`: the owner Sheet on the owner screen, the campaign read-only GM and
NPC views, and the generation review. The name reads `5E Character · SRD 5.2.1` (the `·`
separator is copy from `web/src/l10n/strings.ts`, never a literal in the component), and the notice
label is a router link to the Template's same-origin notice path. The link passes through the shell
leave guard, so leaving a Sheet with unsaved work still asks first. A Template without a Game system
draws the previous name markup with no link; `fantasy_v1` views are unchanged, and the catalog, the
create-sheet dialog, navigation, Account and Help never draw the notice. The `/srd` page itself is
not part of the Sheet feature.

### Level-up rules (LGN-748)

`backend/internal/levelup` answers what a single-class `fifth_character_v1` Sheet gains at its next
level. It reads only stored values and the content catalog, has no HTTP route yet and calls no model.

- `For(templateID, data, picks)` returns a `Plan`: automatic `gains`, `choices` with their legal
  options, `manual` items the player fills in by hand, `unsupported` items that were not guessed
  (`species`, `subclass`, `land`, `hit_points`) and `changes`, the PATCH `data` for the gains and
  picks. A pick can open further choices (a subclass, a feat's ability increases, a spellbook to
  prepare from), so callers ask again after one.
- A Plan holds only numbers and catalog names, never text read from the Sheet. A Record it adds has
  an id derived from its list and name, so the same picks give the same `changes`.
- `Service.Plan`, `Validate` (every choice filled and accepted by `Preview`) and `Simulate` check the owner through the Sheet
  service. `Simulate` runs `changes` through `Preview`, the calculation a save uses, and writes
  nothing.
- Model tools (`ToolSpecs`, `Toolset.Run`): `level_up_plan`, `level_up_simulate`,
  `level_up_validate` and `search_rules` (a `rules.Retriever`, at most 5 passages with id and
  page). A `Toolset` is bound to one Sheet and owner, so no argument names a Sheet. Results carry
  catalog names, passage text and numbers: no `changes`, only simulated numbers outside Record
  lists, and a failure is `{"error": code}` with no message. `assistant.Advisor` offers them to the
  model ([level-up assistant](../generation/api.md)).
- `Cites` says whether a rules entry is about an option of a choice; ability increases, Expertise,
  skills and Weapon Mastery have no rules entry. `CatalogNames` returns a Sheet's species and
  subclass only when the catalog has them.
- Typed errors (all `INVALID_REQUEST`): another Template, level outside 1–19, multiclass (two
  classes in the class text or extra Hit Dice), a class outside the catalog, an illegal option, an
  option already on the Sheet and a missing pick.
- A terrain, a Weapon Mastery weapon, a chosen feature option and a mastered or signature spell
  are stored as Feature records (`Weapon Mastery: <weapon>`, `<feature>: <option>`). A repeatable
  invocation taken again is `<name> (2)`.
- Known limits: replacing a spell, invocation or mastery on level up is not offered; languages and
  the inner choices of `Skilled` and `Magic Initiate` stay manual; a Sheet whose hit points per
  level is 0 above level 1 keeps its hit points; Weapon Mastery taken at level 1 by generation lives
  in attack notes, so that weapon can be offered again. A class resource missing from the
  Sheet, Archery and Defense without armor. Class dice that scale (`scaling` gains) are reported,
  not written. Elemental Affinity, Pact of the Tome, Lessons of the First Ones and a resource the
  player raised above the table are manual.
