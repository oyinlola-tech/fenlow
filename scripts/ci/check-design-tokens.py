from pathlib import Path
import re

root = Path(__file__).resolve().parents[2]
css = (root / "packages/design-system/tokens.css").read_text()
light, dark = css.split('[data-theme="dark"]', 1)
dart = (root / "apps/mobile/lib/shared/fenlow_colors.dart").read_text()
tokens = {
    "lightSurface": ("light", "surface-primary"),
    "lightSecondary": ("light", "surface-secondary"),
    "lightTertiary": ("light", "surface-tertiary"),
    "lightContent": ("light", "content-primary"),
    "lightMuted": ("light", "content-secondary"),
    "lightStroke": ("light", "stroke-hover"),
    "lightBorder": ("light", "stroke-primary"),
    "lightAccentSoft": ("light", "accent-400"),
    "lightAccent": ("light", "accent-500"),
    "lightForeground": ("light", "primary-foreground"),
    "lightDanger": ("light", "danger"),
    "darkSurface": ("dark", "surface-primary"),
    "darkSecondary": ("dark", "surface-secondary"),
    "darkTertiary": ("dark", "surface-tertiary"),
    "darkContent": ("dark", "content-primary"),
    "darkMuted": ("dark", "content-secondary"),
    "darkStroke": ("dark", "stroke-hover"),
    "darkBorder": ("dark", "stroke-primary"),
    "darkAccentSoft": ("dark", "accent-400"),
    "darkAccent": ("dark", "accent-500"),
    "darkForeground": ("dark", "primary-foreground"),
    "darkDanger": ("dark", "danger"),
}


def argb(value):
    value = value.lower()
    return (value[6:] if len(value) == 8 else "ff") + value[:6]


for name, (theme, token) in tokens.items():
    block = light if theme == "light" else dark
    css_match = re.search(r"--" + token + r":\s*#([0-9a-fA-F]{6}(?:[0-9a-fA-F]{2})?);", block)
    dart_match = re.search(r"\b" + name + r"\s*=\s*Color\(0x([0-9a-fA-F]{8})\)", dart)
    if not css_match or not dart_match or argb(css_match.group(1)) != dart_match.group(1).lower():
        raise SystemExit(f"Design token mismatch: {name} / {token}")

for font in ("InterTight.ttf", "Newsreader.ttf", "GeistMono.ttf"):
    shared = root / "packages/design-system/fonts" / font
    mobile = root / "apps/mobile/assets/fonts" / font
    if shared.read_bytes() != mobile.read_bytes():
        raise SystemExit(f"Font mismatch: {font}")

for image in ("studio-portrait-nav.webp", "coastal-film-nav.webp"):
    web = root / "apps/web/public/media" / image
    admin = root / "apps/admin/src/assets" / image
    if web.read_bytes() != admin.read_bytes():
        raise SystemExit(f"Authentication artwork mismatch: {image}")
