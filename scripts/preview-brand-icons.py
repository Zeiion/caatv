"""Compare preserved and current masters using resizing/compositing only.

Run: python scripts/preview-brand-icons.py
Inputs/outputs and pixel sizes are saved alongside both labelled/plain previews.
"""

import hashlib
import json
from pathlib import Path
import time

from PIL import Image, ImageDraw, ImageFont

ROOT = Path(__file__).resolve().parents[1]
OUT = ROOT / "exp/green-icon-2026-11-12"
SOURCES = [OUT / "icon-before.png", ROOT / "docs/brand/icon-master.png"]
SIZES = [256, 128, 64, 48, 32, 24, 16]


def main():
    start = time.perf_counter()
    board = Image.new("RGB", (1120, 760), "#101e19")
    labels = []
    for row, path in enumerate(SOURCES):
        with Image.open(path) as source:
            x = 48
            y = 80 + row * 360
            for size in SIZES:
                board.paste(source.convert("RGB").resize((size, size), Image.Resampling.LANCZOS),
                            (x, y + (256 - size) // 2))
                labels.append((x, y + 272, f"{size}px"))
                x += size + 52
    plain = OUT / "comparison-plain.png"
    board.save(plain, optimize=True)
    draw = ImageDraw.Draw(board)
    font_path = Path("C:/Windows/Fonts/segoeui.ttf")
    font = ImageFont.truetype(str(font_path), 19) if font_path.exists() else ImageFont.load_default()
    draw.text((48, 30), "BEFORE / 2026-11-10", font=font, fill="#fff0d3")
    draw.text((48, 390), "AFTER / 2026-11-12", font=font, fill="#fff0d3")
    for x, y, label in labels:
        draw.text((x, y), label, font=font, fill="#d9cbb2")
    labelled = OUT / "comparison.png"
    board.save(labelled, optimize=True)

    exports = json.loads((ROOT / "docs/brand/exports.json").read_text(encoding="utf-8"))
    verified = []
    for entry in exports["outputs"]:
        path = ROOT / entry["path"]
        assert hashlib.sha256(path.read_bytes()).hexdigest() == entry["sha256"], path
        with Image.open(path) as asset:
            asset.load()
            verified.append({"path": entry["path"], "size": list(asset.size),
                             "mode": asset.mode, "format": asset.format})
            if path.suffix == ".ico":
                assert asset.ico.sizes() == {(n, n) for n in [16, 24, 32, 48, 64, 128, 256]}
            if entry["path"].endswith("src-tauri/icons/icon.png"):
                assert asset.mode == "RGBA"
            if "/AppIcon.appiconset/" in entry["path"]:
                assert asset.mode == "RGB" and asset.size == (1024, 1024)
    assert hashlib.sha256(SOURCES[1].read_bytes()).hexdigest() == exports["sourceSha256"]
    metadata = {"script": "scripts/preview-brand-icons.py",
                "inputs": [str(p.relative_to(ROOT)).replace("\\", "/") for p in SOURCES],
                "outputs": [str(p.relative_to(ROOT)).replace("\\", "/") for p in [plain, labelled]],
                "previewSizes": SIZES, "transform": "Lanczos resize and paste only; no redrawing",
                "verifiedExports": verified, "elapsedSeconds": round(time.perf_counter() - start, 3)}
    (OUT / "verification.json").write_text(json.dumps(metadata, indent=2) + "\n", encoding="utf-8")
    print(f"Verified {len(verified)} exports; saved labelled/plain previews ({metadata['elapsedSeconds']}s).")


if __name__ == "__main__":
    main()
