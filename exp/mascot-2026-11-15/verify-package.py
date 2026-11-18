"""Run the built sidecar in isolation and compare embedded assets to source."""
import hashlib
import json
from pathlib import Path
import socket
import subprocess
import tempfile
import time
from urllib.request import urlopen

ROOT = Path(__file__).resolve().parents[2]
OUT = Path(__file__).resolve().parent
sidecar = ROOT / 'desktop/tauri-shell/src-tauri/binaries/caatv-server-x86_64-pc-windows-msvc.exe'
shell = ROOT / 'desktop/tauri-shell/src-tauri/target/release/caatv-desktop-shell.exe'
installer = ROOT / 'desktop/tauri-shell/src-tauri/target/release/bundle/nsis/CAATV Desktop_0.1.42_x64-setup.exe'
started = time.perf_counter()
with socket.socket() as sock:
    sock.bind(('127.0.0.1', 0))
    port = sock.getsockname()[1]
with tempfile.TemporaryDirectory(prefix='caatv-brand-check-') as data:
    process = subprocess.Popen([str(sidecar), '-addr', f'127.0.0.1:{port}', '-data-dir', data,
                                '-disable-network-services'], cwd=data,
                               creationflags=subprocess.CREATE_NO_WINDOW)
    try:
        for attempt in range(60):
            try:
                with urlopen(f'http://127.0.0.1:{port}/api/desktop-shell', timeout=1) as response:
                    assert response.status == 200
                break
            except OSError:
                if process.poll() is not None:
                    raise RuntimeError(f'Sidecar exited: {process.returncode}')
                time.sleep(.25)
        else:
            raise RuntimeError('Sidecar did not become healthy')
        checked = []
        for asset in ['assets/icon.png', 'assets/design-system.css', 'assets/remote-v2.css',
                      'assets/desktop-v2.css', 'assets/app.css', 'assets/cast.js', 'cast.html', 'sw.js']:
            with urlopen(f'http://127.0.0.1:{port}/' + ('cast' if asset == 'cast.html' else asset), timeout=15) as response:
                actual = response.read()
            assert actual == (ROOT / 'ui/static' / asset).read_bytes(), asset
            checked.append(asset)
    finally:
        process.terminate()
        process.wait(timeout=10)
assert sidecar.read_bytes() in shell.read_bytes(), 'Shell does not embed the current sidecar'
result = {'version': '0.1.42', 'elapsedSeconds': round(time.perf_counter()-started, 3),
          'embeddedAssetsVerified': checked, 'shellContainsCurrentSidecar': True,
          'files': [{'path': str(p.relative_to(ROOT)).replace('\\', '/'), 'bytes': p.stat().st_size,
                     'sha256': hashlib.sha256(p.read_bytes()).hexdigest()} for p in [installer, shell, sidecar]]}
(OUT / 'package-verification.json').write_text(json.dumps(result, indent=2)+'\n', encoding='utf-8')
print(json.dumps(result, indent=2))
