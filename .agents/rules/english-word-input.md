---
trigger: always_on
---

# English Word Input & Vocabulary Filtering Rules

Rules for importing, validating, and curating English vocabulary into `langman.db` (`vocabulary` and `word_phonetics`), aligned with `backend/scripts/word_input_rules.json`.

## 1. Included — American English Learning Vocabulary
- **Headword format**: Lowercase single-word entries matching `^[a-z][a-z'-]*$` (plus curated multi-word expressions from `wordpower.md`), deduplicated by `LOWER(TRIM(word))`.
- **Learning POS categories**:
  - Core parts of speech: `noun`, `verb`, `transitive verb`, `intransitive verb`, `adjective`, `adverb`, `preposition`, `conjunction`, `pronoun`, `interjection`, `verbal auxiliary`, `definite article`, and standard inflectional variants (`noun plural`, `verb imperative`, etc.).
  - Word-building roots: `combining form`, `prefix` (useful for vocabulary building alongside *Word Power Made Easy*).
- **Pronunciation priority (American English)**:
  1. **Phonetic Respelling** (primary stressed syllable in UPPERCASE, e.g. `MID-nyte`, `SKEJ-ool`).
  2. **US / NAmE IPA** (`NAmE` in Oxford 8, `US` in Cambridge 3) or US dictionary pronunciation (Merriam-Webster 11th, American Heritage 4th).
- **Source priority on merge**:
  - `wordpower.md` pedagogical fields (`chapter`, `sessions`, `examples`, `etymology`, `definition`) are always preserved and enriched with dictionary pronunciation/definitions.

## 2. Excluded — Skip Unnecessary Entries
Always skip dictionary entries matching any of the following:
- **Capitalized headwords** in raw `.idx` (proper nouns such as cities, countries, rivers, historical figures — e.g. `Aachen`, `Aalborg`, `Arkansas`).
- **Empty POS (`pos = ''`)** on external dictionary imports (allowed only for curated `wordpower.md` entries).
- **Cross-reference-only definitions** starting with `See ` (e.g. `See Ålborg.`).
- **Non-learning POS categories**:
  - `geographical name`
  - `biographical name`
  - `biographical name, adjective`
  - `abbreviation`
  - `trademark`
  - `foreign term`
  - `symbol`
  - `service mark`
  - `collective mark`
  - `certification mark`
- **Inflected forms (keep base/root form only)**:
  - Do not add plural or past-tense inflections (`-s`, `-es`, `-ed`) as separate entries when the base form exists.
  - Exclude entries whose POS contains `plural` or `past` (e.g. `noun plural`, `verb past`, `pronoun plural`), or whose definition starts with `plural of `, `past tense of `, `past participle of `, `past of `, `simple past `, or `third-person singular`.
- **Non-American dialect pronunciation variants**: Filter out `Britain`, `British`, `Canad`, `Scottish`, `Australian`, `Irish` variants when selecting primary US pronunciations.
