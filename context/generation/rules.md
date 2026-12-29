# Generation: Rules the code decides

Part of [Generation](../generation.md).

### SRD challenge rating data and rules (LGN-640)

Part 1 of LGN-640: the data and the rules that choose a challenge rating in code. Part 2 wires them into the stat block (see "Challenge rating set by the code (LGN-640 part 2)" below).

- Source: SRD 5.2.1 (CC-BY-4.0), the PDF with SHA-256 `8974902d109d6e63672d7c490bde9ccf052410503d9cfa768237154fbc5e3d87` (364 pages). The attribution is already in the product: the `/srd` page with the CC-BY sentence, linked from the landing page and the demo footer.
- Data: `backend/internal/sheet/catalog/data/srd-5.2.1+1/challenge.json`, loaded and validated by `LoadChallenge`. It holds the XP for each CR (34 rows; the SRD's "0 or 10" row for CR 0 is stored as 0), the proficiency bonus ranges (checked against `2 + floor((CR - 1) / 4)`, with CR 0 to 1/2 at 1), the XP budget per character for levels 1 to 20 (low, moderate, high), and stat bands per CR.
- Stat bands come from the 331 stat blocks of the SRD. Each band has `own_samples` (blocks of that CR), `samples` (blocks the band is computed from) and `method`, with `lo`/`mid`/`hi` for AC, HP, attack bonus and hit damage. A CR with fewer than four blocks borrows the nearest CRs, lower first then higher, one CR group at a time, until it has four (`pooled_from` names them): CR 12 borrows CR 11, CR 14 borrows CR 13. `quartiles` (4 or more blocks) uses the 25th and 75th percentiles, rounded outward; `range` (2 or 3 blocks) uses the minimum and maximum; `single` (1 block) is a point. Hit damage is the largest single hit of a block; riders and multiattack are not summed, so this band is the least stable one.
- Reproduce the data: `node scripts/srd/extract-text.mjs <SRD_CC_v5.2.1.pdf> <pdfjs-dist/legacy/build/pdf.mjs> <srd.txt>` with `pdfjs-dist` 4.x installed, then `go run ./backend/cmd/srdcr -in <srd.txt> -out backend/internal/sheet/catalog/data/srd-5.2.1+1/challenge.json`. The generator reads the text header with the PDF hash, so the JSON records its source.
- Rule `ChallengeRatingForParty(data, level, tier)`: the party is four characters (`ChallengePartySize`). The threat tier picks the XP budget per character: `weak` uses Low, `fair` uses Moderate, `strong` uses High, and `legendary` uses High too, so `strong` and `legendary` give the same CR (the SRD has no budget above High). The encounter budget is four times that value. The CR is the highest CR whose XP fits the budget, capped at CR 17 (`ChallengeBudgetCap`): the SRD has too few stat blocks above 17 to build reliable bands. Levels outside 1 to 20 and unknown tiers are errors.
- Explicit CR in the concept wins (`ExplicitChallengeRating`): `CR n` or `challenge rating n`, with n from 0 to 30 and the fractions 1/8, 1/4 and 1/2. A value above 30 becomes 30; other fractions are ignored. An explicit CR above 17 keeps the requested CR, and `StatBandFor` gives the CR 17 band as a floor only (its `lo` values as minimums, no maximum), because no reliable band exists above 17.
- Known limits: the SRD has no stat block for CR 18 and CR 25 to 29, and 1 to 3 blocks for CR 19 to 24 and CR 30, so those bands are not used for budgets. Pooled bands for CR 12 and 14 are wider than their own blocks suggest; the PR lists every band.
- Tests: `challenge_rules_test.go` (data, budget rule, explicit CR) and `backend/cmd/srdcr/main_test.go` (parser on `testdata/fixture.txt`, with an excerpt of the SRD text, plus inline cases for the `(700 XP; PB +2)` CR form, a flat hit and a hit number at the end of a line).

### Challenge rating set by the code (LGN-640 part 2)

- The stat block (NPC and enemy) no longer asks the model for a challenge rating. `challengeRating` is a state field (not generatable), so it is not in the output schema, and the proficiency bonus derives from it. The guidance no longer carries the CR scale.
- `resolveChallenge(concept, level, requested)` (`backend/internal/generation/challenge_choice.go`): an explicit CR in the concept wins; otherwise the threat (`resolveThreat`) picks the CR. The level is the one from the concept (`ReadSelection`, clamped to 1 to 20), then `partyLevel`, then 1.
- Threat precedence: a CR in the concept wins. Then a legendary or strong word in the concept (legendary, legend, mythic, ancient, ancestral, lendário, mítico, then strong, powerful, elite, boss, deadly, dangerous, forte, poderoso, perigoso, chefe) beats the field. Then a non-standard `threat` field (`civilian`, `strong`, `legendary`) beats a weak word, so `civilian` stays CR 1/4 with "fraco" in the concept. Then a weak word (weak, minor, feeble, harmless, frail, fraco, inofensivo) selects the weak tier. Then `standard`. `threatOfConcept` reads whole words, EN and PT.
- The four field values (`ValidStatBlockThreat`): `civilian` is CR 1/4 (`civilianChallengeRating` in `challenge_choice.go`, the one place to change it) and ignores the party level; `standard` is `ChallengeRatingForParty` with the fair tier; `strong` is the catalog strong tier; `legendary` is the strong CR plus `legendaryCRBonus` (2), capped at `ChallengeBudgetCap` (17). The weak tier (`threatWeakTier`, catalog weak tier, Low budget) is not a field value; a weak word in the concept reaches it. An unknown field value is refused with `INVALID_REQUEST` (`MsgThreatInvalid`).
- The user prompt states the code's CR and the stat ranges to fit: armor class, hit points, attack bonus and damage per hit, as lo to hi with the typical (mid) value. Above CR 17 the ranges are minimums only ("at least"), because the table stops at 17.
- `AssembleResolved` merges the code's CR into the values before the DAG recalculates, so the proficiency bonus and the XP derive from it. The model cannot set it: a model output with `challengeRating` is an unknown key and retries.
- The guidance text changed, so the NPC and enemy prompt version hashes change. The stat block golden (`testdata/templates/fifth_stat_block_v1.json`) drops `generatable` on the challenge rating and nothing else.
- The generation request takes an optional `partyLevel` (integer 1 to 20, JSON key `partyLevel`; OpenAPI in `backend/internal/app/openapi.yaml` and `api/openapi.yaml`). Outside 1 to 20 is `INVALID_REQUEST` (`MsgPartyLevelRange`). It is stored on the generation document (`party_level`) only for `npc` and `enemy`; a character request ignores it.
- The generation request takes an optional `threat` (JSON key `threat`: `civilian`, `standard`, `strong` or `legendary`; LGN-643). Outside those values is `INVALID_REQUEST`. It is stored on the document (`threat`) only for `npc` and `enemy`, as `partyLevel` is. The threat table above is the rule; the design is that the client sends the field and the code picks the CR.
- The level behind the CR, in this order: a level the concept states ("level 5", "nível 5", clamped to 1 to 20 as before), then `partyLevel`, then 1. An explicit CR in the concept still wins over all of them (`StatBlockSelection`, used by the worker and by the eval harness; it takes the threat as its last argument).
- Tests: `challenge_choice_internal_test.go` (threat words, CR choice, prompt ranges, schema without the CR, sheet derivation), `fifth_stat_block_guidance_test.go`, `content_metadata_test.go`, `cmd/geneval/main_test.go` (no CR in the model object).
- The eval datasets (LGN-642, LGN-643) carry the stat block case's settings: `metadata.partyLevel` (1 to 20) and `metadata.threat` (one of the four). `run.sh` exports `GENEVAL_DATASET`; `exec-provider.sh` looks up the case by its concept and passes `--party-level` and `--threat`, which `geneval` passes to the draft (`StatBlockSelection`; `geneval -threat` is the same flag by hand). The offline test (`TestEvalSuites`, `assertChallengeRatingCoherence`) computes the rule's CR for each case with its settings and requires the expectation to match. A case that cannot match is flagged `crUnreachable` with a reason; the test then requires that no threat at the case's own party level gives the expected CR. A flagged case keeps its original expectation and fails the live CR assertion by design, so the report shows it.
- Civilian cases (`threat: civilian`, CR 1/4) are the 0 to 0.25 NPC and goblin cases: `npc/02`, `04`, `05`, `07`, `10`, `12`, `13`, `15`, `16` and `enemy/01`. They no longer carry `partyLevel` or the flag. The troll (`enemy/04`) and umber hulk (`enemy/08`) use `threat: strong`, which gives CR 5 at party level 4.
- Still flagged (expectation kept, scope in `crUnreachableScope`): `npc/03` and `npc/06` (`all-levels`) need CR 1/2; no threat and no party level gives 1/2. `enemy/05` (beholder, `party-level`) needs CR 13 at party level 10: no threat gives 13 at level 10 (standard 12, strong 14, legendary 16, weak 10), but CR 13 appears at other levels (strong at 9, weak at 13), so that flag only holds for level 10. Changing its party level is a product choice, not made here.
- Reachable CRs across party levels 1 to 20: `standard` gives CR 1, 2, 3, 4, 7, 8, 9, 10, 11, 12, 14, 15, 16 and 17; the weak tier gives 1, 2, 3 and 5 to 17; `strong` gives 1, 3, 4, 5, 8, 9, 10, 12, 13, 14, 16 and 17; `legendary` gives 3, 5, 6, 7, 10, 11, 12, 14, 15, 16 and 17; `civilian` gives only CR 1/4. No tier gives CR 0, 1/8 or 1/2.
- Baselines under `evals/generation` still record CR from earlier model output and are not re-run; no paid run was made.

### Initiative derived by the code (LGN-646)

- The stat block (NPC and enemy) no longer asks the model for `initiative.modifier`. It is a state field (not generatable), so it is not in the output schema. A model output that still writes it is an unknown key: `Expand` refuses it and the call retries as a schema error.
- `statBlockInitiativeModifier` (`backend/internal/generation/stat_block_initiative.go`) sets it from the Dexterity score: the Dexterity modifier, plus the proficiency bonus only when the sheet cites initiative in a trait, bonus action, reaction, legendary action or resource row (`statBlockMentionsInitiative`, the same rule the delivery check uses). The proficiency comes from the challenge rating (`statBlockProficiency`: 2 at CR 0 to 4, rising by one every four CRs). The initiative score stays 10 plus the modifier.
- `resolvedSelectionValues` merges the code's modifier with the code's CR, and `AssembleSelected` applies it on both paths: the worker's `parseAndAssemble` and the eval harness. The delivery check (`statBlockInitiativeIssues`, `StatBlockSheetViolations`) is unchanged and stays as a safety net.
- The geneval trace records the rule that set the modifier in `initiative_source`: `dexterity`, or `dexterity+proficiency` when the sheet cites initiative.
- Prompt version hashes change because the schema changes: the NPC prompt moves from `v1+faf5a910e7a4` to `v1+718abe8352a6`, and the enemy prompt from `v1+e00a8bc84f89` to `v1+fd037766dde5`.
- Tests: `stat_block_initiative_internal_test.go` (Dexterity positive, zero and negative; the proficiency case; the source label; and the enemy/11 reproduction from `testdata/stat_block_checker/enemy11_clockwork_sentry_raw.json`, where the model's `initiative.modifier` 2 is rejected at parse and the code's modifier with Dexterity 12 is 1, score 11).
- Known limit, unchanged: the production stat block path (`parseAndAssemble`) does not run the delivery check, so an illegal value that a model still delivers is not retried there. With the field out of the schema, the model cannot write the initiative at all.

### Armor generation normalization

After the model output is assembled, the fifth-character and stat-block
templates normalize armor from the concept without another model call. A concept with no armor
(or an explicit no-armor phrase) selects `choiceNone`, sets `armor.base` to 0 and selects or keeps a
Barbarian/Monk unarmored-defense choice when the template offers it; a named armor or natural
armor maps to the matching light/medium/heavy/natural choice and base. A generic armor mention only
counts with a wearing phrase, so mending or keeping armor does not select it. The armor base schema
now allows 0. This change is after the `618c2b41` baseline; it changes the fifth-character
`prompt_version` from `v1+f92f5dcfb46b` to `v1+4c11154da704` because the output schema changed.

The same post-assembly normalization repairs stat block values without another model call: a
zero `hitPoints.current` becomes `hitPoints.maximum`, a named weapon action takes the catalog die
(the versatile die when the notes use it) and the selected ability modifier, and a custom action
without an ability selection keeps its text. Character builds choose a spellcasting ability for
spells granted by a species lineage or Magic Initiate when the class has none.
`CharacterSheetViolations` and `StatBlockSheetViolations` are the independent delivered-sheet
checks for the character and stat block/enemy paths. Internally each finding is a `Violation{Field, Reason}`
(`violation.go`): the field is the sheet path, with a trailing colon for group messages such as `spells:`, and
the string form that `DeliveredSheetViolations` returns is unchanged. `DeliveredViolations` returns the typed list.
`tools.go` holds the two character tools of LGN-624, offered to the model only when `GENERATION_TOOLS_ENABLED` is true (see Tool loop in [provider](provider.md)): `lookup_catalog` (spells, subclasses and
feats by term, class and level; a result with no match is a success with `total: 0`; with a class and a level, spells stop at the circles that class can cast there, using `characterSpellsForClass`, the rule the generation uses; without a class, spells ignore the level; a level always filters feats and subclasses by their minimum level) and `validate_draft` (the same build and `DeliveredViolations` path as the delivered sheet, with
its `campo` and `motivo`). Their errors are `ToolError` codes returned to the model as results, never as job failures. `geneval` records the result as
`delivered_violations` and the standard report gates on it. The character check recalculates
abilities and modifiers, proficiency bonus, saves, skills, passive Perception, HP maximum and
current, armor class, initiative, attack to-hit and damage bonus, spellcasting ability, attack and
DC. The stat block check recalculates CR proficiency, saves, skills, HP maximum and current, AC,
initiative, action to-hit, catalog weapon damage and damage bonus. The stat block initiative
modifier must equal the Dexterity modifier or Dexterity plus the CR proficiency bonus, unless a
record mentions an Initiative bonus. Empty feature text is exposed by
`CharacterSheetFeatureTextGaps` as a content signal instead of a hard violation because the
catalog stores no feature prose.
