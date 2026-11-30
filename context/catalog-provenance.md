# Catalog provenance

## Purpose

Names the origin of every shipped block of catalog copy, so a reviewer can tell own content from SRD 5.2.1 material and confirm that no product-identity term ships outside the required legal attribution.

## Why

Templates are code-defined reviewed content built at boot; a Sheet stores `template_id` and a Campaign stores template ids in its scope, so renaming a published id breaks stored data. An incompatible template change therefore needs a new version (`<slug>_v<N>`) and the previous one stays readable as `retired`. The 5E catalog adapts SRD 5.2.1 material under CC-BY-4.0, whose attribution is required and rendered at `/srd`; product-identity names such as the publisher, its game and its monsters are excluded by `fifthEditionDenylist`. Provenance is manual because no automated source can decide whether a label is an SRD term or an invented one; the tests enforce coverage and the denylist scan, not the truth of each line.

## Flows

- Adding a shipped template: pick `<slug>_v<N>`, add its inventory line below, run the catalog policy tests.
- Publishing an incompatible change: create the next version, mark the previous `retired`, keep its inventory line; Sheets and Campaigns that hold the old id keep resolving it.
- CI: `catalog_policy_test.go` checks the ID pattern, uniqueness, retired resolution, provenance coverage, the denylist scan over the shipped catalog and fixtures, and the web l10n scan; `generation/validate.go` applies the same denylist to generated output.
- Editing `/srd`: `srd.attribution` is the single allow-listed occurrence of the publisher name; the web test proves it and `srd.adaptation` render at `/srd` and that the landing and demo footers link there.

## Contracts

- A shipped template id is `<slug>_v<N>`, where `slug` matches `^[a-z][a-z0-9_]*$` and `N` starts at 1; ids are immutable after publication, and a slug or version is never reused.
- `fifthEditionDenylist` matching is case-insensitive, accent-insensitive and whole-word: `official` does not catch `officially`, and `race` does not catch `races`. `D&D` is a punctuation token.
- Every denylist term has an explicit disposition in `catalog_policy_test.go`: banned from shipped catalog copy, or allowed in one named place. The only allowed occurrence is `srd.attribution`, the CC-BY legal text in `web/src/l10n/strings.ts` rendered only at `/srd`; the scan reports file and key for anything else.
- The denylist scan covers shipped template copy (id, name, prompt guidance per kind, field keys and labels, option/column labels, list labels and columns, reset action ids and labels, generation enums), the game system (name, compatibility label, brief, notice, allowed class/species/background/condition names), the `sheettest` fixtures and the web l10n. It does not scan user Sheets, generated output or web test fixtures; generation output uses the same list in its own validator.
- The inventory, one line per shipped template plus the legal blocks:
  - `fantasy_v1` — own content; no third-party text.
  - `fifth_character_v1` — own structure and labels; class, species, background and condition names from the System Reference Document 5.2.1 under CC-BY-4.0, attributed at `/srd`.
  - `fifth_stat_block_v1` — own structure and labels; SRD 5.2.1 names and stat-block vocabulary under CC-BY-4.0, attributed at `/srd`.
  - `srd.attribution` — required CC-BY-4.0 legal text, allow-listed, rendered only at `/srd`.
  - `srd.adaptation` — own text describing how the rules were adapted, rendered only at `/srd`.
- The game-system compatibility copy is `5E compatible`; no other publisher or affiliation claim ships.

## Code map

- `backend/internal/sheet/template/game_system.go` — `fifthEditionDenylist`, the game-system registry, its notice and allowed names.
- `backend/internal/sheet/template/seeders.go` — the shipped default templates and their catalog copy.
- `backend/internal/sheet/template/fifth_shared.go` — the shipped template ids.
- `backend/internal/sheet/template/registry.go`, `service.go` — id resolution, state checks and the retired read path.
- `backend/internal/sheet/template/catalog_policy_test.go` — the ID, provenance, denylist, l10n and fixture checks.
- `backend/internal/generation/validate.go` — the same denylist applied to generated content.
- `web/src/l10n/strings.ts` — `srd.attribution` and `srd.adaptation`.
- `context/sheets.md` — the shipped-template ID table and the lifecycle contract.

## Tools & dependencies

Go tests and `golang.org/x/text/unicode/norm` for accent-insensitive matching; the standard `regexp` package for whole-word matching; the CI `go test ./...` gate. No runtime dependency is added.

## Known limits

- Provenance is a manual line; the test proves a line exists per shipped template, not that its description is accurate.
- The scan cannot see a past release, so slug/version reuse is a review rule, not an automated check.
- Web test fixtures that deliberately use a publisher name to exercise a picker are not product copy and are outside the scan; the scanner's own negative fixture proves the matcher.
- The denylist is a finite list; a new product-identity term needs a new entry and a disposition.
