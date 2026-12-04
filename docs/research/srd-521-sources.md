# SRD 5.2.1 structured sources (LGN-574)

Throwaway research note. Scope: which structured (machine-readable) sources of the 5E SRD 5.2.1 exist, their coverage, license, fidelity, version, and how much manual curation a versioned catalog in Legnaris would still need. Checked on 2026-12-04 against the sources linked below; no source was byte-compared with the official PDF.

## Short answer

- The primary source is a PDF (plus localized PDFs and a converter guide) published by Wizards of the Coast on D&D Beyond. It has no official structured export. The license is CC-BY-4.0 and the page itself says so.
- Among the structured projects checked, **none is a verified, official-fidelity SRD 5.2.1 JSON dataset**. The 5.2.1 candidates are Markdown conversions (`downfallx/dnd-5e-srd-markdown`, claimed as "all content", self-described as community-maintained). The popular JSON APIs (`5e-bits/5e-srd-api`, `5e-database`, Open5e) are not confirmed as 5.2.1 from their public pages; they are most likely built on SRD 5.1 (the 2014 rules), and that needs confirming from their data folders before anyone relies on them.
- A versioned catalog for Legnaris cannot be generated from any of these without manual work. Use the official PDF as the source of truth, and treat any third-party file as a draft to be checked against it. The manual part is still the bulk of the work (see "Curation remaining").

## Sources

### Primary: Wizards of the Coast SRD 5.2.1

- Page: https://www.dndbeyond.com/srd (also listed as dndbeyond.com/srd)
- Format: PDF only. The page lists the English SRD v5.2.1, a "Converting to SRD v5.2.1" guide, and PDFs in German, Spanish, French and Italian. No JSON, CSV or other structured export.
- Version: SRD v5.2.1, "Published: May 01, 2025" for the English download (page last updated 2026-03-02 per the page).
- License: the page states the SRD "will be released exclusively under Creative Commons (CC-BY-4.0)". Attribution is required; the required statement lives in the document's legal section.
- Changes 5.2 to 5.2.1: the page states none specifically. It says SRD 5.2 "already includes all second-printing errata as of its release", and future versions may carry errata. The 5.2.1 changelog is therefore not on the page and was not found.
- Note: the same CC-BY text in `docs/legal` and `/srd` already attributes the SRD; this matches `context/catalog-provenance.md`.

### Candidate structured sources

| Source | Format | Version | License (as stated) | Coverage (as stated) | Fidelity to the PDF | Verdict |
| --- | --- | --- | --- | --- | --- | --- |
| `downfallx/dnd-5e-srd-markdown` (github.com/downfallx/dnd-5e-srd-markdown) | Markdown, GFM tables, about 13 content files (flat root, e.g. `classes.md`, `spells.md`, `monsters-A-Z.md`, `equipment.md`, `feats.md`, `magic-items.md`, `character-origins.md`), about 1.9 MB | SRD 5.2.1 (README and FAQ) | CC BY 4.0 | 12 classes, SRD subclasses only, "500+ spells", "400+ monsters", species/backgrounds in `character-origins.md`, feats, equipment, magic items | README claims "All content from the official SRD 5.2.1 is preserved" and "Preserve all official content exactly as written" (contributor guideline). Self-described as "community-maintained" and "an independent conversion", not affiliated with Wizards. Counts are the repo's own claims and were not checked. CHANGELOG URL returned 404 (not verified). | Best 5.2.1 candidate; Markdown, not JSON. Usable as a reference copy, but it still needs a check against the PDF. |
| `nemo-illusionist/ttrpg_srd_markdown` (aggregated site OmnisGM-Rules) | Markdown sources in `src/`, Astro static site | Lists D&D SRD 5.1 and 5.2.1 as done; folder named `srd-5.2`; the version inside is unclear from the page | Content CC BY 4.0; code MIT | Not measured | Unclear whether `srd-5.2` is 5.2 or 5.2.1. Would need the folder contents to decide. |
| `5e-bits/5e-srd-api` (github.com/5e-bits/5e-srd-api) | REST API over a JSON database (`packages/5e-database`) | Not stated on the repo README | MIT stated for the project; the page does not say whether MIT covers the SRD data | Not stated on the README; the API is known to cover classes, spells, monsters, etc., but this was not confirmed on the README | Not checked against the PDF. Version unconfirmed; the data is most likely SRD 5.1 (2014). |
| `adrpadua/5e-database` | JSON loaded to MongoDB | Not stated | MIT for project; underlying material OGL 1.0a | Not stated | Repo is archived (read-only as of 2026-10-02) and points to 5e-srd-api. Do not use as a 5.2.1 source. |
| Open5e API (open5e.com/api-docs) | REST API (v1, v2) | Document key `srd-2024` appears in an example, which suggests 2024-rules content; no explicit "5.2.1" statement | Not checked per document | Endpoints named on the docs: `/v2/creatures/`, `/v2/species/`, `/v2/search/`; classes, spells, backgrounds, feats and magic items were not confirmed as endpoints | Version unconfirmed. Worth a direct check of `/sources`. |
| `benwebber/srd5`, `vorpalhex/srd_spells`, `alchemyrpg/5e-srd`, `oznogon/cc-srd`, `polymorph` | Mixed (JSON, CSV, text) | Described as SRD 5.1 in search snippets | Not checked | Narrow (e.g. spells only for `srd_spells`) | Not 5.2.1 as far as the descriptions show. |

## Answers to the research questions

### Format

- Official: PDF only. No structured export.
- Structured 5.2.1 candidates: Markdown (`downfallx`) and an aggregated Markdown site (`nemo-illusionist`). No checked project publishes a 5.2.1 JSON dataset.
- Structured JSON projects found (`5e-srd-api`, `5e-database`, Open5e) are not confirmed as 5.2.1.

### Coverage (classes, subclasses, features by level, species, backgrounds, feats, spells by class and level, equipment and magic items, monsters with CR)

- Only the Markdown `downfallx` repo was read in enough detail to list coverage, and only from its README: classes, SRD subclasses, species and backgrounds in `character-origins.md`, feats, spells, monsters, equipment, magic items. Features by level, spells by class and level, and monster CR were not confirmed in the README and need a file check.
- The JSON APIs were not checked at the entity level.

### License

- Official SRD 5.2.1: CC-BY-4.0, attribution required (D&D Beyond page).
- `downfallx` and `nemo-illusionist` content: CC BY 4.0 as stated on their pages. Their code is MIT (aggregated site). The `downfallx` LICENSE file was not readable (404 on the fetched path), so the stated license is from the README and the project page.
- `5e-srd-api`: MIT for the project; the data's license statement was not found on the README. `5e-database`: MIT project, OGL 1.0a material.

### Fidelity to the official document

- Not verified byte-for-byte or entity-by-entity for any source. The `downfallx` README claims full preservation; this is a claim, not a check.
- Required before use: a diff of each shipped entity against the PDF text. This is part of the curation estimate below.

### 5.2.1 versus 5.1

- Official: 5.2.1 is the target; the D&D Beyond page says 5.2 already includes second-printing errata.
- 5.2.1 confirmed only for `downfallx` (README and FAQ) and as "listed" for the aggregated site.
- JSON APIs and `5e-database`: not confirmed; the earlier-version assumption is plausible but unverified. Do not assume either way.
- Catalog consequence: `context/catalog-provenance.md` ties the 5E templates to SRD 5.2.1. Any API data sourced from an unconfirmed version would violate that statement.

### Curation remaining for a versioned catalog in Legnaris

Starting from a Markdown or JSON source and a check against the PDF, the manual work that remains is:

1. Choose and pin one source. Record its version, commit and license in the provenance inventory (`context/catalog-provenance.md`), with one row per shipped template or block.
2. Per-entity diff against the PDF for every shipped entity used (species, backgrounds, classes and subclasses, feats, spells used by the templates, the stat-block vocabulary). Automated diffing is possible; the decision on each mismatch stays manual.
3. Map source fields to Legnaris template fields and labels. All labels are own text and must avoid the denylist (`fifthEditionDenylist` in `backend/internal/sheet/template/game_system.go`). Source names are SRD terms; their use is allowed under the attribution in `GET /licenses`.
4. Keep the feature-by-level and spell-by-class-and-level mappings as reviewed data. No checked source publishes them in a verified form for 5.2.1.
5. Keep the denylist scan as the final gate: a source may contain product-identity terms outside the SRD names (for example the publisher name or product titles) that must not ship.
6. Version the catalog as `<slug>_v<N>`; a 5.2.1 change to rules text is an incompatible change for templates that store values.

Estimate: a Markdown source reduces the parsing work but not the review work. The review is the larger part, so treat any third-party source as a draft and keep the PDF as the authority.

## Open questions

- Confirm `downfallx` file-level counts (spells, monsters, CR, features by level) against the PDF.
- Confirm the version inside `nemo-illusionist/ttrpg_srd_markdown/srd-5.2`.
- Confirm the data version of `5e-srd-api` and Open5e (`/sources`), and whether either has a 5.2.1 release.
- Obtain the 5.2.1 PDF and check the legal text's exact attribution wording against `srd.attribution` in `web/src/l10n/strings.ts`.
- Check whether `downfallx`'s LICENSE and CHANGELOG are available at other paths (the fetched paths returned 404).

## Sources (primary first)

- https://www.dndbeyond.com/srd (SRD 5.2.1 page, PDF downloads, CC-BY-4.0 statement)
- https://github.com/downfallx/dnd-5e-srd-markdown (5.2.1 Markdown conversion; README)
- https://github.com/nemo-illusionist/ttrpg_srd_markdown (aggregated site with SRD 5.1 and 5.2 folders; repo viewed via OmnisGM-Rules project page)
- https://github.com/5e-bits/5e-srd-api (REST API; README)
- https://github.com/adrpadua/5e-database (archived JSON database)
- https://open5e.com/api-docs (Open5e API docs)
- Repo-local: `context/catalog-provenance.md`, `context/generation.md`, `backend/internal/sheet/template/game_system.go` (denylist)
