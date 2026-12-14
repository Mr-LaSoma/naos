#!/usr/bin/env python3
"""Generate a language-distribution bar chart as an SVG.

Usage:
    python3 scripts/language_bar.py [root] [output] [--config FILE] [--list]

Exclusions and exceptions are read from ``language_bar.conf`` (by default the
one next to this script), using a .gitignore-like syntax. The last matching
rule wins and ``!rule`` re-includes, even inside an excluded directory.
"""

import argparse
import os
import re
import sys

# File extension -> (display name, hex color)
LANGUAGES = {
    ".c": ("C", "#555555"),
    ".h": ("C", "#555555"),
    ".cpp": ("C++", "#f34b7d"),
    ".hpp": ("C++", "#f34b7d"),
    ".cc": ("C++", "#f34b7d"),
    ".cxx": ("C++", "#f34b7d"),
    ".py": ("Python", "#3572A5"),
    ".js": ("JavaScript", "#f1e05a"),
    ".ts": ("TypeScript", "#3178c6"),
    ".sh": ("Shell", "#89e051"),
    ".go": ("Go", "#00ADD8"),
    ".rs": ("Rust", "#dea584"),
    ".ns": ("Naos", "#7B61FF"),
    ".ast": ("Naos", "#7B61FF"),
    ".ll": ("LLVM IR", "#2aa198"),
}

# Never walked, whatever the config says.
VCS_DIRS = {".git", ".hg", ".svn"}

DEFAULT_CONFIG = os.path.join(
    os.path.dirname(os.path.abspath(__file__)), "language_bar.conf"
)

# Layout constants for the legend (pixels).
BAR_HEIGHT = 10
BAR_Y = 0
LEGEND_CY = 28
CIRCLE_R = 5
CIRCLE_TEXT_GAP = 12
ITEM_GAP = 24
CHAR_WIDTH = 7.0
MIN_WIDTH = 600


def _glob_to_regex(pattern):
    """Translate a glob: ``*`` and ``?`` stop at ``/``, ``**`` crosses it."""
    out, i = [], 0
    while i < len(pattern):
        if pattern.startswith("**/", i):
            out.append("(?:.*/)?")
            i += 3
        elif pattern.startswith("**", i):
            out.append(".*")
            i += 2
        elif pattern[i] == "*":
            out.append("[^/]*")
            i += 1
        elif pattern[i] == "?":
            out.append("[^/]")
            i += 1
        else:
            out.append(re.escape(pattern[i]))
            i += 1
    return "".join(out)


class Rule:
    def __init__(self, line):
        self.include = line.startswith("!")
        if self.include:
            line = line[1:]
        self.dir_only = line.endswith("/")
        line = line.rstrip("/")
        # A slash at the start or in the middle ties the rule to the root.
        self.anchored = "/" in line
        line = line.lstrip("/")
        prefix = "" if self.anchored else "(?:.*/)?"
        self.regex = re.compile(prefix + _glob_to_regex(line))
        self.literal = re.split(r"[*?]", line)[0]

    def matches(self, path, is_dir):
        """True if the rule matches the path or one of its parent dirs."""
        parts = path.split("/")
        for i in range(1, len(parts) + 1):
            candidate_is_dir = is_dir or i < len(parts)
            if self.dir_only and not candidate_is_dir:
                continue
            if self.regex.fullmatch("/".join(parts[:i])):
                return True
        return False

    def may_match_inside(self, directory):
        """True if the rule could match something below ``directory``."""
        if not self.anchored:
            return True
        directory += "/"
        return directory.startswith(self.literal) or self.literal.startswith(directory)


def load_rules(path):
    try:
        with open(path, encoding="utf-8") as fh:
            lines = [line.strip() for line in fh]
    except FileNotFoundError:
        print(
            f"language_bar: no config at {path}, counting everything", file=sys.stderr
        )
        return []
    return [Rule(line) for line in lines if line and not line.startswith("#")]


def is_excluded(path, rules, is_dir=False):
    excluded = False
    for rule in rules:
        if rule.matches(path, is_dir):
            excluded = not rule.include
    return excluded


def collect(root, rules):
    """Return ``[(relative_path, language, size)]`` for every counted file."""
    found = []
    for dirpath, dirnames, filenames in os.walk(root):
        rel_dir = os.path.relpath(dirpath, root).replace(os.sep, "/")
        base = "" if rel_dir == "." else rel_dir + "/"

        # Skip an excluded dir only if no "!" rule could bring something back.
        dirnames[:] = [
            d
            for d in dirnames
            if d not in VCS_DIRS
            and (
                not is_excluded(base + d, rules, is_dir=True)
                or any(r.include and r.may_match_inside(base + d) for r in rules)
            )
        ]

        for name in filenames:
            entry = LANGUAGES.get(os.path.splitext(name)[1].lower())
            rel = base + name
            if entry is None or is_excluded(rel, rules):
                continue
            try:
                size = os.path.getsize(os.path.join(dirpath, name))
            except OSError:
                continue
            if size > 0:
                found.append((rel, entry[0], size))
    return found


def _entry_width(name, pct):
    """Approximate pixel width of a single legend entry."""
    label = f"{name} {pct:.1f}%"
    return CIRCLE_R * 2 + CIRCLE_TEXT_GAP + len(label) * CHAR_WIDTH + ITEM_GAP


def build_svg(counts):
    """Render the bar + legend; return the SVG document, or None if empty."""
    total = sum(counts.values())
    if total == 0:
        return None

    ranked = sorted(counts.items(), key=lambda kv: kv[1], reverse=True)
    colors = {name: color for name, color in LANGUAGES.values()}

    legend_total = sum(_entry_width(n, s / total * 100) for n, s in ranked)
    width = max(MIN_WIDTH, int(legend_total) + 20)

    bars = []
    x = 0.0
    for name, size in ranked:
        w = size / total * width
        bars.append(
            f'    <rect x="{x:.2f}" y="{BAR_Y}" width="{w:.2f}" '
            f'height="{BAR_HEIGHT}" fill="{colors[name]}" />'
        )
        x += w

    legend = []
    cx = 6.0
    for name, size in ranked:
        pct = size / total * 100
        legend.append(
            f'  <circle cx="{cx:.0f}" cy="{LEGEND_CY}" r="{CIRCLE_R}" '
            f'fill="{colors[name]}" />'
        )
        legend.append(
            f'  <text x="{cx + CIRCLE_TEXT_GAP:.0f}" y="{LEGEND_CY + 4}" '
            f'class="text">{name} '
            f'<tspan class="perc">{pct:.1f}%</tspan></text>'
        )
        cx += _entry_width(name, pct)

    return f"""<svg width="{width}" height="45" viewBox="0 0 {width} 45" xmlns="http://www.w3.org/2000/svg">
  <style>
    .text {{ font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Helvetica, Arial, sans-serif; font-size: 13px; fill: #333; font-weight: 600; }}
    .perc {{ font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Helvetica, Arial, sans-serif; font-size: 13px; fill: #666; font-weight: 400; }}
    @media (prefers-color-scheme: dark) {{
      .text {{ fill: #e6edf3; }}
      .perc {{ fill: #8b949e; }}
    }}
  </style>
  <clipPath id="bar-clip">
    <rect x="0" y="0" width="{width}" height="{BAR_HEIGHT}" rx="5" />
  </clipPath>
  <g clip-path="url(#bar-clip)">
{chr(10).join(bars)}
  </g>
{chr(10).join(legend)}
</svg>
"""


def main():
    parser = argparse.ArgumentParser(description="Language bar SVG generator")
    parser.add_argument("root", nargs="?", default=".")
    parser.add_argument(
        "output", nargs="?", default=os.path.join("./assets", "languages.svg")
    )
    parser.add_argument("--config", default=DEFAULT_CONFIG)
    parser.add_argument(
        "--list", action="store_true", help="print the counted files and write nothing"
    )
    args = parser.parse_args()

    files = collect(args.root, load_rules(args.config))
    if args.list:
        for path, lang, size in sorted(files):
            print(f"{size:>10}  {lang:<12} {path}")
        return 0

    counts = {}
    for _, lang, size in files:
        counts[lang] = counts.get(lang, 0) + size

    svg = build_svg(counts)
    if svg is None:
        print("language_bar: no recognised source files found", file=sys.stderr)
        return 1

    out_dir = os.path.dirname(args.output)
    if out_dir:
        os.makedirs(out_dir, exist_ok=True)
    with open(args.output, "w", encoding="utf-8") as fh:
        fh.write(svg)
    print(f"language_bar: wrote {args.output}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
