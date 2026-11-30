"""Generate the bundled Rust crate notices for a desktop build target."""

import argparse
from collections import defaultdict
import json
from pathlib import Path
import re
import subprocess

ROOT = Path(__file__).resolve().parents[1]
MANIFEST = ROOT / "desktop/tauri-shell/src-tauri/Cargo.toml"
FALLBACKS = ROOT / "licenses/rust/upstream"
UPSTREAM_REPOSITORIES = {
    ("alloc-stdlib", "0.2.2"): "rust-alloc-no-stdlib",
    ("unic-char-property", "0.9.0"): "rust-unic",
    ("unic-char-range", "0.9.0"): "rust-unic",
    ("unic-common", "0.9.0"): "rust-unic",
    ("unic-ucd-ident", "0.9.0"): "rust-unic",
    ("unic-ucd-version", "0.9.0"): "rust-unic",
    ("webview2-com", "0.38.2"): "webview2-rs",
    ("webview2-com-sys", "0.38.2"): "webview2-rs",
}
NOTICE_NAME = re.compile(
    r"^(licen[cs]es?|copying|unlicense|notices?|copyrights?|third[-_ ]party)(?:$|[-_.])",
    re.IGNORECASE,
)


def cargo(*args):
    return subprocess.check_output(
        ["cargo", *args, "--locked", "--manifest-path", str(MANIFEST)],
        cwd=ROOT, encoding="utf-8",
    )


def license_files(package):
    directory = Path(package["manifest_path"]).parent
    files = {
        path for path in directory.rglob("*")
        if path.is_file() and NOTICE_NAME.match(path.name)
    }
    if package["license_file"]:
        files.add(directory / package["license_file"])
    fallback = UPSTREAM_REPOSITORIES.get((package["name"], package["version"]))
    if not files and fallback:
        files.update(path for path in (FALLBACKS / fallback).iterdir() if path.is_file())
    if not files:
        raise ValueError(f'No upstream license files found for {package["name"]} {package["version"]}')
    return sorted(files)


def generate(target):
    tree = cargo("tree", "--target", target, "--edges", "normal,no-proc-macro",
                 "--prefix", "none", "--format", "{p}")
    linked = set(re.findall(r"^([\w-]+) v([\w.+-]+)", tree, re.MULTILINE))
    metadata = json.loads(cargo("metadata", "--format-version", "1", "--filter-platform", target))
    packages = sorted(
        (p for p in metadata["packages"] if p["source"] and (p["name"], p["version"]) in linked),
        key=lambda p: (p["name"], p["version"]),
    )

    entries = []
    texts = defaultdict(list)
    for package in packages:
        name, version = package["name"], package["version"]
        label = f"{name} {version}"
        files = license_files(package)
        entries.append(
            f"{label} | {package['license'] or 'see license file'}\n"
            f"  Source: https://crates.io/api/v1/crates/{name}/{version}/download"
        )
        for path in files:
            texts[path.read_text(encoding="utf-8-sig").strip()].append(f"{label} / {path.name}")

    separator = "-" * 72
    output = [
        f"CAATV Desktop Rust third-party notices ({target})",
        "CAATV is maintained by Zeiion. The notices below are from the respective upstream crates.",
        "Normal Cargo dependencies, excluding procedural macros and their build-only dependencies.",
        f"{len(packages)} crates. Exact upstream source archives are listed below.",
        separator,
        "\n".join(entries),
    ]
    for body, references in texts.items():
        output.extend((separator, "\n".join(references), body))
    return "\n\n".join(output) + "\n"


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("target", help="Rust target triple")
    parser.add_argument("output", type=Path, help="Path to the resulting notices text")
    args = parser.parse_args()
    args.output.write_text(generate(args.target), encoding="utf-8", newline="\n")
