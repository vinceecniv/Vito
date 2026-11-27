#!/usr/bin/env python3
"""Write the published releases' notes into the AppStream metainfo.

    python scripts/metainfo-releases.py [--limit 30]

Software centres (GNOME Software, KDE Discover), Gear Lever and `flatpak
info` read an app's version history from <releases> in
packaging/io.github.vinceecniv.vito.metainfo.xml, which the AppImage and
the Flatpak both ship. This rewrites that list from the published GitHub
releases: version, date, a link to the release, and the story at the top of
its notes (everything above the first "---", without the install and
checksum blocks), as AppStream's small HTML subset.

The notes are written after a release is built, so run this once a release
is published and commit the result: the next build carries it.
packaging/stamp-metainfo.sh still adds the release being built, without notes.
Needs `gh`, logged in.
"""
import argparse
import html
import json
import os
import re
import subprocess
import sys

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
FILE = os.path.join(ROOT, "packaging", "io.github.vinceecniv.vito.metainfo.xml")
REPO = "vinceecniv/Vito"
VERSION = re.compile(r"^v(\d{4}\.\d{1,2}(?:\.\d+)?)$")


def inline(md: str) -> str:
    """Markdown inline -> AppStream inline (only <em> and <code> exist)."""
    out, pos = [], 0
    for m in re.finditer(r"`([^`]+)`", md):
        out.append(plain(md[pos:m.start()]))
        out.append("<code>%s</code>" % html.escape(m.group(1), quote=False))
        pos = m.end()
    out.append(plain(md[pos:]))
    return "".join(out).strip()


def plain(md: str) -> str:
    md = re.sub(r"!\[[^\]]*\]\([^)]*\)", "", md)            # images
    md = re.sub(r"\[([^\]]+)\]\([^)]*\)", r"\1", md)         # links -> their text
    md = re.sub(r"\*\*(.+?)\*\*|__(.+?)__", lambda m: m.group(1) or m.group(2), md)
    t = html.escape(md, quote=False)
    return re.sub(r"(?<![\w*])\*(?!\s)(.+?)(?<!\s)\*(?![\w*])|(?<!\w)_(?!\s)(.+?)(?<!\s)_(?!\w)",
                  lambda m: "<em>%s</em>" % (m.group(1) or m.group(2)), t)


def description(body: str) -> str:
    story = re.split(r"^\s*---\s*$", body.replace("\r\n", "\n"), maxsplit=1, flags=re.M)[0]
    blocks, para, items = [], [], []

    def flush():
        if para:
            blocks.append("<p>%s</p>" % inline(" ".join(para)))
            para.clear()
        if items:
            blocks.append("<ul>%s</ul>" % "".join("<li>%s</li>" % inline(i) for i in items))
            items.clear()

    for raw in story.split("\n"):
        line = raw.strip()
        if not line or line.startswith("<!--") or line.startswith("_Write the release story"):
            flush()
            continue
        m = re.match(r"^#{1,6}\s+(.*)$", line)
        if m:
            flush()
            text = re.sub(r"^[^\w\"'“(]+", "", m.group(1)).strip()   # drop a leading emoji
            if text and text.lower() not in ("what's new", "what’s new"):
                blocks.append("<p>%s</p>" % inline(text))
            continue
        m = re.match(r"^[-*+]\s+(.*)$", line)
        if m:
            if para:
                flush()
            items.append(m.group(1))
            continue
        if items and raw.startswith(("  ", "\t")):
            items[-1] += " " + line                                  # a wrapped bullet
            continue
        if items:
            flush()
        para.append(line)
    flush()
    return "".join(blocks)


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--limit", type=int, default=30)
    a = ap.parse_args()
    out = subprocess.run(["gh", "api", "repos/%s/releases?per_page=100" % REPO],
                         capture_output=True, text=True, encoding="utf-8", check=True).stdout
    rels = [r for r in json.loads(out) if not r["draft"] and not r["prerelease"] and VERSION.match(r["tag_name"])]
    rels.sort(key=lambda r: r["published_at"], reverse=True)
    lines = []
    for r in rels[:a.limit]:
        v = VERSION.match(r["tag_name"]).group(1)
        lines.append('    <release version="%s" date="%s">' % (v, r["published_at"][:10]))
        lines.append('      <url type="details">https://github.com/%s/releases/tag/v%s</url>' % (REPO, v))
        d = description(r.get("body") or "")
        if d:
            lines.append("      <description>%s</description>" % d)
        lines.append("    </release>")
    s = open(FILE, encoding="utf-8").read()
    s2, n = re.subn(r"(<releases>\n).*?(\n\s*</releases>)", lambda m: m.group(1) + "\n".join(lines) + m.group(2), s, flags=re.S)
    if n != 1:
        sys.exit("no <releases> block in " + FILE)
    with open(FILE, "w", encoding="utf-8", newline="\n") as f:
        f.write(s2)
    print("metainfo: %d releases, newest %s" % (len(rels[:a.limit]), rels[0]["tag_name"] if rels else "-"))


if __name__ == "__main__":
    main()
