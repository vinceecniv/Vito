#!/usr/bin/env python3
"""Read the speculation probe (internal/daemon/speculate.go) and estimate what
cleaning up at every pause would save.

    python scripts/speculation.py [path] [--pause 600]

A pass would start PAUSE ms after the live transcript last changed. When that
text is the final one, its result is ready at pause + clean_ms after the
change, and usable once the final transcript (gap + stt_ms) confirms it; the
stop path today is ready at gap + stt_ms + clean_ms. The saving is the
difference, never more than the cleanup itself.
"""
import json, os, statistics, sys

args = [a for a in sys.argv[1:] if not a.startswith("--")]
pause = 600
if "--pause" in sys.argv:
    pause = int(sys.argv[sys.argv.index("--pause") + 1])
base = os.environ.get("LOCALAPPDATA") or os.path.expanduser("~/.cache")
path = args[0] if args else os.path.join(base, "vito", "speculation.jsonl")
rows = [json.loads(l) for l in open(path, encoding="utf-8") if l.strip()]
if not rows:
    sys.exit("no rows yet")
n = len(rows)
same = [r for r in rows if r["same"]]
print("dictations %d, live text at the stop = final: %d (%.0f%%)" % (n, len(same), 100 * len(same) / n))
gaps = sorted(r["gap_ms"] for r in rows)
print("gap from last change to stop: p25 %d  p50 %d  p75 %d ms" % (gaps[n // 4], gaps[n // 2], gaps[3 * n // 4]))
saved = []
for r in rows:
    if not r["same"] or r["gap_ms"] < pause:
        saved.append(0)
        continue
    today = r["gap_ms"] + r["stt_ms"] + r["clean_ms"]
    # The early result may be used only once the final transcript has
    # confirmed it is the same text.
    ready = max(pause + r["clean_ms"], r["gap_ms"] + r["stt_ms"])
    saved.append(max(0, today - ready))
print("pass after a %d ms pause: hit %d/%d, saved p50 %d ms, mean %d ms, cleanup p50 %d ms" % (
    pause, sum(1 for s in saved if s > 0), n, statistics.median(saved), statistics.mean(saved),
    statistics.median(r["clean_ms"] for r in rows)))
