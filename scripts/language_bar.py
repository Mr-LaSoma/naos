#!/usr/bin/env python3
"""Generate a language-distribution bar chart as an SVG.

Walks the repository tree, sums file sizes per language (matched by file
extension), and writes a horizontal stacked bar with a legend to
``assets/languages.svg``.

Usage:
    python3 scripts/language_bar.py [root] [output]

Arguments:
    root    directory to scan (default: current directory)
    output  path of the SVG to write (default: assets/languages.svg)
"""

import os
import sys

# ---------------------------------------------------------------------------
# Language registry: file extension -> (display name, hex color)
# ---------------------------------------------------------------------------
LANGUAGES = {
    # C / C++
    ".c":    ("C",          "#555555"),
    ".h":    ("C",          "#555555"),
    ".cpp":  ("C++",        "#f34b7d"),
    ".hpp":  ("C++",        "#f34b7d"),
    ".cc":   ("C++",        "#f34b7d"),
    ".cxx":  ("C++",        "#f34b7d"),
    # Scripting / web
    ".py":   ("Python",     "#3572A5"),
    ".js":   ("JavaScript", "#f1e05a"),
    ".ts":   ("TypeScript", "#3178c6"),
    ".sh":   ("Shell",      "#89e051"),
    # Systems
    ".go":   ("Go",         "#00ADD8"),
    ".rs":   ("Rust",       "#dea584"),
    # Naos + LLVM
    ".ns":   ("Naos",       "#7B61FF"),
    ".ast":   ("Naos",       "#7B61FF"),
    ".ll":   ("LLVM IR",    "#2aa198"),
    # Data / docs
    #".md":   ("Markdown",   "#083fa1"),
    #".json": ("JSON",       "#292929"),
    #".toml": ("TOML",       "#9c4221"),
    #".yaml": ("YAML",       "#cb171e"),
    #".yml":  ("YAML",       "#cb171e"),
}

# Directories that are never walked (VCS, dependencies, caches, generated
# output). ``builds/`` and ``scripts/`` are intentionally NOT ignored so that
# generated .ll files and this Python tool are counted.
IGNORE_DIRS = {
    ".git", ".hg", ".svn",
    "node_modules",
    "__pycache__", ".venv", "venv",
    "assets",
}

# Layout constants for the legend (pixels).
BAR_HEIGHT = 10
BAR_Y = 0
LEGEND_CY = 28
CIRCLE_R = 5
CIRCLE_TEXT_GAP = 12   # circle center -> text start
ITEM_GAP = 24          # gap between two legend entries
CHAR_WIDTH = 7.0       # approx. glyph width at the legend font size
MIN_WIDTH = 600


def collect(root="."):
    """Return ``{language: total_bytes}`` for every recognised file under root."""
    counts = {}
    for dirpath, dirnames, filenames in os.walk(root):
        dirnames[:] = [d for d in dirnames if d not in IGNORE_DIRS]
        for name in filenames:
            ext = os.path.splitext(name)[1].lower()
            entry = LANGUAGES.get(ext)
            if entry is None:
                continue
            lang = entry[0]
            try:
                size = os.path.getsize(os.path.join(dirpath, name))
            except OSError:
                continue
            if size > 0:
                counts[lang] = counts.get(lang, 0) + size
    return counts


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

    # Size the canvas so the legend always fits.
    legend_total = sum(_entry_width(n, s / total * 100) for n, s in ranked)
    width = max(MIN_WIDTH, int(legend_total) + 20)

    # Stacked bar segments.
    bars = []
    x = 0.0
    for name, size in ranked:
        w = size / total * width
        bars.append(
            f'    <rect x="{x:.2f}" y="{BAR_Y}" width="{w:.2f}" '
            f'height="{BAR_HEIGHT}" fill="{colors[name]}" />'
        )
        x += w

    # Legend entries.
    legend = []
    cx = 6.0
    for name, size in ranked:
        pct = size / total * 100
        color = colors[name]
        legend.append(
            f'  <circle cx="{cx:.0f}" cy="{LEGEND_CY}" r="{CIRCLE_R}" '
            f'fill="{color}" />'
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


def main(argv):
    root = argv[1] if len(argv) > 1 else "."
    out = argv[2] if len(argv) > 2 else os.path.join("assets", "languages.svg")

    svg = build_svg(collect(root))
    if svg is None:
        print("language_bar: no recognised source files found", file=sys.stderr)
        return 1

    out_dir = os.path.dirname(out)
    if out_dir:
        os.makedirs(out_dir, exist_ok=True)
    with open(out, "w", encoding="utf-8") as fh:
        fh.write(svg)
    print(f"language_bar: wrote {out}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main(sys.argv))
