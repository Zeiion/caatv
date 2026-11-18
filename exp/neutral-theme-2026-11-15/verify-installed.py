"""Verify installed NSIS executable and live embedded theme after restarting."""
from pathlib import Path
import hashlib
import json
import time
from urllib.request import urlopen

ROOT = Path(__file__).resolve().parents[2]
OUT = Path(__file__).resolve().parent
installed = Path('C:/Program Files/CAATV Desktop/caatv-desktop-shell.exe').read_bytes()
built = (ROOT/'desktop/tauri-shell/src-tauri/target/release/caatv-desktop-shell.exe').read_bytes()
assert installed == built.replace(b'LE_TYPE_VAR_UNK', b'LE_TYPE_VAR_NSS'), 'Unexpected installed executable difference'
sidecar = (ROOT/'desktop/tauri-shell/src-tauri/binaries/caatv-server-x86_64-pc-windows-msvc.exe').read_bytes()
assert sidecar in installed
for attempt in range(30):
    try:
        with urlopen('http://127.0.0.1:4545/api/desktop-shell', timeout=2) as r:
            assert r.status == 200
        break
    except OSError:
        time.sleep(.5)
else:
    raise RuntimeError('Installed service did not become healthy')
checked = []
for asset in ['assets/design-system.css', 'assets/theme.js', 'assets/icon.png', 'sw.js']:
    with urlopen('http://127.0.0.1:4545/'+asset, timeout=10) as r:
        assert r.read() == (ROOT/'ui/static'/asset).read_bytes(), asset
    checked.append(asset)
result = {'version': '0.1.45', 'healthStatus': 200, 'liveAssetsMatch': checked,
          'installedMatchesNsisPatchedBuild': True, 'installedEmbedsCurrentSidecar': True,
          'installedSha256': hashlib.sha256(installed).hexdigest()}
(OUT/'install-verification.json').write_text(json.dumps(result, indent=2), encoding='utf-8')
print(json.dumps(result, indent=2))
