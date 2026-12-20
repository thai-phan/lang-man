#!/usr/bin/env python3
"""Import and merge Oxford 8, Cambridge 3, and American Heritage 4 StarDict dictionaries into langman.db."""

import gzip
import html
import json
import re
import sqlite3
import struct
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
DATA_SOURCE = ROOT / "data-source"
DB_PATH = ROOT / "backend" / "data" / "langman.db"
RULES_PATH = Path(__file__).resolve().with_name("word_input_rules.json")

_RULES = json.loads(RULES_PATH.read_text()) if RULES_PATH.exists() else {}
WORD_RE = re.compile(_RULES.get("word_regex", r"^[a-z][a-z'-]*$"))
TAG_RE = re.compile(r"<[^>]+>")
SPACE_RE = re.compile(r"\s+")

EXCLUDED_POS = set(_RULES.get("excluded_pos", [
    "geographical name",
    "biographical name",
    "biographical name, adjective",
    "abbreviation",
    "trademark",
    "foreign term",
    "symbol",
    "service mark",
    "collective mark",
    "certification mark",
]))
EXCLUDED_DEF_PREFIXES = tuple(p.lower() for p in _RULES.get("excluded_definition_prefixes", ["See ", "plural of ", "past tense of ", "past participle of ", "past of ", "simple past ", "third-person singular"]))
EXCLUDED_POS_SUBSTRINGS = tuple(s.lower() for s in _RULES.get("excluded_pos_substrings", ["plural", "past"]))

AHD_POS_MAP = {
    "n.": "noun",
    "v.": "verb",
    "tr.v.": "transitive verb",
    "intr.v.": "intransitive verb",
    "adj.": "adjective",
    "adv.": "adverb",
    "prep.": "preposition",
    "conj.": "conjunction",
    "pron.": "pronoun",
    "interj.": "interjection",
    "abbr.": "abbreviation",
    "geog.": "geographical name",
    "biog.": "biographical name",
    "sym.": "symbol",
}

# Oxford 8 regexes
RE_OXFORD_NAME_IPA = re.compile(r"<abr>NAmE</abr>.*?<c[^>]*>\[([^\]]+)\]</c>", re.S)
RE_OXFORD_BRE_IPA = re.compile(r"<abr>BrE</abr>.*?<c[^>]*>\[([^\]]+)\]</c>", re.S)
RE_ORANGE_POS = re.compile(r'<c c="orange">\s*([^<]+?)\s*</c>')
RE_TOP_BQ = re.compile(r"(?<!<blockquote>)<blockquote>(?!<blockquote>)(.*?)</blockquote>", re.S)

# Cambridge 3 regexes
RE_CAMB_US_IPA = re.compile(r"<abr>US</abr>.*?\[(?:</c><c[^>]*>)?([^\]<]+)", re.S)
RE_CAMB_UK_IPA = re.compile(r"<abr>UK</abr>.*?\[(?:</c><c[^>]*>)?([^\]<]+)", re.S)
RE_CAMB_LEVEL = re.compile(r'<c c="lightgreen">.*?</abr><c c="lightgreen">[^<]*</c>', re.S)

# AHD 4 regexes
RE_AHD_PRON = re.compile(r"</b>\s*\(([^)]+)\)")
RE_AHD_POS = re.compile(r"<abr>([^<]+)</abr>")
RE_AHD_BQ = re.compile(r"<blockquote><blockquote>(.*?)</blockquote></blockquote>", re.S)

IPA_RESPELLING_TOKENS = [
    ("tʃ", "ch"),
    ("dʒ", "j"),
    ("oʊ", "oh"),
    ("aʊ", "ow"),
    ("aɪ", "y"),
    ("eɪ", "ay"),
    ("ɔɪ", "oy"),
    ("ju", "yoo"),
    ("ɜːr", "er"),
    ("ɜr", "er"),
    ("ər", "er"),
    ("ɑːr", "ar"),
    ("ɑr", "ar"),
    ("ɔːr", "or"),
    ("ɔr", "or"),
    ("iː", "ee"),
    ("uː", "oo"),
    ("ɔː", "aw"),
    ("ɑː", "ah"),
    ("æ", "a"),
    ("ɛ", "eh"),
    ("e", "eh"),
    ("ɪ", "ih"),
    ("i", "ee"),
    ("ɒ", "ah"),
    ("ɔ", "aw"),
    ("ʊ", "uu"),
    ("u", "oo"),
    ("ʌ", "uh"),
    ("ə", "uh"),
    ("ɑ", "ah"),
    ("ŋ", "ng"),
    ("θ", "th"),
    ("ð", "th"),
    ("ʃ", "sh"),
    ("ʒ", "zh"),
    ("j", "y"),
    ("ː", ""),
    ("ˈ", ""),
    ("ˌ", ""),
    (".", "-"),
]


def clean_text(raw: str) -> str:
    txt = TAG_RE.sub("", raw)
    txt = html.unescape(txt)
    return SPACE_RE.sub(" ", txt).strip()


def ipa_to_respelling(ipa: str) -> str:
    s = ipa.strip().strip("/[]")
    if not s or s.startswith("-"):
        return ""
    parts = [p for p in re.split(r"[\s.]+", s) if p]
    out = []
    for part in parts:
        stressed = "ˈ" in part
        i = 0
        buf = []
        while i < len(part):
            matched = False
            for src, dst in IPA_RESPELLING_TOKENS:
                if part.startswith(src, i):
                    buf.append(dst)
                    i += len(src)
                    matched = True
                    break
            if not matched:
                ch = part[i]
                if ch.isalpha():
                    buf.append(ch)
                i += 1
        syl = "".join(buf)
        if syl:
            out.append(syl.upper() if stressed else syl.lower())
    return "-".join(out)


def parse_oxford(raw: str) -> tuple[str, str, str, list[str]] | None:
    m_pos = RE_ORANGE_POS.search(raw)
    pos = clean_text(m_pos.group(1)).lower() if m_pos else ""
    if not pos or pos in EXCLUDED_POS or any(sub in pos for sub in EXCLUDED_POS_SUBSTRINGS):
        return None

    m_ipa = RE_OXFORD_NAME_IPA.search(raw) or RE_OXFORD_BRE_IPA.search(raw)
    ipa = clean_text(m_ipa.group(1)) if m_ipa else ""
    resp = ipa_to_respelling(ipa) if ipa else ""

    defs = []
    seen = set()
    for m in RE_TOP_BQ.finditer(raw):
        block = m.group(1)
        if "<ex>" in block:
            continue
        d = re.sub(r"^\d+\.\s*", "", clean_text(block)).strip()
        if d and d not in seen:
            seen.add(d)
            defs.append(d)
        if len(defs) >= 8:
            break

    if not defs and not ipa:
        return None
    return pos, ipa, resp, defs


def parse_cambridge(raw: str) -> tuple[str, str, str, list[str]] | None:
    m_pos = RE_ORANGE_POS.search(raw)
    pos = clean_text(m_pos.group(1)).lower() if m_pos else ""
    if not pos or pos in EXCLUDED_POS or any(sub in pos for sub in EXCLUDED_POS_SUBSTRINGS):
        return None

    m_ipa = RE_CAMB_US_IPA.search(raw)
    ipa = clean_text(m_ipa.group(1)) if m_ipa else ""
    if not ipa or ipa.startswith("-"):
        m_uk = RE_CAMB_UK_IPA.search(raw)
        if m_uk:
            ipa = clean_text(m_uk.group(1))
    resp = ipa_to_respelling(ipa) if ipa else ""

    defs = []
    seen = set()
    for m in RE_TOP_BQ.finditer(raw):
        block = RE_CAMB_LEVEL.sub("", m.group(1))
        if "<ex>" in block:
            continue
        d = clean_text(block)
        if d and not d.startswith("Thesaurus") and d not in seen:
            seen.add(d)
            defs.append(d)
        if len(defs) >= 8:
            break

    if not defs and not ipa:
        return None
    return pos, ipa, resp, defs


def parse_ahd(raw: str) -> tuple[str, str, str, list[str]] | None:
    m_pos = RE_AHD_POS.search(raw)
    raw_pos = clean_text(m_pos.group(1)).lower() if m_pos else ""
    pos = AHD_POS_MAP.get(raw_pos, raw_pos)
    if not pos or pos in EXCLUDED_POS or any(sub in pos for sub in EXCLUDED_POS_SUBSTRINGS):
        return None

    m_pron = RE_AHD_PRON.search(raw)
    pron = ""
    if m_pron:
        pron = clean_text(m_pron.group(1)).split(",")[0].strip()

    defs = []
    seen = set()
    for m in RE_AHD_BQ.finditer(raw):
        d = re.sub(r"^(?:\d+|[a-z])\.\s*", "", clean_text(m.group(1))).strip()
        if d and d not in seen:
            seen.add(d)
            defs.append(d)
        if len(defs) >= 8:
            break

    if not defs and not pron:
        return None
    return pos, pron, "", defs


def iter_stardict(folder: Path):
    idx_path = next(folder.glob("*.idx"))
    dz_path = next(folder.glob("*.dict.dz"))
    idx_data = idx_path.read_bytes()
    with gzip.open(dz_path, "rb") as f:
        dict_data = f.read()

    pos = 0
    n = len(idx_data)
    while pos < n:
        nul = idx_data.index(b"\x00", pos)
        raw_word = idx_data[pos:nul].decode("utf-8", errors="replace").strip()
        if not raw_word or not raw_word[0].islower():
            pos = nul + 9
            continue
        word = raw_word.lower()
        offset, size = struct.unpack(">II", idx_data[nul + 1 : nul + 9])
        pos = nul + 9
        if not WORD_RE.match(word):
            continue
        yield word, dict_data[offset : offset + size].decode("utf-8", errors="replace")


def import_dict(conn: sqlite3.Connection, folder_name: str, source_name: str, parser, is_ipa: bool) -> int:
    folder = DATA_SOURCE / folder_name
    if not folder.exists():
        print(f"Skipping missing {folder_name}")
        return 0

    vocab_rows = []
    phon_rows = []
    seen = set()
    for word, raw in iter_stardict(folder):
        if word in seen:
            continue
        parsed = parser(raw)
        if parsed is None:
            continue
        seen.add(word)
        pos, pron, resp, defs = parsed
        primary_def = defs[0] if defs else ""
        if primary_def.lower().startswith(EXCLUDED_DEF_PREFIXES):
            continue
        vocab_rows.append(
            (word, pos, resp, pron, primary_def, json.dumps(defs, ensure_ascii=False), source_name)
        )
        if is_ipa and pron:
            phon_rows.append((word, f"/{pron}/", resp, source_name))

    conn.executemany(
        """
        INSERT INTO vocabulary (
            word, pos, respelling, pronunciation, definition, definitions_json, source, updated_at
        )
        VALUES (?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
        ON CONFLICT(word) DO UPDATE SET
            pronunciation = CASE WHEN vocabulary.pronunciation = '' THEN excluded.pronunciation ELSE vocabulary.pronunciation END,
            respelling = CASE WHEN vocabulary.respelling = '' THEN excluded.respelling ELSE vocabulary.respelling END,
            definitions_json = CASE WHEN vocabulary.definitions_json = '[]' THEN excluded.definitions_json ELSE vocabulary.definitions_json END,
            definition = CASE WHEN vocabulary.definition = '' THEN excluded.definition ELSE vocabulary.definition END,
            pos = CASE WHEN vocabulary.pos = '' THEN excluded.pos ELSE vocabulary.pos END,
            updated_at = CURRENT_TIMESTAMP
        """,
        vocab_rows,
    )
    if phon_rows:
        conn.executemany(
            """
            INSERT INTO word_phonetics (word, phonetic, respelling, source, updated_at)
            VALUES (?, ?, ?, ?, CURRENT_TIMESTAMP)
            ON CONFLICT(word) DO NOTHING
            """,
            phon_rows,
        )
    conn.commit()
    print(f"Processed {source_name}: {len(vocab_rows)} valid entries")
    return len(vocab_rows)


def main() -> None:
    conn = sqlite3.connect(str(DB_PATH))
    try:
        import_dict(
            conn,
            "stardict-Oxford_Advanced_Learner_s_Dictionary-2.4.2",
            "oxford-8",
            parse_oxford,
            True,
        )
        import_dict(
            conn,
            "stardict-Cambridge_Advanced_Learners_Dictionary_3th_Ed-2.4.2",
            "cambridge-3",
            parse_cambridge,
            True,
        )
        import_dict(
            conn,
            "stardict-American_Heritage_Dictionary_4th_Ed-2.4.2",
            "american-heritage-4",
            parse_ahd,
            False,
        )

        counts = conn.execute(
            "SELECT source, COUNT(*) FROM vocabulary GROUP BY source ORDER BY COUNT(*) DESC"
        ).fetchall()
        total = conn.execute("SELECT COUNT(*) FROM vocabulary").fetchone()[0]
    finally:
        conn.close()

    print(f"\nUnified vocabulary total: {total}")
    for src, cnt in counts:
        print(f"  - {src}: {cnt}")


if __name__ == "__main__":
    main()
