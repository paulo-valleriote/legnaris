# Catalog provenance

## Purpose

Names the origin of every shipped block of catalog copy, so a reviewer can tell own content from SRD 5.2.1 material and confirm that no product-identity term ships outside the required legal attribution.

## Why

Templates are code-defined reviewed content built at boot; a Sheet stores `template_id` and a Campaign stores template ids in its scope, so renaming a published id breaks stored data. An incompatible template change therefore needs a new version (`<slug>_v<N>`) and the previous one stays readable as `retired`. The 5E catalog adapts SRD 5.2.1 material under CC-BY-4.0, whose attribution is required and rendered at `/srd`; product-identity names such as the publisher, its game and its monsters are excluded by `fifthEditionDenylist`. Provenance is manual because no automated source can decide whether a label is an SRD term or an invented one; the tests enforce coverage and the denylist scan, not the truth of each line.

## Flows

- Adding a shipped template: pick `<slug>_v<N>`, add its inventory line below, run the catalog policy tests.
- Publishing an incompatible change: create the next version, mark the previous `retired`, keep its inventory line; Sheets and Campaigns that hold the old id keep resolving it.
- CI: `catalog_policy_test.go` checks the ID pattern, uniqueness, retired resolution, provenance coverage, the denylist scan over the shipped catalog and fixtures, and the web l10n scan; `generation/validate.go` applies the same denylist to generated output.
- Regenerating the rules passages: download the official PDF (URL under Content catalog), run `node scripts/srd/extract-text.mjs <pdf> <pdfjs-dist>/legacy/build/pdf.mjs <srd.txt> 107-175` (the last argument reads the spell pages column by column, because the PDF stores some blocks there out of visual order), then `go run ./backend/cmd/srdpassages -in <srd.txt> -out backend/internal/rules/data/passages.json`. `pdfjs-dist` is a local tool and is not a repository dependency.
- Editing `/srd`: `srd.attribution` is the single allow-listed occurrence of the publisher name; the web test proves it and `srd.adaptation` render at `/srd` and that the landing and demo footers link there.

## Contracts

- Every template carries `license`: `own` (the empty value normalizes to it), `cc-by-4.0` or `orc`; any other value fails boot. The legal text is served only by the public `GET /licenses`, in Go, with the section shape `{id, title, notice, changes?, attribution?, reserved_material}`: the CC-BY section carries the SRD notice and the adaptation text in `changes` with no `attribution`, and the ORC section carries the Chaosium `attribution` with no `changes`. The web renders `notice`, then `changes`, then `attribution`, then `reserved_material`. Until the LGN-544 web PR lands, `web/src/l10n/strings.ts` still keeps the old copy; that PR moves the `/srd` screen to the endpoint and removes the duplicated strings.
- A shipped template id is `<slug>_v<N>`, where `slug` matches `^[a-z][a-z0-9_]*$` and `N` starts at 1; ids are immutable after publication, and a slug or version is never reused.
- `fifthEditionDenylist` matching is case-insensitive, accent-insensitive and whole-word: `official` does not catch `officially`, and `race` does not catch `races`. `D&D` is a punctuation token.
- Every denylist term has an explicit disposition in `catalog_policy_test.go`: banned from shipped catalog copy, or allowed in one named place. The only allowed occurrence is `srd.attribution`, the CC-BY legal text in `web/src/l10n/strings.ts` rendered only at `/srd`; the scan reports file and key for anything else.
- The denylist covers the 5E product identity terms and the genre terms (`Call of Cthulhu`, `Chaosium`, `RuneQuest`, `Pendragon`, `Fantasy World`, `Futureworld`, `Superworld`, `BRP`, `Basic Roleplaying`, `d20 Modern`, `d20 System`, `Modern SRD`, `Cepheus Engine`, `Samardan Press`, `Traveller`, `Mongoose`, `Far Future Enterprises`, `WotC`); the only allowed occurrence is the matching block served by `GET /licenses`, and the scan never reads user Sheets.
- The denylist scan covers shipped template copy (id, name, prompt guidance per kind, field keys and labels, option/column labels, list labels and columns, reset action ids and labels, generation enums), the game system (name, compatibility label, brief, notice, allowed class/species/background/condition names), the `sheettest` fixtures and the web l10n. It does not scan user Sheets, generated output or web test fixtures; generation output uses the same list in its own validator.
- The inventory, one row per shipped template plus the legal blocks:
  | Template / block | License | Provenance |
  | --- | --- | --- |
  | `fantasy_v1` | own | own content; no third-party text. |
  | `fifth_character_v1` | cc-by-4.0 | own structure and labels; class, species, background and condition names from the System Reference Document 5.2.1, attributed through `GET /licenses`. |
  | `fifth_stat_block_v1` | cc-by-4.0 | own structure and labels; SRD 5.2.1 names and stat-block vocabulary, attributed through `GET /licenses`. |
  | `srd-5.2.1+1` / `classes` | cc-by-4.0 | Content catalog classes: SRD 5.2.1 names and mechanical class data, converted from the cited Markdown draft and checked against the official PDF; own JSON structure. |
  | `srd-5.2.1+1` / `subclasses` | cc-by-4.0 | Content catalog subclasses: SRD 5.2.1 names, features by level and always-prepared spells, checked against the official PDF; own JSON structure. |
  | `srd-5.2.1+1` / `species` | cc-by-4.0 | Content catalog species and lineages: SRD 5.2.1 names, sizes, speeds, traits, options and granted spells, checked against the official PDF; own JSON structure. |
  | `srd-5.2.1+1` / `backgrounds` | cc-by-4.0 | Content catalog backgrounds: SRD 5.2.1 ability choices, feat id/option, skills, tool and equipment, checked against the official PDF; own JSON structure. |
  | `srd-5.2.1+1` / `feats` | cc-by-4.0 | Content catalog feats: SRD 5.2.1 category, level, prerequisites, repeatable, choices and mechanics, checked against the official PDF; own JSON structure. |
  | `srd-5.2.1+1` / `invocations` | cc-by-4.0 | Content catalog eldritch invocations: SRD 5.2.1 levels, prerequisites, repeatability and mechanics, checked against the official PDF; own JSON structure. |
  | `srd-5.2.1+1` / `metamagic` | cc-by-4.0 | Content catalog Metamagic options: SRD 5.2.1 Sorcery Point costs and mechanics, checked against the official PDF; own JSON structure. |
  | `srd-5.2.1+1` / `spells` | cc-by-4.0 | Content catalog spells: SRD 5.2.1 level, school, class list, casting time and trigger, range, components (V/S/M and material name, cost in CP and minimum flag, per-item cost, wear requirement, consumption and multi-component breakdown with quantity), class-list conflict details, duration (including up-to), concentration and ritual, checked against the official PDF; own JSON structure. All 339 spells (levels 0-9). |
  | `srd-5.2.1+1` / `equipment` | cc-by-4.0 | Content catalog equipment: SRD 5.2.1 weapons, armor, gear and tools with exact CP costs and ounce weights, weapon properties/mastery, armor AC/Strength/Stealth, variants, ammunition quantities, pack contents and conditional weight notes (the Waterskin weight is the full container), checked against the official PDF; own JSON structure. |
  | `srd-5.2.1+1` / `tags` | own | Editorial tag vocabulary: 22 closed tags in two axes (10 function and 12 theme, including acid and the exclusive common fallback), applied to spells, equipment and feats; tag ids are not SRD text. |
  | `srd-5.2.1+1` / rules passages | cc-by-4.0 | Rules text of level-up choices (spells, feats, class features, subclass features, eldritch invocations, Metamagic), extracted from the official SRD 5.2.1 PDF; only layout is changed. |
  | `horror_v1` | orc | own structure and labels; Basic Roleplaying-derived rules under ORC, attributed through `GET /licenses`. |
  | `srd.attribution` | cc-by-4.0 | required CC-BY-4.0 legal text, the `notice` served by `GET /licenses` and rendered at `/srd`. |
  | `srd.adaptation` | cc-by-4.0 | own text describing how the rules were adapted, the `changes` served by `GET /licenses`. |
  | `orc` | orc | literal ORC notice, Basic Roleplaying attribution and Reserved Material, served by `GET /licenses`. |
- The game-system compatibility copy is `5E compatible`; no other publisher or affiliation claim ships.

### Rules passages

`backend/internal/rules` embeds the rules text apart from the Content catalog, which stays names and mechanical data. There is one entry per spell, feat, eldritch invocation, Metamagic option, class feature name per class and subclass feature; species traits are out. A catalog feature variant such as `Action Surge (two uses)` belongs to the entry of its base name. An entry is one passage, or several when its text passes 1600 characters or the feature has a second `Level N` heading.

- Ids are `<kind>/<catalog id>`, or `<kind>/<class or subclass id>/<feature slug>` for features; later parts add `#2`, `#3`. `entry_id` is the id without the part.
- Every entry has a passage or is listed in `missing` with a reason. Only the 12 `Subclass feature` class table placeholders are missing.
- `Load` stamps each passage with `cc-by-4.0` and the `SRDAttribution` text of `backend/internal/license`; a caller that shows passage text shows that attribution with it.
- `page` is the PDF page where the entry's heading section starts.

### Rules search

`rules.NewIndex(passages).Search(question, limit)` ranks passages with BM25 over the entry name and the passage text, in memory. Words are letter and digit runs, lower-cased and without accents; there is no stemming, stop list, translation or glossary, so a Portuguese question matches the English text only through shared words. Ties are ordered by id. An empty question, a question with no matching word and a limit below 1 return no hit; only the first 2000 characters of a question are read.

`make eval-retrieval` reads `evals/retrieval/intents.json` (player intents in English and Portuguese that do not name their target entry) and prints, per language, how many have a passage of the expected entry in the first 5 results. It calls no model.

Baseline, measured 2026-12-30 on the 42 intents the owner approved: English 16/42 (38.1%), Portuguese 1/42 (2.4%). Both are below the 90% target of LGN-745; the search has not been tuned against these intents.

### Embeddings comparison

`make eval-embeddings` computes one vector per passage with `embeddinggemma:300m` on a local Ollama, then scores text search, embeddings and both on the same intents. It needs `ollama pull embeddinggemma:300m` once, forces CPU and adds no Go module. `make eval-retrieval` stays text only and needs no model.

- Passages are embedded as `title: <name> | text: <text>` and questions as `task: search result | query: <question>`; input over the model limit is an error, not cut.
- Vectors are committed in `backend/internal/rules/data/vectors.bin`; a test fails when they no longer match the passages, and `make eval-embeddings` regenerates them. Its header records the model, its digest, the dimensions and a fingerprint of the passage inputs, prefix included; a mismatch is refused. A model failure fails the eval.
- `rules.Fuse` combines the first 50 text and embedding results by reciprocal rank fusion with k = 60.

Measured 2026-12-30 on the same 42 intents, first 5 results. Model, prefixes, depth and k were fixed before measuring.

| Ranking | English | Portuguese |
| --- | --- | --- |
| Text | 16 (38.1%) | 1 (2.4%) |
| Embeddings | 32 (76.2%) | 30 (71.4%) |
| Combined | 24 (57.1%) | 25 (59.5%) |

Ollama reported 693 MB for the loaded model; latency per question on the development CPU was 27 ms median and 35 ms maximum; the 664 passages took 1 min 34 s. Embeddings pass the bar the owner set (at least 5 points over text search in Portuguese, no loss in English) and stay below the 90% target of LGN-745. The owner decided on 2026-12-30 to keep them.

`rules.Retriever` ranks by embeddings and returns text search results, with the cause in `Fallback`, when the model, its answer or the vectors are missing or wrong. A question with no word returns nothing without calling the model. It sends the question in the input format above, and reads the model digest on every question: another build than the one of the vectors falls back. `platform/ollama` is the client for the server and the eval; the retriever gives the digest and the vector one deadline together, `rules.QuestionTimeout` (2 s), not measured on the VPS. In production (LGN-752) the level-up worker searches with it: `rules.LoadVectors` reads the vectors shipped in `data/vectors.bin` for `rules.EmbeddingModel`, and questions are embedded by the `ollama` service at `OLLAMA_URL` (worker only). Without `OLLAMA_URL` (staging) or with vectors that cannot be read, the worker searches the text only. At start the worker embeds one fixed question in the background, retrying for about a minute, outside the question deadline; `OLLAMA_KEEP_ALIVE=-1` keeps the model loaded after that. A restart of the ollama service alone is not reloaded until the worker restarts. Each search answered by text search after a failure increments `legnaris_level_up_search_fallback_total`. The image `legnaris-ollama` (`deploy/ollama`) bakes the model in on a pinned `ollama/ollama` release; `ci-images.yml` fails the build when the model digest the image serves differs from the header of `vectors.bin`. The load time and the memory on the VPS are not measured yet (LGN-752 proof).

**Production runtime (LGN-752).** The `ollama` service in `deploy/docker-compose.yml` serves `embeddinggemma:300m` to the worker from `legnaris-ollama`: pinned image `ollama/ollama:0.40.26` (`deploy/ollama/Dockerfile`), `mem_limit: 1g`, `OLLAMA_KEEP_ALIVE=-1`, internal network only, no host port. The model is baked into the image, which `ci-images.yml` builds and checks against `vectors.bin` before it publishes; the VPS override pulls it by `IMAGE_TAG`. The pre-deploy check `deploy/cd/check-images.sh` does not cover this image: `deploy/vps/deploy.sh` runs `compose pull` before `up`, so a missing image leaves production on its running version. Staging marks the service `production-only` and keeps text search. Its memory on the VPS is read with `docker stats --no-stream legnaris-prod-ollama-1` (default container name) after real questions; that reading is not yet in this repository.

### Content catalog

The Content catalog is versioned as `srd-5.2.1+N`; `N` is `1` for the first classes
delivery. It ships names and mechanical data only, never rules prose. The authority is the
official SRD 5.2.1 PDF at
`https://media.dndbeyond.com/compendium-images/srd/5.2/SRD_CC_v5.2.1.pdf`; the conversion draft
is `downfallx/dnd-5e-srd-markdown` at commit
`1b4b99dcb786cdd1a2fb26f8acec1551191f1ca4` (README and LICENSE state CC BY 4.0), checked entity
by entity against that PDF. The catalog review sample per entity type is under
`backend/internal/sheet/catalog/review/`; classes are in `classes.txt` (Bard, Paladin, Fighter,
Sorcerer, Warlock, Wizard, Monk and Rogue), subclasses are in `subclasses.txt` (all 12),
species/lineages are in `species.txt` (9 species and 8 lineages), backgrounds are in
`backgrounds.txt` (all 4), feats are in `feats.txt` (all 17), eldritch invocations are in
`invocations.txt` (all 28), Metamagic options are in `metamagic.txt` (all 10), and the first spell
all 339 spells are in `spells.txt`; equipment is in `equipment.txt` (38 weapons, 13 armor, 79 gear
and 25 tools), and tags are in `tags.txt` (vocabulary, coverage and 25 examples). A later entity type may append to the
same catalog version, and an incompatible change starts `N+1`. Attribution is
served by `GET /licenses` and `/srd`; the shipped catalog avoids the product-identity denylist.

- The shipped-template ID table and the lifecycle contract are in [templates](sheets/templates.md).

## Known limits

- Provenance is a manual line; the test proves a line exists per shipped template, not that its description is accurate.
- The scan cannot see a past release, so slug/version reuse is a review rule, not an automated check.
- Web test fixtures that deliberately use a publisher name to exercise a picker are not product copy and are outside the scan; the scanner's own negative fixture proves the matcher.
- The denylist is a finite list; a new product-identity term needs a new entry and a disposition.
- The rules passages and their search are not served yet and the denylist scan does not read them. Tables inside an entry (spell stat blocks, feature tables) are flattened into running text, and class level tables are removed.
- The parser finds entries by heading and names the three sidebars it removes (breaking a Paladin oath, selling equipment, copying into a spellbook), so a new SRD revision needs its output reviewed. A word broken at a line end is joined unless the text writes it hyphenated elsewhere, the break follows a number or it is in the parser's short list of compounds.
- `spell/telekinesis` ends mid-sentence ("such as manipulating a simple tool,") because the text layer of the official PDF ends there; the missing words are not filled in.
- OGL 1.0a is not implemented: the modern and sci-fi material arrives later, and the OGL text plus its section 15 will be one more enum value and one more `GET /licenses` section.
- The genre templates are non-generatable and carry no game system, so the generation validator keeps each game system's own denylist; generated output cannot reach the genre catalog, and the genre terms are enforced by the catalog scan, not by `generation/validate.go`.
- The license texts are a legal statement, not legal advice; the user records the required pre-launch review.
