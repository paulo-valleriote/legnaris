# Generation: Provider calls and card fixes

Part of [Generation](../generation.md).

### Keen Senses choice (LGN-616)

- An Elf's Keen Senses picks one of Insight, Perception or Survival. When the class and background picks already use all three, the fallback frees one class pick from that set (chosen by seed), gives the class slot the first legal unused skill outside the set, and gives Keen Senses the freed skill. The sheet's Keen Senses feature text then reads `Chosen: <skill>`. The regression fixture is `testdata/fallback_legality/nomad_level1_elf.json`.

### Stat block checker regression (LGN-617)

- The R05 sheet fixture (`testdata/stat_block_checker/`) pins that the stat block checker reads Nature with Intelligence (SRD 5.2.1): a judge that reads it with Wisdom is wrong, not the sheet.
### Character fallback legality (LGN-615)

- The deterministic fallback fill never offers a feat the character already has through the class: when the class grants a Fighting Style, every Fighting Style feat is removed from the origin and ASI feat options and counted as used, so a sheet cannot hold two styles. The regression fixture is `backend/internal/generation/testdata/fallback_legality/ranger_level15_human.json`.
- Decided by the user: the worker does not re-validate the fallback sheet (LGN-615 part b is not built). The fallback still delivers the sheet even when the sheet checker finds a violation, with no re-validation, refund or interface warning; the checker runs only in geneval.

### Oath of Devotion Spells text (LGN-618)

- The sheet's `Oath of Devotion Spells` feature carries the always-prepared text approved by QA (235 characters; the feature text field is limited to 300). It is set in `characterRecordOathOfDevotionSpells`, which runs on the base feature list, so both the fill path and the build path record it. The text names the spells for levels 3, 5, 9, 13 and 17, as in `subclasses.json`. Regression test: `character_oath_test.go`.

### Stage 0 prompt and output fixes (LGN-619)

- Output that is not JSON after a `stop` finish is `llm.ErrInvalidOutput` (wraps `llm.ErrPermanent`). The OpenRouter client returns the response with the error, the worker and geneval hand its output to the normal parse, and the output is a schema problem: it spends one of the schema retries and ends as `invalid_output` when they run out, not `provider_failed`. Truncated JSON (`length`) is still transient.
- A character name needs at least two letters or digits (`characterNameValid`). A name such as `,` passes the non-empty check but fails the sheet checker (`name is empty`), so `ParseCharacterOrder` now rejects it as a schema problem.
- The stat block prompt (NPC and enemy) states a challenge rating scale by party level, with the weak fractions only for weak creatures. The scale is written for this prompt, not taken from the evaluation cases. Changing the guidance changes the prompt version hash; the version number stays.
- The judge default output limit is 16000 tokens (`JUDGE_MAX_TOKENS`, was 8000), so a long rationale is not cut off. The criteria are unchanged.
- Tests: `worker_invalid_output_test.go`, `character_name_test.go`, `TestGenerateNonJSONContentIsInvalidOutput` (openrouter), `prompt_guidance_test.go`, `evals/generation/judge_test.go`.

### Prompt token and call measurement (LGN-620)

- `geneval -layers` prints the estimated tokens (characters / 4, rounded up; the repo has no tokenizer, so this is an estimate) of each prompt layer for the character, NPC and enemy kinds: preamble, brief, guidance, fields and the output schema, which is sent on every call. `TestMeasureLayersWithinSnapshot` fixes the current totals as limits (character 5349, NPC 3941, enemy 3931). The NPC and enemy limits rose from 3860 and 3850 when the LGN-619 CR scale guidance (about 80 characters) was added; the character limit is unchanged. Raising a limit needs a reason in the PR.
- `geneval -trace-summary <trace.jsonl>...` counts provider calls per generation from C7 trace files: one trace line per call; a generation starts at the line with `attempt == 1`; the rejected-output summary line is not a call. It prints cases, calls, the calls histogram and the real prompt and completion tokens per kind.
- Current baseline from the C7 round c7-20261211T122253Z is in `/data/OpenBot/Shared/legnaris/lgn595/etapa1-medicao/SUMMARY.md`. Control traces do not record prompt tokens (zero), so the token comparison is candidate-only.
- Helper: `generation.MeasurePromptLayers` (`prompt_layers.go`) returns the layers that `SystemPrompt` joins; it does not change the prompt.

### Provider call budget and recovery (LGN-621)

- One generation makes at most `MaxProviderCalls` (3) provider calls. The budget counts the transport retry too: a transient failure followed by a rejected output leaves one call for the schema retry. When the budget runs out, the job ends with the code of its last outcome: `invalid_output` after a rejected output, `provider_failed` after a transport failure.
- A character build with mechanical violations is delivered with the corrected choices on the same call; there is no repair call for violations. Build parse errors and build errors still retry inside the budget.
- The job lease is `LeaseDurationFor`: 3 × LLM timeout, 2 backoffs, the settle time and the margin. At the default LLM timeout (120 s) the lease is 391 s (was 751.5 s with six calls).
- Each claimed generation records its prompt version on the running document before the first provider call (`JobStore.RecordPrompt`). A failed record is logged and the job continues; completion and failure still write the version.
- A failure write with empty metadata (the lease reaper, `FailExpired`) no longer clears the prompt version, catalog version or model already on the document.
- Tests: `worker_budget_test.go`, `store_fail_fields_test.go`; the character tests `CorrectsIncompleteBuildWithoutRetry`, `DeliversCorrectedBuildOnFirstCall` and `DeliversCorrectedBuildWithoutAskingAgain` replace the repair-call expectations.

### Output metrics and character build results (LGN-630)

Three worker counters, all labelled by response model and prompt version:

- `legnaris_gen_ai_invalid_output_total`: one per rejected reply, for all three kinds. A failed correction counts here too.
- `legnaris_gen_ai_schema_retry_total`: one per rejected reply that was not the last schema attempt. A failed correction never retries.
- `legnaris_gen_ai_character_builds_total{result}`: one per 5E Character build that reached a result. `accepted` is delivered with no counted mechanical violation (choices the request does not constrain, such as size, Skillful, Origin feat, lineage or ancestry, and concept gear, may still be replaced; see [validation](validation.md)), `corrected` is delivered with corrected choices, `correction_failed` ends the job as `invalid_output`. A rejected reply and an assembly error have no result, and NPC and enemy jobs never count. With today's correction rules `correction_failed` is not expected to occur.

The share of corrected characters is `result="corrected"` over the sum of all results.

`mechanical_violations` in the worker log and the eval trace is the count for the build the model chose. `Metadata.MechanicalViolations` is not stored: after a successful correction it holds the count left on the corrected build, and after a failed one the model's count.

### Eval harness shares the worker's loop (LGN-631)

`geneval` no longer has its own generation loop. `generation.DraftCharacter` (character build) and `generation.DraftSheet` (NPC and enemy) hold the schema-attempt loop, the repair rules and the call budget that the worker uses; `geneval` (`draftCharacter`, `draft`) supplies only the provider transport (`evalDraft.call`, with transport retries spending the same `generation.CallBudget`) and the trace (`evalDraft.record`). Each schema attempt is reported once to the caller as `generation.Attempt`, with its outcome.

- A character build with mechanical violations is corrected on the same provider call and delivered (`AttemptCorrected`). It is no longer sent back to the model, so a violating generation costs one call, as in the worker.
- Each generation spends at most `MaxProviderCalls` (3) provider requests, transport retries included, for all three kinds.
- Trace attempts: `success` for an accepted or corrected sheet (`mechanical_violations` is the count of the build the model chose), `repair` for a rejected reply, `failed` for a non-output error, and the final `failed` entry with `output rejected after N attempts` when the schema attempts or the budget end. `N` counts the schema attempts that got a reply, for all three kinds, so a transport retry or a tool round does not add one; a tool call the budget cannot answer is the rejected reply of its attempt. The character tests compare calls and sheet between `draftCharacter` and `DraftCharacter`, the same function the worker calls.
- The control of a C7 round is `origin/main` built in its own worktree: `evals/generation/c7.sh` copies `run.sh` from the control tree (`run.sh.c7`) and `repetition.sh` builds `geneval` from the tree it runs in, so the control keeps measuring `main`'s own harness and loop. The judge and the report are shared by both passes (they run from the candidate tree).

### Concept gear in the deterministic build (LGN-641)

- `ReadSelection` reads the weapons and armor, shields included, that the concept names as whole words (a plural `s` is allowed) and stores them in `Selection.Gear`, in concept order.
- Only gear the class can use counts: a weapon needs its category in the class weapon training and no weapon restriction for that category; armor needs its category in the class armor training, with shields matched as `shields`. Other gear is ignored by the build.
- When a usable item is in one of the class starting-equipment options, the build uses the option that holds the most cited items. The model's `classEquipment` label is then ignored, with no violation.
- When no option holds them, the build uses the class gold option and buys the cited items in concept order while their price fits the gold. The build does not add a cited item it cannot pay for; the item stays only where the model wrote it in `conceptNotes`. Silver change is dropped because the sheet stores whole GP.
- Armor rule: a sheet never ends without armor when armor is affordable. On a gold option, when no armor is bought, the build buys the best armor the class can wear (armor training, Strength minimum met by the build's Strength, price within the remaining gold; higher AC first, then lower price). This applies to a gold option the model picks without concept gear too.
- Limit: a breastplate (400 GP) cannot be bought from a 150 GP option; the build keeps the armor it can afford and does not sell or skip the cited items to fit another rule.
- Attacks and armor class come from the inventory, so they follow the items that were bought.
- Examples: a fighter who favors a longsword and shield gets Longsword (15 GP), Shield (10 GP) and Chain Mail (75 GP) from option C; a paladin with a greatsword and a breastplate buys the greatsword (50 GP) and Chain Mail (75 GP) from the 150 GP option B, and the breastplate stays out.
- The prompt and the schema are unchanged; the model still writes `classEquipment`, and the build overrides it only when cited gear is usable.
- Tests: `character_concept_gear_test.go`.

### Tool loop (LGN-624 PR 4)

With `GENERATION_TOOLS_ENABLED=true` the character worker offers `lookup_catalog` and `validate_draft` to the model (`tool_loop.go`, `tool_prompt.go`). A character job sends the same first request as before plus `Tools`. When the reply carries tool calls, each is answered by name (an unknown name gets `unknown_tool` as a result, never a job failure), and the next call carries the user prompt, the assistant tool-call message and one tool message per call. A job has at most `MaxToolRounds` (2) tool rounds across all schema attempts; after the second round the next call goes without tools, and a tool call still returned then ends as invalid output through the existing repair path. Every provider call goes through the same breaker and transport retry as before. A job has `MaxToolCalls` (5) = `1 + MaxSchemaRetries + MaxToolRounds` calls, so its budget and lease grow: the lease covers five calls at the configured timeout, 632 s at the 120 s default. Each round is logged with the tool name, round number, latency and error code only, never the arguments or results. The prompt gets a short tools paragraph only with the flag on, and the prompt version gets the `+tools=1` marker, so the two versions are separated in metrics. With the flag off nothing changes: no `tools` field, the plain request body (pinned by `openrouter/testdata/request_without_tools.json`), the same `PromptVersion`, three calls per job and the 391 s lease. NPC and enemy generation do not offer tools in this version. The flag is off by default and is not set in production.

`CharacterSheetViolations` and `StatBlockSheetViolations` are the independent delivered-sheet
checks for the character and stat block/enemy paths. Internally each finding is a `Violation{Field, Reason}`
(`violation.go`): the field is the sheet path, with a trailing colon for group messages such as `spells:`, and
the string form that `DeliveredSheetViolations` returns is unchanged. `DeliveredViolations` returns the typed list.
`tools.go` holds the two character tools of LGN-624, offered to the model only when `GENERATION_TOOLS_ENABLED` is true (see Tool loop above): `lookup_catalog` (spells, subclasses and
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

### Telemetry and circuit breaker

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
