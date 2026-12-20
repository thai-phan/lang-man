#!/usr/bin/env python3
"""Import filtered base English words from data-source/words.txt into langman.db (vocabulary)."""

import json
import re
import sqlite3
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
WORDS_PATH = ROOT / "data-source" / "words.txt"
DB_PATH = ROOT / "backend" / "data" / "langman.db"
RULES_PATH = Path(__file__).resolve().with_name("word_input_rules.json")

_RULES = json.loads(RULES_PATH.read_text()) if RULES_PATH.exists() else {}
WORD_RE = re.compile(_RULES.get("word_regex", r"^[a-z][a-z'-]*$"))


def has_base_form(w: str, known: set[str]) -> bool:
    if len(w) <= 3:
        return False
    if w.endswith("ies") and len(w) > 4 and (w[:-3] + "y") in known:
        return True
    if w.endswith("es") and len(w) > 4 and w[:-2] in known:
        return True
    if w.endswith("s") and not w.endswith(("ss", "us", "is")) and w[:-1] in known:
        return True
    if w.endswith("ied") and len(w) > 4 and (w[:-3] + "y") in known:
        return True
    if w.endswith("ed") and len(w) > 4:
        if w[:-2] in known or w[:-1] in known:
            return True
        if len(w) > 5 and w[-3] == w[-4] and w[:-3] in known:
            return True
    return False


def main() -> None:
    if not WORDS_PATH.exists():
        raise FileNotFoundError(f"words.txt not found at {WORDS_PATH}")
    if not DB_PATH.exists():
        raise FileNotFoundError(f"SQLite DB not found at {DB_PATH}")

    conn = sqlite3.connect(str(DB_PATH))
    try:
        existing = {r[0] for r in conn.execute("SELECT word FROM vocabulary").fetchall()}

        candidates: set[str] = set()
        for line in WORDS_PATH.read_text(errors="replace").splitlines():
            w = line.strip()
            if not w or len(w) < 2 or not w[0].islower() or w != w.lower():
                continue
            if w.endswith(("'s", "'")) or not WORD_RE.match(w):
                continue
            candidates.add(w)

        known = existing | candidates
        rows = [
            (w, "words.txt")
            for w in sorted(candidates)
            if w not in existing and not has_base_form(w, known)
        ]

        conn.executemany(
            """
            INSERT INTO vocabulary (word, source, updated_at)
            VALUES (?, ?, CURRENT_TIMESTAMP)
            ON CONFLICT(word) DO NOTHING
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

    print(f"Imported {len(rows)} new base words from words.txt (total vocabulary={total}):")
    for src, cnt in counts:
        print(f"  - {src}: {cnt}")


if __name__ == "__main__":
    main()
