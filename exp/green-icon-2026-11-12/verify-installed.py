import hashlib
import json
from pathlib import Path
import time
from urllib.request import urlopen

root = Path(__file__).resolve().parents[2]
out = Path(__file__).resolve().parent
started = time.perf_counter()
for attempt in range(40):
    try:
        with urlopen('http://127.0.0.1:4545/api/desktop-shell', timeout=2) as response:
            assert response.status == 200
        break
    except OSError:
        time.sleep(.5)
else:
    raise RuntimeError('Installed service did not become healthy')
checks = []
for asset in ['assets/icon.png', 'assets/design-system.css', 'assets/remote-v2.css',
              'assets/desktop-v2.css', 'assets/app.css', 'assets/cast.js', 'cast.html', 'sw.js']:
    with urlopen('http://127.0.0.1:4545/' + ('cast' if asset == 'cast.html' else asset), timeout=5) as response:
        actual = response.read()
    assert actual == (root / 'ui/static' / asset).read_bytes(), asset
    checks.append(asset)
sidecar = Path.home() / 'AppData/Local/com.zeiion.caatv.desktop/sidecar/caatv-server.exe'
expected = root / 'desktop/tauri-shell/src-tauri/binaries/caatv-server-x86_64-pc-windows-msvc.exe'
assert sidecar.read_bytes() == expected.read_bytes()
result = {'date': '2026-11-12', 'healthStatus': 200, 'assetsMatchSource': checks,
          'sidecarSha256': hashlib.sha256(sidecar.read_bytes()).hexdigest(),
          'elapsedSeconds': round(time.perf_counter() - started, 3)}
(out / 'installed-verification.json').write_text(json.dumps(result, indent=2), encoding='utf-8')
print(json.dumps(result, indent=2))
