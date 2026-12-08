// Local Chromium smoke test. Requires Playwright and a built cmd/nexusforge.
// PLAYWRIGHT_MODULE can override the default Node module name/path.
// CHROMIUM_EXECUTABLE can override Playwright's installed Chromium binary.
import assert from 'node:assert/strict';
import { spawn } from 'node:child_process';
import { createHash, randomBytes } from 'node:crypto';
import { once } from 'node:events';
import { mkdtemp, mkdir, rm, writeFile } from 'node:fs/promises';
import { createRequire } from 'node:module';
import { createServer } from 'node:net';
import { tmpdir } from 'node:os';
import { join, resolve } from 'node:path';
import { setTimeout as delay } from 'node:timers/promises';

const executable = process.argv[2];
if (!executable) throw new Error('Usage: node scripts/test-browser.mjs /path/to/nexusforge');
const { chromium } = createRequire(import.meta.url)(process.env.PLAYWRIGHT_MODULE || 'playwright');
const token = randomBytes(32).toString('hex');
const storage = await mkdtemp(join(tmpdir(), 'nexusforge-browser-'));

let app, browser;
async function stopApp() {
  if (!app || app.exitCode !== null || app.signalCode !== null || !app.pid) return;
  const exited = once(app, 'exit');
  app.kill('SIGKILL');
  await exited;
}

try {
  const reservation = createServer().listen(0, '127.0.0.1');
  await once(reservation, 'listening');
  const port = reservation.address().port;
  await new Promise((ok, reject) => reservation.close(error => error ? reject(error) : ok()));
  const origin = 'http://127.0.0.1:' + port;

  // A deterministic on-disk fixture checks the actual Go API and rendered
  // persisted state, not GitHub or the remote POST/save workflow.
  const blueprint = {
    source: 'fixture/source', target: 'fixture/target', category: 'event-stream-queue',
    revision: 'a'.repeat(40), status: 'investigation-required',
    evidence: [{ path: 'package.json', dependency: 'bullmq', category: 'event-stream-queue' }],
    prompt: 'Investigate the fixture queue integration.', steps: ['Inspect the pinned manifest.'],
  };
  const id = createHash('sha256').update([blueprint.source, blueprint.target, blueprint.revision, blueprint.category].join('\n')).digest('hex');
  await mkdir(join(storage, 'roadmap'), { mode: 0o700 });
  const taskPath = join(storage, 'roadmap', id + '.json');
  const taskJson = JSON.stringify({id, blueprint, created_at: '2026-01-01T00:00:00Z', status: 'planned'});
  await writeFile(taskPath, taskJson, { mode: 0o600 });

  async function startApp(accessToken = token) {
    // Drop inherited credentials and proxy variables. The Ollama entry is
    // deliberately config-only; the test does not send chat or provider probes.
    app = spawn(resolve(executable), [], {
      env: {
        NEXUSFORGE_ADDR: '127.0.0.1:' + port, NEXUSFORGE_ACCESS_TOKEN: accessToken,
        NEXUSFORGE_ECOSYSTEM_DIR: storage, OLLAMA_BASE_URL: 'http://127.0.0.1:1',
        OLLAMA_MODEL: 'local-browser-smoke',
      },
      stdio: 'ignore',
    });
    let launchError;
    app.once('error', error => { launchError = error; });
    for (let i = 0; i < 80; i++) {
      if (launchError) throw launchError;
      if (app.exitCode !== null || app.signalCode !== null) throw new Error('Local NexusForge terminated before health check');
      try {
        const response = await fetch(origin + '/healthz', { signal: AbortSignal.timeout(250) });
        if (response.ok && (await response.json()).status === 'ok') return;
      } catch {
        // Retry only until the isolated child has bound its port.
      }
      await delay(50);
    }
    throw new Error('Local NexusForge health check timed out');
  }

  await startApp();
  browser = await chromium.launch({
    ...(process.env.CHROMIUM_EXECUTABLE ? { executablePath: process.env.CHROMIUM_EXECUTABLE } : {}),
    args: ['--disable-background-networking'],
  });
  const context = await browser.newContext({ viewport: { width: 390, height: 844 }, isMobile: true, hasTouch: true });
  const outside = [];
  await context.route('**/*', route => {
    const url = new URL(route.request().url());
    if (url.origin === origin) return route.continue();
    outside.push(url.origin);
    return route.abort();
  });
  const page = await context.newPage();
  const errors = [];
  page.on('pageerror', error => errors.push(error.message));
  page.setDefaultTimeout(5000);
  assert.equal((await page.goto(origin)).status(), 200);
  const el = id => page.locator('#' + id);
  const statusText = (id, value) => page.waitForFunction(([selector, text]) =>
    document.getElementById(selector).textContent.includes(text), [id, value]);

  async function clickApi(id, endpoint, expected) {
    const [response] = await Promise.all([
      page.waitForResponse(r => r.url() === origin + endpoint),
      el(id).click(),
    ]);
    assert.equal(response.status(), expected);
    return response.json();
  }

  await clickApi('connect', '/api/providers', 401);
  await statusText('status', 'invalid access token');
  await el('token').fill('incorrect-test-value');
  await clickApi('connect', '/api/providers', 401);
  await statusText('status', 'invalid access token');
  await el('token').fill(token);
  const providers = await clickApi('connect', '/api/providers', 200);
  assert.equal(providers.evidence, 'configuration_only');
  assert.equal(providers.configured_route_count, 1);
  assert.deepEqual(providers.providers.map(({ name, model }) => ({ name, model })), [
    { name: 'Ollama', model: 'local-browser-smoke' },
  ]);
  assert.doesNotMatch(JSON.stringify(providers), /127\.0\.0\.1|"endpoint"|"key"/);
  await statusText('status', 'Konfiguriert, noch nicht live geprüft');

  for (const [tab, panel] of [
    ['matchTab', 'matchPanel'], ['networkTab', 'networkPanel'], ['chatTab', 'chatPanel'], ['hubTab', 'projectHub'],
  ]) {
    await el(tab).click();
    assert.equal(await el(tab).getAttribute('aria-pressed'), 'true');
    assert.equal(await el(panel).isVisible(), true);
    const geometry = await page.evaluate(() => [window.innerWidth, document.documentElement.scrollWidth]);
    assert.deepEqual(geometry, [390, 390], tab + ' must not produce horizontal overflow');
  }

  await el('matchTab').click();
  assert.equal((await clickApi('refreshRoadmap', '/api/ecosystem/roadmap', 200)).tasks[0].id, id);
  await statusText('roadmapStatus', '1 gespeicherte Aufgaben');
  await statusText('roadmapList', blueprint.revision);
  await writeFile(taskPath, '{}');
  await clickApi('refreshRoadmap', '/api/ecosystem/roadmap', 503);
  await statusText('roadmapStatus', 'Letzter geladener Stand sichtbar');
  await statusText('roadmapList', blueprint.revision);
  await writeFile(taskPath, taskJson);
  await clickApi('refreshRoadmap', '/api/ecosystem/roadmap', 200);
  await statusText('roadmapStatus', '1 gespeicherte Aufgaben');
  assert.equal(await el('roadmapList').locator('article').count(), 1);

  await el('roadmapList').getByRole('button', { name: 'Gespeicherten Prompt öffnen' }).click();
  assert.equal(await el('exportPrompt').inputValue(), blueprint.prompt);
  await el('handoffChat').click();
  assert.equal(await el('chatTab').getAttribute('aria-pressed'), 'true');
  assert.equal(await el('prompt').inputValue(), blueprint.prompt);
  assert.equal(await el('history').textContent(), '');

  await stopApp();
  await startApp();
  await page.reload();
  await el('matchTab').click();
  assert.equal((await clickApi('refreshRoadmap', '/api/ecosystem/roadmap', 200)).tasks[0].id, id);
  await statusText('roadmapStatus', '1 gespeicherte Aufgaben');

  await el('roadmapList').getByRole('button', { name: 'Gespeicherten Prompt öffnen' }).click();
  assert.equal(await el('exportPrompt').inputValue(), blueprint.prompt);
  await stopApp();
  await startApp(randomBytes(32).toString('hex'));
  await clickApi('refreshRoadmap', '/api/ecosystem/roadmap', 401);
  await statusText('roadmapStatus', 'Zugriff verweigert');
  assert.equal(await el('roadmapList').textContent(), '');
  assert.equal(await el('exportPrompt').inputValue(), '');
  await el('token').fill('');
  await statusText('roadmapStatus', 'Zugriff geändert');
  assert.deepEqual(errors, []);
  assert.deepEqual(outside, []);
  console.log('PASS Chromium localhost: auth 401/200, provider configuration only, 4 tabs at 390px, roadmap disk read across restart, stale read/recovery, denied-session clearing and editable chat handoff; no external requests or page errors');
} finally {
  try {
    await browser?.close();
  } finally {
    try {
      await stopApp();
    } finally {
      await rm(storage, { recursive: true, force: true });
    }
  }
}
