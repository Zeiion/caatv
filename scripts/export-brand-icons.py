"""Export platform icon formats from the approved raster master; no drawing or AI call.

Requires Pillow 10+. Run from any directory: python scripts/export-brand-icons.py
The source, prompt and generation provenance live in docs/brand/.
"""

import hashlib
import json
from pathlib import Path

from PIL import Image, __version__ as pillow_version


ROOT = Path(__file__).resolve().parents[1]
SOURCE = ROOT / "docs/brand/icon-master.png"
OUTPUTS = {
    "ui/static/assets/icon.png": 256,
    "ui/static/assets/icon-48.png": 48,
    "ui/static/assets/icon-120.png": 120,
    "ui/static/assets/icon-192.png": 192,
    "ui/static/assets/icon-512.png": 512,
    "ui/static/assets/apple-touch-icon.png": 180,
    "docs/images/icon.png": 256,
    "desktop/tauri-shell/ui/icon.png": 256,
    "desktop/tauri-shell/src-tauri/icons/icon.png": 512,
    "mobile/ios/Resources/Assets.xcassets/AppIcon.appiconset/icon-1024.png": 1024,
}
for density, size in {"mdpi": 48, "hdpi": 72, "xhdpi": 96, "xxhdpi": 144, "xxxhdpi": 192}.items():
    OUTPUTS[f"mobile/android/app/src/main/res/mipmap-{density}/ic_launcher.png"] = size


def main():
    with Image.open(SOURCE) as source:
        if source.width != source.height or source.width < 1024:
            raise ValueError("The approved master must be square and at least 1024px.")
        master = source.convert("RGB")
    outputs = []
    for relative_path, size in OUTPUTS.items():
        destination = ROOT / relative_path
        destination.parent.mkdir(parents=True, exist_ok=True)
        resized = master.resize((size, size), Image.Resampling.LANCZOS)
        if relative_path == "desktop/tauri-shell/src-tauri/icons/icon.png":
            resized = resized.convert("RGBA")  # Tauri's embedded-icon loader requires RGBA.
        resized.save(destination, optimize=True)
        outputs.append(relative_path)
    # Native packaging needs actual multi-resolution containers, not renamed PNGs.
    native = ROOT / "desktop/tauri-shell/src-tauri/icons"
    master.resize((256, 256), Image.Resampling.LANCZOS).save(
        native / "icon.ico", sizes=[(n, n) for n in (16, 24, 32, 48, 64, 128, 256)]
    )
    master.resize((1024, 1024), Image.Resampling.LANCZOS).save(native / "icon.icns")
    outputs.extend([str((native / name).relative_to(ROOT)).replace("\\", "/") for name in ("icon.ico", "icon.icns")])
    provenance = {
        "source": "docs/brand/icon-master.png",
        "sourceSha256": hashlib.sha256(SOURCE.read_bytes()).hexdigest(),
        "script": "scripts/export-brand-icons.py",
        "pillowVersion": pillow_version,
        "transform": "RGB conversion, Lanczos resizing and platform container encoding only",
        "outputs": [{"path": p, "bytes": (ROOT / p).stat().st_size,
                     "sha256": hashlib.sha256((ROOT / p).read_bytes()).hexdigest()} for p in outputs],
    }
    (ROOT / "docs/brand/exports.json").write_text(json.dumps(provenance, indent=2) + "\n", encoding="utf-8")
    print(f"Exported {len(outputs)} icons from {provenance['source']}")


if __name__ == "__main__":
    main()
