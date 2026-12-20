#!/usr/bin/env python3
"""Merge Merriam-Webster 11th Ed. StarDict entries into the unified vocabulary table in langman.db."""

import gzip
import html
import json
import re
import sqlite3
import struct
from pathlib import Path

from import_stardict_mw import parse_pronunciations

ROOT = Path(__file__).resolve().parents[2]
DICT_BASE = (
    ROOT
    / "data-source"
    / "stardict-Merriam-Webster_s_Collegiate_11th_Ed-2.4.2"
    / "Merriam-Webster_s_Collegiate_11th_Ed"
)
DB_PATH = ROOT / "backend" / "data" / "langman.db"
RULES_PATH = Path(__file__).resolve().with_name("word_input_rules.json")

_RULES = json.loads(RULES_PATH.read_text()) if RULES_PATH.exists() else {}
WORD_RE = re.compile(_RULES.get("word_regex", r"^[a-z][a-z'-]*$"))
TAG_RE = re.compile(r"<[^>]+>")
SPACE_RE = re.compile(r"\s+")
POS_RE = re.compile(r"<i><c><co>([^<]+)</co></c></i>")
ETYM_RE = re.compile(r"<b>Etymology:</b>\s*(.*?)</co>")
DATE_RE = re.compile(r"<b>Date:</b>\s*([^<]+)</co>")
DTRN_RE = re.compile(r"<dtrn>\s*(.*?)</dtrn>")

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


def clean_text(raw: str) -> str:
    txt = TAG_RE.sub("", raw)
    txt = html.unescape(txt)
    return SPACE_RE.sub(" ", txt).strip()


def parse_entry(word: str, raw: str) -> tuple[str, str, str, str, str, str, str] | None:
    ipas, resps = parse_pronunciations(raw)
    pron = ipas[0].strip("/") if ipas else ""
    resp = resps[0] if resps else ""

    defs: list[str] = []
    seen = set()
    for m in DTRN_RE.finditer(raw):
        d = clean_text(m.group(1)).lstrip(":").strip()
        if d and d not in seen:
            seen.add(d)
            defs.append(d)
        if len(defs) >= 8:
            break

    if not defs and not pron:
        return None

    pos_m = POS_RE.search(raw)
    pos = clean_text(pos_m.group(1)) if pos_m else ""
    pos_low = pos.lower()
    if not pos or pos_low in EXCLUDED_POS or any(sub in pos_low for sub in EXCLUDED_POS_SUBSTRINGS):
        return None

    etym_m = ETYM_RE.search(raw)
    etym = clean_text(etym_m.group(1)) if etym_m else ""

    date_m = DATE_RE.search(raw)
    wdate = clean_text(date_m.group(1)) if date_m else ""

    primary_def = defs[0] if defs else ""
    if primary_def.lower().startswith(EXCLUDED_DEF_PREFIXES):
        return None
    return (
        word,
        pos,
        resp,
        pron,
        primary_def,
        json.dumps(defs, ensure_ascii=False),
        etym,
        wdate,
        "merriam-webster-11",
    )


def ensure_columns(conn: sqlite3.Connection) -> None:
    cols = {row[1] for row in conn.execute("PRAGMA table_info(vocabulary)").fetchall()}
    if "pronunciation" not in cols:
        conn.execute("ALTER TABLE vocabulary ADD COLUMN pronunciation TEXT NOT NULL DEFAULT ''")
    if "definitions_json" not in cols:
        conn.execute("ALTER TABLE vocabulary ADD COLUMN definitions_json TEXT NOT NULL DEFAULT '[]'")
    if "word_date" not in cols:
        conn.execute("ALTER TABLE vocabulary ADD COLUMN word_date TEXT NOT NULL DEFAULT ''")
    conn.execute("CREATE INDEX IF NOT EXISTS idx_vocabulary_source ON vocabulary(source)")


def main() -> None:
    idx_data = Path(str(DICT_BASE) + ".idx").read_bytes()
    with gzip.open(Path(str(DICT_BASE) + ".dict.dz"), "rb") as f:
        dict_data = f.read()

    rows = []
    seen_words = set()
    pos = 0
    n = len(idx_data)
    while pos < n:
        nul = idx_data.index(b"\x00", pos)
        raw_word = idx_data[pos:nul].decode("utf-8", errors="replace").strip()
        offset, size = struct.unpack(">II", idx_data[nul + 1 : nul + 9])
        pos = nul + 9

        if not raw_word or not raw_word[0].islower():
            continue
        word = raw_word.lower()

        if not WORD_RE.match(word) or word in seen_words:
            continue
        entry = dict_data[offset : offset + size].decode("utf-8", errors="replace")
        parsed = parse_entry(word, entry)
        if parsed is None:
            continue
        seen_words.add(word)
        rows.append(parsed)

    conn = sqlite3.connect(str(DB_PATH))
    try:
        ensure_columns(conn)
        conn.executemany(
            """
            INSERT INTO vocabulary (
                word, pos, respelling, pronunciation, definition, definitions_json, etymology, word_date, source, updated_at
            )
            VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
            ON CONFLICT(word) DO UPDATE SET
                pronunciation = CASE WHEN excluded.pronunciation != '' THEN excluded.pronunciation ELSE vocabulary.pronunciation END,
                definitions_json = CASE WHEN excluded.definitions_json != '[]' THEN excluded.definitions_json ELSE vocabulary.definitions_json END,
                word_date = CASE WHEN excluded.word_date != '' THEN excluded.word_date ELSE vocabulary.word_date END,
                respelling = CASE WHEN vocabulary.respelling = '' THEN excluded.respelling ELSE vocabulary.respelling END,
                pos = CASE WHEN vocabulary.source = 'merriam-webster-11' THEN excluded.pos ELSE vocabulary.pos END,
                definition = CASE WHEN vocabulary.source = 'merriam-webster-11' THEN excluded.definition ELSE vocabulary.definition END,
                etymology = CASE WHEN vocabulary.source = 'merriam-webster-11' THEN excluded.etymology ELSE vocabulary.etymology END,
                updated_at = CURRENT_TIMESTAMP
            """,
            rows,
        )
        conn.commit()
        counts = conn.execute(
            "SELECT source, COUNT(*) FROM vocabulary GROUP BY source ORDER BY COUNT(*) DESC"
        ).fetchall()
        total = conn.execute("SELECT COUNT(*) FROM vocabulary").fetchone()[0]
    finally:
        conn.close()

    print(f"Merged {len(rows)} Merriam-Webster entries into vocabulary (total={total}):")
    for src, cnt in counts:
        print(f"  - {src}: {cnt}")


if __name__ == "__main__":
    main()
