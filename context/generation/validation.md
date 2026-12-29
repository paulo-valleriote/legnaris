# Generation: Build schema and validation

Part of [Generation](../generation.md).

C5 adds the legal build schema: no top-level class, `species` at the top,
and `build` as an `anyOf` branch for the resolved class. Each branch uses exact arrays and enums
from the catalog for skills, cantrips, prepared spells, Weapon Mastery, Expertise, Metamagic,
Eldritch Invocations, ASI/feat, class and background equipment, species choices, Divine Order,
Primal Order, Circle terrain, languages, tools and Magic Initiate. Invocation prerequisites are
validated against the selected build, including spell attack-roll and range metadata; repeatable
invocations are out of scope. Scholar and Deft Explorer use the class/background
proficient skill pool. Skilled is out of scope. Human Versatile Magic Initiate has its own list,
cantrip, spell and ability fields, required once that feat is chosen. Prepared and cantrip enums
exclude spells already granted as always prepared by the species, subclass or background feat;
the builder also rejects and replenishes duplicates across class, Magic Initiate, lineage, terrain
and invocations, and counts duplicate skills, languages, tools and feats; a Druid also gets
Druidic in the identity languages. An invariant test walks
all classes, subclasses and representative levels to check no spell is duplicated and the spell
total matches the expected grants plus choices. A matrix test exercises every build choice field
across all classes and species at levels 1, 5 and 20 in missing, invalid, duplicate and
out-of-scope cases, through both the counting and the filling paths. The prompt lists the same options as the schema. `BuildCharacterWithChoices` applies valid choices, corrects illegal or
missing ones, clears choices that belong to another class, species or level, and returns the
violation count before/while correcting. The worker retries while
violations remain; on the last attempt it fills any missing choices and assembles the corrected
sheet with the violation count in metadata and the log, or reuses the last corrected build if the
final output is unusable. It fails only when no sheet can be assembled.
Choices that the request does not constrain (size, Skillful, Origin feat, ancestry or lineage,
Magic Initiate, Deft Explorer skill) are filled before validation from the same recorded seed used
for the spell crop, so the same seed repeats the fill and a different seed varies it; they do not
count as model error and do not trigger a retry. The retry path stays for choices that change the
meaning of the sheet (class, species, background, concept gear or role, spells and text). The
build prompt tells the model it may omit those choices, and the schema marks them optional so an
omission stays valid; `CharacterBuildPromptRevision` is 3 for this change. `character_build_test.go` covers valid, invalid and exact-count cases.
`review/character_build_coverage.txt` maps every C4
`Choices to make` entry to resolved or explicitly out of scope; `review/character_build_sheets.txt`
has five legal build samples with their choices and resulting sheet values, including the attack
bonus needed to check Archery (spellbook contents and Evocation Savant are out of scope; C5
prepares spells without the full spellbook). The eval is not run with
paid OpenRouter in this task. C6 reads the specific theme tags selected by C3 (never `common`)
and builds the class cantrip and prepared-spell crop from the class/level list, after removing
only the fixed always-prepared spells (species and subclass). Optional Magic Initiate, lineage,
terrain and Human Versatile choices do not block the class pool; duplicates are resolved after
the choices, adjusting the optional side. Every theme match is kept; the rest is filled round-robin across the
catalog function tags until `max(8, 3 x required)` or the whole list. Without a theme it uses only
the balanced draw. The crop comes from the same options for schema and prompt, and the builder
corrects choices inside that crop; the same seed gives the same crop. The seed is stored on the
generation document as `spell_seed` and shown in `review/spell_choice_samples.txt`, which also
records the crop by spell level, counts and schema/prompt bytes before and after the filter, with
theme-picked spells marked. A matrix test
checks every class and level with and without themes after always-prepared spells are removed.
Weapon Mastery notes say whether a weapon's property requires the Weapon Mastery feature, the
class's chosen weapon types, or is unavailable for the class (for example, Barbarian Weapon
Mastery requires melee weapons); the feature text gives the class/level limit. Non-casters export
`Spellcasting: none` instead of the placeholder ability modifier, attack and save DC; Kai's Magic
Initiate spellcasting ability is a choice. Features and spells respect the 50/100 capacity and
only always-prepared spells are listed. The review sample is `review/character_sheets.txt`, with
PB, Initiative, save and skill totals, size/creature type, languages, training, passive Perception
and per-sheet choices;
`review/character_coverage.txt` classifies every class feature, subclass feature, species/lineage
trait and feat, and `character_coverage_test.go` fails when one is unclassified or when a choice
has no choice text. Retries
append validation problems. The schema is nested like the Template, covers only leaves
generatable for the kind, requires every property, forbids additional properties and represents
exclusive groups as enums.

Every Record list with a `MaxRecords` cap is offered as an array of objects: `maxItems` is the cap,
each item carries only the non-derived shape Fields that the kind may generate (derived Record Fields and Fields scoped to another kind stay out), requires all
of them, forbids unknown ones and represents a Record-level exclusive group as one enum. A list
without a cap is not generated, so `fantasy_v1`, which has no capped lists and no generation
enums, keeps its object-only schema. Output is parsed as strict JSON (1 MiB bound), rejected on
unknown keys, checked for type, finiteness, range, flag 0/1, rune length, generation enums,
numeric value sets, the save-proficiency count and the denylist, expanded into 0/1 exclusive
flags, then seeded and recalculated as a preview would. Feature, trait and action Record text is
capped at 300 runes, so 301 is an output problem. The 5E Character has exactly two save
proficiencies, a Hit Die of 6, 8, 10 or 12 and non-negative spell slots (pact slots included).
State Fields (current and temporary hit points, spent spell slots, used hit dice, conditions,
death saves, resource usage) are not generatable: they stay out of the schema and prompt and seed
at their Template defaults, with no invented combat state. Generated
arrays are assigned Record ids and positions and assembled through the normal Record path, so a
draft Sheet carries them in its list maps and their derived shape Fields recalculate. An empty
array assembles as an empty list `{}`. A class/subclass or invariant mismatch is an output
problem like any other; invalid output is retried twice with the problems sent back. Transient
transport failures get one retry after 500 ms, and an open circuit breaker fails fast. A terminal
failure stores its code and refunds the quota.

The worker records a `prompt_version`, the Content `catalog_version` and the actual `model` on
every settled generation. The prompt version is `v<N>+<first 12 hex of sha256(system prompt)>`,
where `N` is `PromptVersionNumber` in `prompt.go` and the hash covers the assembled system prompt
(preamble, Game system brief, guidance
and field list), never the player's concept. A text change therefore changes the hash even when
`N` was not bumped; bump `N` deliberately when the change is semantic. The model comes from the
provider response of the settling attempt (the successful one, or the last invalid one), not from
configuration, so a gateway fallback is visible. The catalog version comes from the embedded
`srd-5.2.1+N` constant, so a catalog bump is visible without changing the prompt hash.
Queued/publish-failed and old documents may have empty values.

Every provider call records `legnaris_gen_ai_client_operation_duration_seconds`,
`legnaris_gen_ai_client_token_usage` and, on success, the provider-reported cost.
The worker labels them by the response model and prompt version, never by sheet,
user or generation, so the series stay bounded.
Tokens come from the provider's `usage.prompt_tokens` and `usage.completion_tokens`;
cost is the `usage.cost` the provider returns, and a response without it increments
`legnaris_gen_ai_cost_unknown_total` instead of adding zero. Invalid outputs and the
schema retries scheduled after them have their own counters, so their share is
readable against the successful calls. The circuit breaker opens after
`LLM_BREAKER_THRESHOLD` consecutive outages (default 5), admits one probe after
`LLM_BREAKER_PROBE_INTERVAL` (default 60 s) and closes on its success; while open,
generation fails fast with `provider_unavailable`. It exports
`legnaris_gen_ai_breaker_open` and `legnaris_gen_ai_breaker_opened_total`. The
dashboard is `deploy/grafana/dashboards/llm-generation.json`, provisioned by both the
production stack and the dev observability stack.

`MongoStore.ListBySheet(sheetID, from, to)` returns the non-user-facing documents for
a Sheet and period; the compound sparse index `{sheet_id, created_at}` backs it. `GET
/generations/{id}` and the rest of the user surface never expose either field.

### Template metadata

`FieldSchema` carries `Generatable`, `GeneratableKinds`, `GenerationEnum`, `GenerationValues`, `NotGeneratable`, `PreferDefault`, `Min`, `Max` and `MaxLength`; `Template` carries `NameLeaf`, `GameSystemID`, the shared `PromptGuidance`, the per-kind `PromptGuidanceByKind`, an optional `ClassSubclass` rule (the class, subclass and level paths plus the first subclass level), an optional `SaveProficiencies` rule (the flagged paths plus how many must be on) and an optional `ProficiencyBonus` rule (the bonus path, the base bonus and the level step). `GenerationEnum`, `GenerationValues`, `NotGeneratable`, `ClassSubclass`, `SaveProficiencies` and `ProficiencyBonus` are generation metadata and are not part of the client DTO. A Game system may also declare `ClassSaves`, the two saving throws for each class. Boot (`BuildRegistry`, in API and worker) rejects a generatable leaf that is not editable, kinds on a non-generatable leaf or outside the known kinds, a `GenerationEnum` on a non-generatable or non-text leaf or with duplicate values, `GenerationValues` on a non-generatable or non-number leaf, with duplicates or outside the declared bounds, a `NotGeneratable` leaf that is also generatable, carries kinds or is not editable, `prefer_default` on a non-generatable leaf or outside its bounds, `Min > Max`, bounds on a non-number, a non-positive `MaxLength` and `MaxLength` on a non-text leaf; a class/subclass rule must resolve to generatable class and subclass text leaves with enums and a generatable number level, with a positive subclass level, and its class enum must equal the game system classes in order while its subclass enum must equal the game system subclasses plus the empty option, both the same length; a save-proficiency rule must ask for between one and all of its distinct paths, each path resolving to a generatable flagged number; a proficiency-bonus rule must resolve to a number path and a bounded number level, with a positive base and step; a game system with class saves must cover every class with two distinct known abilities and no extra class; a guidance entry must name a valid kind the Template accepts and carry text; a non-empty `NameLeaf` must resolve to a text leaf, and a non-empty `GameSystemID` must resolve to a registered Game system. In `fantasy_v1` every editable leaf is generatable except `rules.*` and `identity.playerName`; `level`, `xp` and `proficiencyBonus` prefer their defaults so a concept without a stated level yields a starting character. In the 5E Character the identity class, subclass, species and background are generatable with their enums and remain editable free text; `level` prefers 1 and `status.xp` prefers 0, the six save proficiencies are generated with exactly two on, the Hit Die is the value set 6/8/10/12, spell slot totals are generated with a zero minimum, and feature text is capped at 300 runes. The 5E Stat Block takes its challenge rating from the concept with no preferred default, and its trait, action, bonus-action, reaction and legendary-action text is capped at 300 runes. Each stat block action offers one save ability through the exclusive group `saveAbility` (the six `save<Ability>` flags plus `saveNone`, which the model picks for an action with no save), so a model that writes two or an unknown option is an output problem; `saveMisc` and the conditions are not offered, and `saveDC` is derived by the code (8, the proficiency bonus, the action ability modifier and `saveMisc`, or 0 with no save). The stat block guidance tells the model to set `saveAbility` to `saveNone` unless the action forces a save, and not to write a save DC in the notes; the delivered-sheet checker reports a `DC` in notes that differs from the derived DC (an `escape DC`, as in a grapple, is not a save DC and is skipped), and a draft created before these fields accepts with DC 0 and its old text unchanged.

A Record list carries `MaxRecords`, the generation cap that is separate from its storage `Capacity`. The 5E Character caps attacks at 6, inventory at 20, features and feats at 15, spells at 30 and resources at 6; the 5E Stat Block caps traits, actions, bonus actions, reactions and legendary actions at 6 each and limited uses at 4. A declared cap must be between 1 and `Capacity`, and boot rejects anything else (`ErrMaxRecordsInvalid`); 0 means no generation cap. The output cap is `MaxOutputTokens` (8000). The worker takes the configured `LLM_TIMEOUT`, refuses a non-positive value and derives the job context budget as `MaxProviderCalls * timeout + (MaxProviderCalls - 1) * TransportBackoff`, where every provider call, including a transport retry, spends one of the `MaxProviderCalls` = 3 calls; the claim lease adds the 10 s settle window and a 20 s margin, 391 s at the 120 s default (with the tools flag on, 5 calls, 632 s), so every advertised schema retry and its transport retry fits inside the job context and the settle write still lands before the lease expires. A test builds the maximum-size draft of each 5E Template (every cap full, 300-rune prose) and asserts that its chars/3.5 estimate stays under the output cap, and another asserts the lease covers every retry at the timeout for the default and a configured timeout.
