// Shared, synthetic receiver data for browser regression and documentation captures.
// Never proxy to a real receiver: actions are recorded in memory only.
import { createServer } from 'node:http';
import { readFile } from 'node:fs/promises';
import { existsSync } from 'node:fs';
import { resolve, extname, relative, isAbsolute } from 'node:path';
import { fileURLToPath } from 'node:url';
import { chromium } from 'playwright';

export const root = fileURLToPath(new URL('../../', import.meta.url));
export const base = {
  paired: true, deviceName: '客厅电脑', deviceLabel: '我的手机', trustedLAN: true,
  pairCode: '123456', pairURL: 'http://192.0.2.1:4545/remote',
  primaryURL: 'http://192.0.2.1:4545', qrCodeURL: '/fixtures/pair-qr.png',
  urls: [], platform: 'windows', executor: 'Windows', cast: { active: false },
  castQueue: { items: [] },
  displays: [
    { id: 'screen-1', index: 1, name: '主显示器', primary: true, width: 1920, height: 1080 },
    { id: 'screen-2', index: 2, name: '客厅电视', width: 3840, height: 2160 },
  ],
  foregroundWindow: { title: '桌面', processName: 'explorer', displayId: 'screen-1' },
  audioRouting: { devices: [{ id: 'speaker', name: '电脑扬声器', default: true }], applications: [] },
  launchers: [{ id: 'demo', name: '常用网站', kind: 'url', target: 'https://example.com' }],
  tvProfiles: [{ id: 'tv-demo', name: '客厅影音' }],
  macros: [{ id: 'macro-demo', name: '观影准备', description: '切换播放环境', steps: [] }],
  files: [], pairedDevices: [], events: [], runningApplications: [], browserSources: [], mediaSessions: [],
};

export async function startFixtureServer(getData, actions = []) {
  const server = createServer(async (req, res) => {
    try {
      const url = new URL(req.url, 'http://localhost');
      if (url.pathname.startsWith('/api/')) {
        let body = '';
        for await (const chunk of req) body += chunk;
        if (req.method === 'POST') actions.push({ path: url.pathname, headers: req.headers, body: body ? JSON.parse(body) : {} });
        res.setHeader('Content-Type', 'application/json');
        res.end(JSON.stringify(['/api/bootstrap', '/api/host'].includes(url.pathname) ? getData() : {}));
        return;
      }
      const shell = url.pathname.startsWith('/shell/');
      const fixture = url.pathname.startsWith('/fixtures/');
      const baseDir = resolve(root, shell ? 'desktop/tauri-shell/ui' : fixture ? 'scripts/fixtures' : 'ui/static');
      const name = shell ? url.pathname.slice(7) || 'index.html' : fixture ? url.pathname.slice(10) :
        ({ '/': 'index.html', '/remote': 'index.html', '/host': 'host.html', '/desktop': 'desktop.html', '/cast': 'cast.html' })[url.pathname] || decodeURIComponent(url.pathname.slice(1));
      const file = resolve(baseDir, name);
      const within = relative(baseDir, file);
      // relative() handles both Windows separators and POSIX; string '/' prefixes did not.
      if (!within || within === '..' || within.startsWith('../') || within.startsWith('..\\') || isAbsolute(within)) {
        res.writeHead(403); res.end(); return;
      }
      const body = await readFile(file);
      res.setHeader('Content-Type', ({ '.html': 'text/html; charset=utf-8', '.js': 'application/javascript', '.css': 'text/css', '.svg': 'image/svg+xml', '.png': 'image/png', '.webmanifest': 'application/manifest+json' })[extname(file)] || 'application/octet-stream');
      res.end(body);
    } catch {
      res.writeHead(404); res.end();
    }
  });
  await new Promise((accept, reject) => {
    server.once('error', reject);
    server.listen(0, '127.0.0.1', accept);
  });
  return { server, origin: `http://127.0.0.1:${server.address().port}` };
}

export async function launchReviewBrowser() {
  const systemChrome = resolve(process.env.PROGRAMFILES || 'C:/Program Files', 'Google/Chrome/Application/chrome.exe');
  const executablePath = process.env.CAATV_CHROME || (process.platform === 'win32' && existsSync(systemChrome) ? systemChrome : undefined);
  return chromium.launch({ headless: true, executablePath });
}
