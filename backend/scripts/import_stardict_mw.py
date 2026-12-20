#!/usr/bin/env python3
"""Import word pronunciations from StarDict Merriam-Webster 11th Ed into langman.db."""

import gzip
import os
import re
import sqlite3
import struct
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
DICT_BASE = (
    ROOT
    / "data-source"
    / "stardict-Merriam-Webster_s_Collegiate_11th_Ed-2.4.2"
    / "Merriam-Webster_s_Collegiate_11th_Ed"
)
DB_PATH = ROOT / "backend" / "data" / "langman.db"

WORD_RE = re.compile(r"^[a-z][a-z'-]*$")
PRON_BLOCK_RE = re.compile(r"<co>\\([^\\]+)\\</co>")
TAG_RE = re.compile(r"<[^>]+>")
NON_US_RE = re.compile(r"\b(?:Britain|British|Canad|Scottish|Australian|Irish)\b", re.I)
POS_RE = re.compile(r"<i><c><co>([^<]+)</co></c></i>")

EXCLUDED_POS = {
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
}

MW_TOKENS = [
    ("ȯi", "oy"),
    ("au̇", "ow"),
    ("ər", "er"),
    ("ˈ", ""),
    ("ˌ", ""),
    ("ā", "ay"),
    ("ē", "ee"),
    ("ī", "y"),
    ("ō", "oh"),
    ("ü", "oo"),
    ("u̇", "uu"),
    ("ȯ", "aw"),
    ("ä", "ah"),
    ("ə", "uh"),
    ("a", "a"),
    ("e", "eh"),
    ("i", "ih"),
    ("o", "ah"),
    ("u", "uh"),
    ("ŋ", "ng"),
    ("t͟h", "th"),
    ("th", "th"),
    ("sh", "sh"),
    ("ch", "ch"),
    ("zh", "zh"),
    ("j", "j"),
    ("y", "y"),
]


def mw_to_respelling(pron: str) -> str:
    """Convert Merriam-Webster pronunciation (e.g. 'ˈmid-ˌnīt') to phonetic respelling ('MID-nyte')."""
    s = pron.strip()
    s = re.sub(r"[()]", "", s)
    parts = [p for p in s.split("-") if p]
    out_parts = []
    for part in parts:
        stressed = "ˈ" in part
        i = 0
        buf = []
        while i < len(part):
            matched = False
            for src, dst in MW_TOKENS:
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
        if not syl:
            continue
        out_parts.append(syl.upper() if stressed else syl.lower())
    return "-".join(out_parts)


def parse_pronunciations(entry: str) -> tuple[list[str], list[str]]:
    m = PRON_BLOCK_RE.search(entry)
    if not m:
        return [], []
    raw = TAG_RE.sub("", m.group(1)).strip()
    if not raw:
        return [], []

    ipas: list[str] = []
    resps: list[str] = []
    seen_ipa = set()
    seen_resp = set()

    for chunk in raw.split(","):
        c = chunk.strip()
        if not c or NON_US_RE.search(c):
            continue
        # Skip partial suffix variants like "-ē" or "he-"
        if c.startswith("-") or c.endswith("-"):
            continue
        ipa = f"/{c}/"
        resp = mw_to_respelling(c)
        if ipa not in seen_ipa:
            seen_ipa.add(ipa)
            ipas.append(ipa)
        if resp and resp not in seen_resp:
            seen_resp.add(resp)
            resps.append(resp)
        if len(ipas) >= 3:
            break

    return ipas, resps


def main() -> None:
    idx_path = Path(str(DICT_BASE) + ".idx")
    dz_path = Path(str(DICT_BASE) + ".dict.dz")
    if not idx_path.exists() or not dz_path.exists():
        raise FileNotFoundError(f"StarDict files not found at {DICT_BASE}.*")
    if not DB_PATH.exists():
        raise FileNotFoundError(f"SQLite DB not found at {DB_PATH}")

    idx_data = idx_path.read_bytes()
    with gzip.open(dz_path, "rb") as f:
        dict_data = f.read()

    rows: list[tuple[str, str, str, str]] = []
    seen_words = set()
    pos = 0
    n = len(idx_data)

    while pos < n:
        nul = idx_data.index(b"\x00", pos)
        word = idx_data[pos:nul].decode("utf-8", errors="replace").strip().lower()
        offset, size = struct.unpack(">II", idx_data[nul + 1 : nul + 9])
        pos = nul + 9

        if not WORD_RE.match(word) or word in seen_words:
            continue

        entry = dict_data[offset : offset + size].decode("utf-8", errors="replace")
        pos_m = POS_RE.search(entry)
        if pos_m and TAG_RE.sub("", pos_m.group(1)).strip().lower() in EXCLUDED_POS:
            continue
        ipas, resps = parse_pronunciations(entry)
        if not ipas or not resps:
            continue

        seen_words.add(word)
        rows.append((word, "|".join(ipas), "|".join(resps), "merriam-webster-11"))

    conn = sqlite3.connect(str(DB_PATH))
    try:
        cur = conn.cursor()
        cur.executemany(
            """
            INSERT INTO word_phonetics (word, phonetic, respelling, source, updated_at)
            VALUES (?, ?, ?, ?, CURRENT_TIMESTAMP)
            ON CONFLICT(word) DO UPDATE SET
              phonetic = excluded.phonetic,
              respelling = excluded.respelling,
              source = excluded.source,
              updated_at = CURRENT_TIMESTAMP
            WHERE word_phonetics.source IN ('fallback', 'dictionaryapi.dev', 'builtin')
            """,
            rows,
        )
        conn.commit()
        total_mw = cur.execute(
            "SELECT COUNT(*) FROM word_phonetics WHERE source = 'merriam-webster-11'"
        ).fetchone()[0]
        total_all = cur.execute("SELECT COUNT(*) FROM word_phonetics").fetchone()[0]
    finally:
        conn.close()

    print(f"Parsed {len(rows)} words with pronunciations from Merriam-Webster 11th Ed.")
    print(f"word_phonetics: {total_mw} merriam-webster-11 rows ({total_all} total rows).")


if __name__ == "__main__":
    main()
