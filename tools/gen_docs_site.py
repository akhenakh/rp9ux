#!/usr/bin/env python3
"""Turn the generated docs/ tree into Hugo content.

docs/ stays the source of truth for GitHub and the repository archive. Hugo
needs front matter and page-relative links, so this script copies each page
into site/content/docs/ and the screenshots into site/static/docs/img/. Both
trees are generated and ignored by git.
"""
from __future__ import annotations

import re
import shutil
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
DOCS = ROOT / "docs"
SITE = ROOT / "site"
CONTENT = SITE / "content" / "docs"
STATIC_IMAGES = SITE / "static" / "docs" / "img"

# Sidebar order and titles.
PAGES = [
    ("index.md", "Documentation", 1),
    ("widgets.md", "Widgets", 10),
    ("swipe.md", "Swipe keyboard", 20),
    ("keyboard.md", "Keyboard and text", 30),
    ("dialogs.md", "Dialogs", 40),
    ("icons.md", "Icons and glyphs", 50),
    ("themes.md", "Themes", 60),
    ("wifi.md", "Wi-Fi example", 70),
    ("custom.md", "Custom widget", 80),
    ("weather.md", "Weather dashboard", 90),
    ("api.md", "API reference", 100),
]

LINK = re.compile(r"(\!?\[[^\]]*\]\()([^)]+)(\))")


def rewrite_links(text: str, index: bool) -> str:
    """Make docs/ links work from /docs/<page>/ in Hugo."""
    prefix = "" if index else "../"

    def repl(m: re.Match[str]) -> str:
        target = m.group(2)
        if target.startswith(("http://", "https://", "mailto:", "#", "/")):
            return m.group(0)
        if target.startswith("img/"):
            return m.group(1) + prefix + target + m.group(3)
        path, _, anchor = target.partition("#")
        if path.endswith(".md"):
            stem = path[:-3]
            if stem in ("index", "README"):
                stem = ""
            link = prefix + stem
            if stem:
                link += "/"
            if anchor:
                link += "#" + anchor
            return m.group(1) + link + m.group(3)
        return m.group(0)

    return LINK.sub(repl, text)


def main() -> None:
    if not DOCS.is_dir():
        raise SystemExit(f"{DOCS} does not exist")
    if CONTENT.exists():
        shutil.rmtree(CONTENT)
    CONTENT.mkdir(parents=True)
    if STATIC_IMAGES.exists():
        shutil.rmtree(STATIC_IMAGES)
    STATIC_IMAGES.mkdir(parents=True)

    for name, title, weight in PAGES:
        src = DOCS / name
        if not src.exists():
            continue
        text = src.read_text()
        # Geekdoc renders the title from front matter.
        text = re.sub(r"\A# .*\n+", "", text)
        index = name == "index.md"
        text = rewrite_links(text, index)
        if index:
            out = CONTENT / "_index.md"
        else:
            out = CONTENT / name.removesuffix(".md") / "index.md"
            out.parent.mkdir(parents=True, exist_ok=True)
        out.write_text(
            f"---\ntitle: {title!r}\nweight: {weight}\ntoc: true\n---\n\n{text.lstrip()}"
        )

    for image in sorted((DOCS / "img").glob("*")):
        if image.is_file():
            shutil.copy2(image, STATIC_IMAGES / image.name)

    print(f"generated {len(PAGES)} docs pages in {CONTENT}")
    print(f"copied screenshots to {STATIC_IMAGES}")


if __name__ == "__main__":
    main()
