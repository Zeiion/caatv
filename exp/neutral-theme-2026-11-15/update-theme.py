"""Apply neutral semantic palette; run from repository root. No icon changes."""
from pathlib import Path

root = Path.cwd()
p = root / 'ui/static/assets/design-system.css'
s = p.read_text(encoding='utf-8')
colors = {
    '97% .012 75': '99% 0 0', '99% .006 75': '100% 0 0',
    '94% .016 70': '96% 0 0', '90% .02 65': '92% 0 0',
    '27% .022 55': '22% 0 0', '44% .025 55': '43% 0 0',
    '49% .025 55': '49% 0 0', '43% .055 55': '25% 0 0',
    '95% .014 75': '96% 0 0', '37% .05 55': '16% 0 0',
    '17% .012 55': '17% 0 0', '22% .014 55': '22% 0 0',
    '27% .016 55': '28% 0 0', '33% .018 55': '34% 0 0',
    '78% .018 70': '78% 0 0', '70% .018 70': '70% 0 0',
    '79% .045 65': '92% 0 0', '19% .014 55': '19% 0 0',
    '86% .035 70': '100% 0 0',
}
for old, new in colors.items():
    s = s.replace(old, new)
p.write_text(s, encoding='utf-8')
files = list((root/'ui/static').rglob('*')) + list((root/'desktop/tauri-shell/ui').glob('*')) + list((root/'scripts').glob('*.mjs'))
for p in files:
    if p.is_file() and p.suffix in {'.html', '.js', '.mjs', '.webmanifest'}:
        s = p.read_text(encoding='utf-8')
        n = s.replace('#f7f3ed', '#fcfcfc').replace('#211d1b', '#101010').replace('?v=125', '?v=126').replace('caatv-shell-v125', 'caatv-shell-v126')
        if n != s:
            p.write_text(n, encoding='utf-8')
for relative in ['package.json', 'package-lock.json', 'src-tauri/Cargo.toml', 'src-tauri/Cargo.lock', 'src-tauri/tauri.conf.json']:
    p = root/'desktop/tauri-shell'/relative
    s = p.read_text(encoding='utf-8')
    if p.name == 'Cargo.lock':
        s = s.replace('name = "caatv-desktop-shell"\nversion = "0.1.44"', 'name = "caatv-desktop-shell"\nversion = "0.1.45"')
    else:
        s = s.replace('0.1.44', '0.1.45')
    p.write_text(s, encoding='utf-8')
